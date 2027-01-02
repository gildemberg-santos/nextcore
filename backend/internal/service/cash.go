package service

import (
	"cmp"
	"context"
	"slices"
	"time"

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

// dashboardMonths is how far the charts look back (cash) and ahead (receivables).
const (
	dashboardMonths = 6
	upcomingDays    = 30
)

// MonthTotals is one month of cash movement; BalanceCents is the balance at its end.
type MonthTotals struct {
	Month        string `json:"month"`
	InCents      int64  `json:"inCents"`
	OutCents     int64  `json:"outCents"`
	BalanceCents int64  `json:"balanceCents"`
}

type MonthAmount struct {
	Month       string `json:"month"`
	AmountCents int64  `json:"amountCents"`
}

type StatusTotals struct {
	Status     string `json:"status"`
	Count      int    `json:"count"`
	TotalCents int64  `json:"totalCents"`
}

type Dashboard struct {
	Month               string `json:"month"`
	Today               string `json:"today"`
	ActiveCustomers     int    `json:"activeCustomers"`
	ActiveSubscriptions int    `json:"activeSubscriptions"`
	// Trials are the demonstrations in progress, the soonest to end first.
	Trials              []domain.Subscription `json:"trials"`
	MonthlyRevenueCents int64                 `json:"monthlyRevenueCents"`
	OpenOrders          int                   `json:"openOrders"`
	BalanceCents        int64                 `json:"balanceCents"`
	MonthInCents        int64                 `json:"monthInCents"`
	MonthOutCents       int64                 `json:"monthOutCents"`
	PendingCents        int64                 `json:"pendingCents"`
	OverdueCents        int64                 `json:"overdueCents"`
	OverdueCharges      []domain.Charge       `json:"overdueCharges"`
	UpcomingCharges     []domain.Charge       `json:"upcomingCharges"`
	// History ends in the current month.
	History []MonthTotals `json:"history"`
	// Receivables starts in the current month and holds only charges already created that are not overdue.
	Receivables    []MonthAmount  `json:"receivables"`
	OrdersByStatus []StatusTotals `json:"ordersByStatus"`
}

func (b *Business) CashFlow(ctx context.Context, month string) (CashFlow, error) {
	if month == "" {
		month = b.month()
	}
	flow := CashFlow{Month: month, Lines: []CashLine{}}
	if !domain.ValidMonth(month) {
		return flow, rule("Mês inválido.")
	}
	lines, err := b.cashLines(ctx)
	if err != nil {
		return flow, err
	}
	return cashFlowIn(month, lines), nil
}

// cashLines merges manual entries and paid charges.
func (b *Business) cashLines(ctx context.Context) ([]CashLine, error) {
	// Volume is small (one company's ledger), so totals are summed in memory.
	entries, err := list[domain.CashEntry](ctx, b.store, CashEntries, nil)
	if err != nil {
		return nil, err
	}
	paid, err := list[domain.Charge](ctx, b.store, Charges, Filter{"status": domain.ChargePaid})
	if err != nil {
		return nil, err
	}
	lines := make([]CashLine, 0, len(entries)+len(paid))
	for _, entry := range entries {
		lines = append(lines, CashLine{CashEntry: entry})
	}
	for _, charge := range paid {
		// Fees zeroed by the referral discount move no money.
		if charge.AmountCents == 0 {
			continue
		}
		category := "Compra de sistema"
		if charge.SourceType == domain.SourceSubscription {
			category = "Assinatura"
		}
		lines = append(lines, CashLine{Automatic: true, CashEntry: domain.CashEntry{
			ID: charge.ID, Type: domain.CashIn, AmountCents: charge.AmountCents,
			Date: charge.PaidDate, Category: category, Description: charge.Description,
		}})
	}
	return lines, nil
}

func cashFlowIn(month string, lines []CashLine) CashFlow {
	flow := CashFlow{Month: month, Lines: []CashLine{}}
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
	return flow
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
	result := Dashboard{
		Month: b.month(), Today: b.today(),
		OverdueCharges: []domain.Charge{}, UpcomingCharges: []domain.Charge{},
		Trials: []domain.Subscription{},
	}
	today, err := time.Parse(domain.DateLayout, result.Today)
	if err != nil {
		return result, err
	}
	horizon := today.AddDate(0, 0, upcomingDays).Format(domain.DateLayout)
	receivable := map[string]int64{}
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
			continue
		}
		receivable[charge.DueDate[:7]] += charge.AmountCents
		if charge.DueDate <= horizon {
			result.UpcomingCharges = append(result.UpcomingCharges, charge)
		}
	}
	slices.SortStableFunc(result.UpcomingCharges, func(a, c domain.Charge) int { return cmp.Compare(a.DueDate, c.DueDate) })
	for i := range dashboardMonths {
		month := domain.AddMonths(result.Month, i)
		result.Receivables = append(result.Receivables, MonthAmount{Month: month, AmountCents: receivable[month]})
	}
	lines, err := b.cashLines(ctx)
	if err != nil {
		return result, err
	}
	for i := 1 - dashboardMonths; i <= 0; i++ {
		month := cashFlowIn(domain.AddMonths(result.Month, i), lines)
		result.History = append(result.History, MonthTotals{
			Month: month.Month, InCents: month.InCents, OutCents: month.OutCents, BalanceCents: month.ClosingCents,
		})
	}
	flow := result.History[dashboardMonths-1]
	// Cash dates are never in the future, so the closing balance is the current one.
	result.BalanceCents, result.MonthInCents, result.MonthOutCents = flow.BalanceCents, flow.InCents, flow.OutCents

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
	discounts, err := b.discounts(ctx)
	if err != nil {
		return result, err
	}
	for _, subscription := range subscriptions {
		switch subscription.Status {
		case domain.SubscriptionActive:
			result.ActiveSubscriptions++
			percent := int64(discounts[subscription.CustomerID])
			result.MonthlyRevenueCents += subscription.AmountCents - subscription.AmountCents*percent/100
		case domain.SubscriptionTrial:
			result.Trials = append(result.Trials, subscription)
		}
	}
	slices.SortStableFunc(result.Trials, func(a, c domain.Subscription) int { return cmp.Compare(a.TrialEndDate, c.TrialEndDate) })
	orders, err := b.Orders(ctx)
	if err != nil {
		return result, err
	}
	// Cancelled purchases are left out of the breakdown.
	for _, status := range []string{domain.OrderQuote, domain.OrderApproved, domain.OrderDevelopment, domain.OrderDelivered} {
		totals := StatusTotals{Status: status}
		for _, order := range orders {
			if order.Status == status {
				totals.Count++
				totals.TotalCents += order.TotalCents
			}
		}
		result.OrdersByStatus = append(result.OrdersByStatus, totals)
	}
	for _, order := range orders {
		if order.Status == domain.OrderApproved || order.Status == domain.OrderDevelopment {
			result.OpenOrders++
		}
	}
	return result, nil
}
