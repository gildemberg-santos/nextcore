package domain

import "testing"

func TestDueDateInClampsToMonthEnd(t *testing.T) {
	if got := DueDateIn("2027-02", 31); got != "2027-02-28" {
		t.Fatalf("got %s", got)
	}
}

func TestOrderChargesSplitsRemainder(t *testing.T) {
	order := Order{Status: OrderApproved, TotalCents: 100, Installments: 3, FirstDueDate: "2027-01-31"}
	charges, err := OrderCharges(order, nil)
	if err != nil || len(charges) != 3 {
		t.Fatalf("charges=%v err=%v", charges, err)
	}
	if charges[2].AmountCents != 34 || charges[1].DueDate != "2027-02-28" {
		t.Fatalf("unexpected: %+v", charges)
	}
}

func TestSubscriptionChargesSkipsBilledMonths(t *testing.T) {
	s := Subscription{Status: SubscriptionActive, StartMonth: "2026-11", BilledThrough: "2026-11", DueDay: 5, AmountCents: 1}
	charges := SubscriptionCharges(s, "2027-01")
	if len(charges) != 2 || charges[0].Reference != "2026-12" {
		t.Fatalf("unexpected: %+v", charges)
	}
	s.Status = SubscriptionPaused
	if SubscriptionCharges(s, "2027-01") != nil {
		t.Fatal("paused subscription must not be charged")
	}
}
