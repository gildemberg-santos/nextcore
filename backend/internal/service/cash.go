package service

import (
	"cmp"
	"context"
	"slices"

	"github.com/gildemberg-santos/nextcore/api/internal/domain"
)

// CashLine is a cash flow row, either a manual entry or a paid charge.
type CashLine struct {
	domain.CashEntry
	Automatic bool `json:"automatic"`
}

type CashFlow struct {
	Month        string     `json:"month"`
	OpeningCents int64      `json:"openingCents"`
	InCents      int64      `json:"inCents"`
	OutCents     int64      `json:"outCents"`
	ClosingCents int64      `json:"closingCents"`
	Lines        []CashLine `json:"lines"`
}

type Dashboard struct {
	Month               string          `json:"month"`
	Today               string          `json:"today"`
	ActiveCustomers     int             `json:"activeCustomers"`
	ActiveSubscriptions int             `json:"activeSubscriptions"`
	MonthlyRevenueCents int64           `json:"monthlyRevenueCents"`
	OpenOrders          int             `json:"openOrders"`
	BalanceCents        int64           `json:"balanceCents"`
	MonthInCents        int64           `json:"monthInCents"`
	MonthOutCents       int64           `json:"monthOutCents"`
	PendingCents        int64           `json:"pendingCents"`
	OverdueCents        int64           `json:"overdueCents"`
	OverdueCharges      []domain.Charge `json:"overdueCharges"`
}

func (b *Business) CashFlow(ctx context.Context, month string) (CashFlow, error) {
	if month == "" {
		month = b.month()
	}
	flow := CashFlow{Month: month, Lines: []CashLine{}}
	if !domain.ValidMonth(month) {
		return flow, rule("Mês inválido.")
	}
	// Volume is small (one company's ledger), so totals are summed in memory.
	entries, err := list[domain.CashEntry](ctx, b.store, CashEntries, nil)
	if err != nil {
		return flow, err
	}
	paid, err := list[domain.Charge](ctx, b.store, Charges, Filter{"status": domain.ChargePaid})
	if err != nil {
		return flow, err
	}
	lines := make([]CashLine, 0, len(entries)+len(paid))
	for _, entry := range entries {
		lines = append(lines, CashLine{CashEntry: entry})
	}
	for _, charge := range paid {
		category := "Compra de sistema"
		if charge.SourceType == domain.SourceSubscription {
			category = "Assinatura"
		}
		lines = append(lines, CashLine{Automatic: true, CashEntry: domain.CashEntry{
			ID: charge.ID, Type: domain.CashIn, AmountCents: charge.AmountCents,
			Date: charge.PaidDate, Category: category, Description: charge.Description,
		}})
	}
	for _, line := range lines {
		signed := line.AmountCents
		if line.Type == domain.CashOut {
			signed = -signed
		}
		switch lineMonth := line.Date[:7]; {
		case lineMonth < month:
			flow.OpeningCents += signed
		case lineMonth == month:
			if line.Type == domain.CashIn {
				flow.InCents += line.AmountCents
			} else {
				flow.OutCents += line.AmountCents
			}
			flow.Lines = append(flow.Lines, line)
		}
	}
	flow.ClosingCents = flow.OpeningCents + flow.InCents - flow.OutCents
	slices.SortStableFunc(flow.Lines, func(a, c CashLine) int { return cmp.Compare(c.Date, a.Date) })
	return flow, nil
}

func (b *Business) SaveCashEntry(ctx context.Context, id string, input domain.CashEntry) (domain.CashEntry, error) {
	if err := input.Validate(); err != nil {
		return input, err
	}
	if input.Date > b.today() {
		return input, rule("O caixa registra apenas o que já aconteceu: use uma data até hoje.")
	}
	if id == "" {
		input.ID = b.store.NewID()
		return input, b.store.Insert(ctx, CashEntries, input)
	}
	if _, err := get[domain.CashEntry](ctx, b.store, CashEntries, id); err != nil {
		return input, err
	}
	input.ID = id
	return input, b.store.Replace(ctx, CashEntries, id, input)
}

func (b *Business) DeleteCashEntry(ctx context.Context, id string) error {
	return b.store.Delete(ctx, CashEntries, Filter{"_id": id})
}

func (b *Business) Dashboard(ctx context.Context) (Dashboard, error) {
	result := Dashboard{Month: b.month(), Today: b.today(), OverdueCharges: []domain.Charge{}}
	charges, err := b.Charges(ctx)
	if err != nil {
		return result, err
	}
	for _, charge := range charges {
		if charge.Status != domain.ChargePending {
			continue
		}
		result.PendingCents += charge.AmountCents
		if charge.DueDate < result.Today {
			result.OverdueCents += charge.AmountCents
			result.OverdueCharges = append(result.OverdueCharges, charge)
		}
	}
	flow, err := b.CashFlow(ctx, result.Month)
	if err != nil {
		return result, err
	}
	// Cash dates are never in the future, so the closing balance is the current one.
	result.BalanceCents, result.MonthInCents, result.MonthOutCents = flow.ClosingCents, flow.InCents, flow.OutCents

	customers, err := b.Customers(ctx)
	if err != nil {
		return result, err
	}
	for _, customer := range customers {
		if customer.Status == domain.CustomerActive {
			result.ActiveCustomers++
		}
	}
	subscriptions, err := b.Subscriptions(ctx)
	if err != nil {
		return result, err
	}
	for _, subscription := range subscriptions {
		if subscription.Status == domain.SubscriptionActive {
			result.ActiveSubscriptions++
			result.MonthlyRevenueCents += subscription.AmountCents
		}
	}
	orders, err := b.Orders(ctx)
	if err != nil {
		return result, err
	}
	for _, order := range orders {
		if order.Status == domain.OrderApproved || order.Status == domain.OrderDevelopment {
			result.OpenOrders++
		}
	}
	return result, nil
}
