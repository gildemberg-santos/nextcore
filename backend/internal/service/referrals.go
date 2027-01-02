package service

import (
	"cmp"
	"context"
	"slices"

	"github.com/gildemberg-santos/nextcore/api/internal/domain"
)

// Referred states, from the point of view of the referral discount.
const (
	ReferredQualified = "qualified" // counts towards the discount
	ReferredWaiting   = "waiting"   // active, no monthly fee paid yet
	ReferredOverdue   = "overdue"   // active, with an overdue monthly fee
	ReferredTrial     = "trial"     // still in demonstration
	ReferredInactive  = "inactive"  // no active subscription
)

type Referred struct {
	CustomerID string `json:"customerId"`
	State      string `json:"state"`
}

// Referrer is a customer who brought others, with the discount earned today.
type Referrer struct {
	CustomerID      string     `json:"customerId"`
	DiscountPercent int        `json:"discountPercent"`
	Referred        []Referred `json:"referred"`
}

// Referrals lists every customer who referred someone.
func (b *Business) Referrals(ctx context.Context) ([]Referrer, error) {
	// Overdue monthly fees only exist once billed.
	if err := b.billAll(ctx); err != nil {
		return nil, err
	}
	return b.referrers(ctx)
}

func (b *Business) referrers(ctx context.Context) ([]Referrer, error) {
	customers, err := b.Customers(ctx)
	if err != nil {
		return nil, err
	}
	subscriptions, err := list[domain.Subscription](ctx, b.store, Subscriptions, nil)
	if err != nil {
		return nil, err
	}
	charges, err := list[domain.Charge](ctx, b.store, Charges, Filter{"sourceType": domain.SourceSubscription})
	if err != nil {
		return nil, err
	}

	active, trial := map[string]bool{}, map[string]bool{}
	for _, s := range subscriptions {
		switch s.Status {
		case domain.SubscriptionActive:
			active[s.CustomerID] = true
		case domain.SubscriptionTrial:
			trial[s.CustomerID] = true
		}
	}
	paid, overdue := map[string]bool{}, map[string]bool{}
	today := b.today()
	for _, charge := range charges {
		switch {
		case charge.Status == domain.ChargePaid:
			paid[charge.CustomerID] = true
		case charge.DueDate < today:
			overdue[charge.CustomerID] = true
		}
	}

	byID := map[string]*Referrer{}
	order := []string{}
	for _, c := range customers {
		if c.ReferredByID == "" {
			continue
		}
		referrer, ok := byID[c.ReferredByID]
		if !ok {
			referrer = &Referrer{CustomerID: c.ReferredByID}
			byID[c.ReferredByID] = referrer
			order = append(order, c.ReferredByID)
		}
		state := ReferredQualified
		switch {
		case c.Status == domain.CustomerInactive:
			state = ReferredInactive
		case !active[c.ID] && trial[c.ID]:
			state = ReferredTrial
		case !active[c.ID]:
			state = ReferredInactive
		case overdue[c.ID]:
			state = ReferredOverdue
		case !paid[c.ID]:
			state = ReferredWaiting
		default:
			referrer.DiscountPercent = min(referrer.DiscountPercent+domain.ReferralPercent, domain.ReferralMaxPercent)
		}
		referrer.Referred = append(referrer.Referred, Referred{CustomerID: c.ID, State: state})
	}

	names := map[string]string{}
	for _, c := range customers {
		names[c.ID] = c.Name
	}
	slices.SortStableFunc(order, func(a, c string) int { return cmp.Compare(names[a], names[c]) })
	result := make([]Referrer, 0, len(order))
	for _, id := range order {
		result = append(result, *byID[id])
	}
	return result, nil
}

// discounts maps each referrer to the percentage off their monthly fees.
func (b *Business) discounts(ctx context.Context) (map[string]int, error) {
	referrers, err := b.referrers(ctx)
	if err != nil {
		return nil, err
	}
	result := map[string]int{}
	for _, r := range referrers {
		result[r.CustomerID] = r.DiscountPercent
	}
	return result, nil
}

// checkReferrer rejects unknown referrers and referral loops.
func (b *Business) checkReferrer(ctx context.Context, id, referrerID string) error {
	seen := map[string]bool{}
	for next := referrerID; next != "" && !seen[next]; {
		if next == id {
			return rule("Um cliente não pode indicar a si mesmo, nem quem o indicou.")
		}
		seen[next] = true
		customer, err := get[domain.Customer](ctx, b.store, Customers, next)
		if err != nil {
			return rule("Quem indicou não foi encontrado.")
		}
		next = customer.ReferredByID
	}
	return nil
}
