package service

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/gildemberg-santos/nextcore/api/internal/domain"
)

// Business holds customers, orders, subscriptions, charges and the cash flow.
type Business struct {
	store    Store
	location *time.Location
	now      func() time.Time
	// mu serializes writes that read before writing (charge sync and payments).
	// It covers a single API instance, which is the supported deployment.
	mu sync.Mutex
}

func NewBusiness(store Store, location *time.Location) *Business {
	return &Business{store: store, location: location, now: time.Now}
}

func (b *Business) today() string { return b.now().In(b.location).Format(domain.DateLayout) }

func (b *Business) month() string { return b.today()[:7] }

// ---- customers ----

func (b *Business) Customers(ctx context.Context) ([]domain.Customer, error) {
	items, err := list[domain.Customer](ctx, b.store, Customers, nil)
	slices.SortFunc(items, func(a, c domain.Customer) int { return cmp.Compare(a.Name, c.Name) })
	return items, err
}

func (b *Business) SaveCustomer(ctx context.Context, id string, input domain.Customer) (domain.Customer, error) {
	if err := input.Validate(); err != nil {
		return input, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.checkReferrer(ctx, id, input.ReferredByID); err != nil {
		return input, err
	}
	if id == "" {
		input.ID, input.CreatedAt = b.store.NewID(), b.now().UTC()
		return input, b.store.Insert(ctx, Customers, input)
	}
	current, err := get[domain.Customer](ctx, b.store, Customers, id)
	if err != nil {
		return input, err
	}
	input.ID, input.CreatedAt = id, current.CreatedAt
	return input, b.store.Replace(ctx, Customers, id, input)
}

func (b *Business) DeleteCustomer(ctx context.Context, id string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	orders, err := list[domain.Order](ctx, b.store, Orders, Filter{"customerId": id})
	if err != nil {
		return err
	}
	subscriptions, err := list[domain.Subscription](ctx, b.store, Subscriptions, Filter{"customerId": id})
	if err != nil {
		return err
	}
	if len(orders)+len(subscriptions) > 0 {
		return rule("Este cliente tem compras ou assinaturas. Marque-o como inativo.")
	}
	referred, err := list[domain.Customer](ctx, b.store, Customers, Filter{"referredById": id})
	if err != nil {
		return err
	}
	if len(referred) > 0 {
		return rule("Este cliente indicou outros. Marque-o como inativo.")
	}
	return b.store.Delete(ctx, Customers, Filter{"_id": id})
}

func (b *Business) requireCustomer(ctx context.Context, id string) error {
	_, err := get[domain.Customer](ctx, b.store, Customers, id)
	if errors.Is(err, domain.ErrNotFound) {
		return rule("Cliente não encontrado.")
	}
	return err
}

// ---- orders ----

func (b *Business) Orders(ctx context.Context) ([]domain.Order, error) {
	items, err := list[domain.Order](ctx, b.store, Orders, nil)
	slices.SortFunc(items, func(a, c domain.Order) int { return c.CreatedAt.Compare(a.CreatedAt) })
	return items, err
}

func (b *Business) SaveOrder(ctx context.Context, id string, input domain.Order) (domain.Order, error) {
	if err := input.Validate(); err != nil {
		return input, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.requireCustomer(ctx, input.CustomerID); err != nil {
		return input, err
	}

	var current domain.Order
	paid := []domain.Charge{}
	if id == "" {
		input.ID, input.CreatedAt = b.store.NewID(), b.now().UTC()
	} else {
		var err error
		if current, err = get[domain.Order](ctx, b.store, Orders, id); err != nil {
			return input, err
		}
		input.ID, input.CreatedAt = id, current.CreatedAt
		paid, err = list[domain.Charge](ctx, b.store, Charges, Filter{"sourceId": id, "status": domain.ChargePaid})
		if err != nil {
			return input, err
		}
		if len(paid) > 0 && current.CustomerID != input.CustomerID {
			return input, rule("Não é possível trocar o cliente de uma compra com pagamentos.")
		}
	}

	// Charges are computed before any write so a rejected input changes nothing.
	charges, err := domain.OrderCharges(input, paid)
	if err != nil {
		return input, err
	}
	if id == "" {
		err = b.store.Insert(ctx, Orders, input)
	} else {
		err = b.store.Replace(ctx, Orders, id, input)
	}
	if err != nil {
		return input, err
	}
	if err := b.store.Delete(ctx, Charges, Filter{"sourceId": input.ID, "status": domain.ChargePending}); err != nil {
		return input, err
	}
	for _, charge := range charges {
		charge.ID = b.store.NewID()
		if err := b.store.Insert(ctx, Charges, charge); err != nil {
			return input, err
		}
	}
	return input, nil
}

func (b *Business) DeleteOrder(ctx context.Context, id string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	paid, err := list[domain.Charge](ctx, b.store, Charges, Filter{"sourceId": id, "status": domain.ChargePaid})
	if err != nil {
		return err
	}
	if len(paid) > 0 {
		return rule("Esta compra tem pagamentos. Marque-a como cancelada.")
	}
	if err := b.store.Delete(ctx, Charges, Filter{"sourceId": id}); err != nil {
		return err
	}
	return b.store.Delete(ctx, Orders, Filter{"_id": id})
}

// ---- subscriptions ----

func (b *Business) Subscriptions(ctx context.Context) ([]domain.Subscription, error) {
	items, err := list[domain.Subscription](ctx, b.store, Subscriptions, nil)
	slices.SortFunc(items, func(a, c domain.Subscription) int { return c.CreatedAt.Compare(a.CreatedAt) })
	return items, err
}

// bill creates the missing monthly charges, less the referral discount earned
// at this moment. The caller holds mu.
func (b *Business) bill(ctx context.Context, s domain.Subscription, discounts map[string]int) (domain.Subscription, error) {
	charges := domain.SubscriptionCharges(s, b.month())
	if len(charges) == 0 {
		return s, nil
	}
	for _, charge := range charges {
		charge.ID = b.store.NewID()
		if percent := discounts[s.CustomerID]; percent > 0 {
			charge.AmountCents -= charge.AmountCents * int64(percent) / 100
			charge.Description += fmt.Sprintf(", %d%% de desconto por indicação", percent)
			if charge.AmountCents == 0 {
				charge.Status, charge.PaidDate = domain.ChargePaid, b.today()
			}
		}
		if err := b.store.Insert(ctx, Charges, charge); err != nil && !errors.Is(err, domain.ErrConflict) {
			return s, err
		}
	}
	s.BilledThrough = charges[len(charges)-1].Reference
	return s, b.store.Replace(ctx, Subscriptions, s.ID, s)
}

func (b *Business) billAll(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	items, err := list[domain.Subscription](ctx, b.store, Subscriptions, Filter{"status": domain.SubscriptionActive})
	if err != nil {
		return err
	}
	discounts, err := b.discounts(ctx)
	if err != nil {
		return err
	}
	for _, item := range items {
		if _, err := b.bill(ctx, item, discounts); err != nil {
			return err
		}
	}
	return nil
}

func (b *Business) SaveSubscription(ctx context.Context, id string, input domain.Subscription) (domain.Subscription, error) {
	if err := input.Validate(); err != nil {
		return input, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.requireCustomer(ctx, input.CustomerID); err != nil {
		return input, err
	}

	discounts, err := b.discounts(ctx)
	if err != nil {
		return input, err
	}
	if input.Status == domain.SubscriptionTrial {
		input.StartMonth = ""
		if input.TrialStartDate == "" {
			input.TrialStartDate = min(b.today(), input.TrialEndDate)
		}
	}

	if id == "" {
		if input.Status == domain.SubscriptionActive {
			if input.StartMonth == "" {
				return input, rule("Informe o mês de início.")
			}
			input.TrialStartDate, input.TrialEndDate = "", ""
		}
		input.ID, input.CreatedAt, input.BilledThrough = b.store.NewID(), b.now().UTC(), ""
		if err := b.store.Insert(ctx, Subscriptions, input); err != nil {
			return input, err
		}
		return b.bill(ctx, input, discounts)
	}

	current, err := get[domain.Subscription](ctx, b.store, Subscriptions, id)
	if err != nil {
		return input, err
	}
	// Bill what was already due under the old terms before changing them.
	if current, err = b.bill(ctx, current, discounts); err != nil {
		return input, err
	}
	if current.BilledThrough != "" && current.CustomerID != input.CustomerID {
		return input, rule("Não é possível trocar o cliente de uma assinatura já cobrada.")
	}
	if input.Status == domain.SubscriptionTrial && current.BilledThrough != "" {
		return input, rule("Uma assinatura já cobrada não volta para demonstração.")
	}
	input.ID, input.CreatedAt, input.BilledThrough = id, current.CreatedAt, current.BilledThrough
	// Reactivating must not charge the months spent paused or cancelled.
	if current.Status != domain.SubscriptionActive && input.Status == domain.SubscriptionActive {
		if previous := domain.AddMonths(b.month(), -1); previous > input.BilledThrough {
			input.BilledThrough = previous
		}
	}
	if input.Status == domain.SubscriptionActive {
		if current.Status == domain.SubscriptionTrial {
			// Activating a demonstration must not create a fee that is already overdue.
			first := b.month()
			if domain.DueDateIn(first, input.DueDay) < b.today() {
				input.BilledThrough = first
				first = domain.AddMonths(first, 1)
			}
			input.StartMonth = max(input.StartMonth, first)
		}
		if input.StartMonth == "" {
			return input, rule("Informe o mês de início.")
		}
	}
	if err := b.store.Replace(ctx, Subscriptions, id, input); err != nil {
		return input, err
	}
	return b.bill(ctx, input, discounts)
}

func (b *Business) DeleteSubscription(ctx context.Context, id string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	charges, err := list[domain.Charge](ctx, b.store, Charges, Filter{"sourceId": id})
	if err != nil {
		return err
	}
	if len(charges) > 0 {
		return rule("Esta assinatura tem cobranças. Marque-a como cancelada.")
	}
	return b.store.Delete(ctx, Subscriptions, Filter{"_id": id})
}

// ---- charges ----

func (b *Business) Charges(ctx context.Context) ([]domain.Charge, error) {
	if err := b.billAll(ctx); err != nil {
		return nil, err
	}
	items, err := list[domain.Charge](ctx, b.store, Charges, nil)
	slices.SortFunc(items, func(a, c domain.Charge) int { return cmp.Compare(a.DueDate, c.DueDate) })
	return items, err
}

// PayCharge registers a manual payment; an empty date means today.
func (b *Business) PayCharge(ctx context.Context, id, date string) (domain.Charge, error) {
	if date == "" {
		date = b.today()
	}
	if !domain.ValidDate(date) || date > b.today() {
		return domain.Charge{}, rule("Informe uma data de pagamento válida, até hoje.")
	}
	return b.setPayment(ctx, id, domain.ChargePaid, date)
}

func (b *Business) UnpayCharge(ctx context.Context, id string) (domain.Charge, error) {
	return b.setPayment(ctx, id, domain.ChargePending, "")
}

func (b *Business) setPayment(ctx context.Context, id, status, date string) (domain.Charge, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	charge, err := get[domain.Charge](ctx, b.store, Charges, id)
	if err != nil {
		return charge, err
	}
	if charge.Status == status {
		return charge, domain.ErrConflict
	}
	if status == domain.ChargePending && charge.AmountCents == 0 {
		return charge, rule("Mensalidade zerada pelo desconto não tem pagamento a desfazer.")
	}
	charge.Status, charge.PaidDate = status, date
	return charge, b.store.Replace(ctx, Charges, id, charge)
}

// DeleteCharge forgives a pending subscription month. Installments follow their order.
func (b *Business) DeleteCharge(ctx context.Context, id string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	charge, err := get[domain.Charge](ctx, b.store, Charges, id)
	if err != nil {
		return err
	}
	if charge.Status != domain.ChargePending || charge.SourceType != domain.SourceSubscription {
		return rule("Só é possível dispensar uma mensalidade pendente.")
	}
	return b.store.Delete(ctx, Charges, Filter{"_id": id})
}
