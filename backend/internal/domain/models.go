package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	CustomerLead     = "lead"
	CustomerActive   = "active"
	CustomerInactive = "inactive"

	OrderQuote       = "quote"
	OrderApproved    = "approved"
	OrderDevelopment = "development"
	OrderDelivered   = "delivered"
	OrderCancelled   = "cancelled"

	SubscriptionTrial     = "trial"
	SubscriptionActive    = "active"
	SubscriptionPaused    = "paused"
	SubscriptionCancelled = "cancelled"

	SourceOrder        = "order"
	SourceSubscription = "subscription"

	ChargePending = "pending"
	ChargePaid    = "paid"

	CashIn  = "in"
	CashOut = "out"
)

// Referral programme: each paying referred customer takes this much off the
// referrer's monthly fees, up to the maximum.
const (
	ReferralPercent    = 10
	ReferralMaxPercent = 100
)

const (
	DateLayout  = "2006-01-02"
	MonthLayout = "2006-01"

	maxShort        = 160
	maxLong         = 2000
	maxAmountCents  = 100_000_000_00 // R$ 100 million
	MaxInstallments = 60
)

type Customer struct {
	ID       string `bson:"_id" json:"id"`
	Name     string `bson:"name" json:"name"`
	Company  string `bson:"company" json:"company"`
	Email    string `bson:"email" json:"email"`
	Phone    string `bson:"phone" json:"phone"`
	Document string `bson:"document" json:"document"`
	Notes    string `bson:"notes" json:"notes"`
	Status   string `bson:"status" json:"status"`
	// ReferredByID is the customer who brought this one.
	ReferredByID string    `bson:"referredById" json:"referredById"`
	CreatedAt    time.Time `bson:"createdAt" json:"createdAt"`
}

// Order is the purchase of a custom system.
type Order struct {
	ID           string    `bson:"_id" json:"id"`
	CustomerID   string    `bson:"customerId" json:"customerId"`
	Title        string    `bson:"title" json:"title"`
	Description  string    `bson:"description" json:"description"`
	TotalCents   int64     `bson:"totalCents" json:"totalCents"`
	Installments int       `bson:"installments" json:"installments"`
	FirstDueDate string    `bson:"firstDueDate" json:"firstDueDate"`
	Status       string    `bson:"status" json:"status"`
	CreatedAt    time.Time `bson:"createdAt" json:"createdAt"`
}

type Subscription struct {
	ID          string `bson:"_id" json:"id"`
	CustomerID  string `bson:"customerId" json:"customerId"`
	Title       string `bson:"title" json:"title"`
	AmountCents int64  `bson:"amountCents" json:"amountCents"`
	DueDay      int    `bson:"dueDay" json:"dueDay"`
	StartMonth  string `bson:"startMonth" json:"startMonth"`
	Status      string `bson:"status" json:"status"`
	// Demonstration period; nothing is billed while Status is trial.
	TrialStartDate string `bson:"trialStartDate" json:"trialStartDate"`
	TrialEndDate   string `bson:"trialEndDate" json:"trialEndDate"`
	// BilledThrough is the last month already turned into a charge.
	BilledThrough string    `bson:"billedThrough" json:"-"`
	CreatedAt     time.Time `bson:"createdAt" json:"createdAt"`
}

// Charge is an amount a customer owes. Reference is unique per source.
type Charge struct {
	ID          string `bson:"_id" json:"id"`
	CustomerID  string `bson:"customerId" json:"customerId"`
	SourceType  string `bson:"sourceType" json:"sourceType"`
	SourceID    string `bson:"sourceId" json:"sourceId"`
	Reference   string `bson:"reference" json:"reference"`
	Description string `bson:"description" json:"description"`
	AmountCents int64  `bson:"amountCents" json:"amountCents"`
	DueDate     string `bson:"dueDate" json:"dueDate"`
	Status      string `bson:"status" json:"status"`
	PaidDate    string `bson:"paidDate" json:"paidDate"`
}

// CashEntry is a manual cash flow line. Paid charges enter the cash flow by themselves.
type CashEntry struct {
	ID          string `bson:"_id" json:"id"`
	Type        string `bson:"type" json:"type"`
	AmountCents int64  `bson:"amountCents" json:"amountCents"`
	Date        string `bson:"date" json:"date"`
	Category    string `bson:"category" json:"category"`
	Description string `bson:"description" json:"description"`
}

func ValidDate(value string) bool {
	_, err := time.Parse(DateLayout, value)
	return err == nil
}

func ValidMonth(value string) bool {
	_, err := time.Parse(MonthLayout, value)
	return err == nil
}

// AddMonths shifts a YYYY-MM month.
func AddMonths(month string, delta int) string {
	t, err := time.Parse(MonthLayout, month)
	if err != nil {
		return ""
	}
	return t.AddDate(0, delta, 0).Format(MonthLayout)
}

// DueDateIn returns day inside month, clamped to the last day of that month.
func DueDateIn(month string, day int) string {
	t, err := time.Parse(MonthLayout, month)
	if err != nil {
		return ""
	}
	if last := t.AddDate(0, 1, -1).Day(); day > last {
		day = last
	}
	return fmt.Sprintf("%s-%02d", month, day)
}

func text(value *string, label string, limit int, required bool) error {
	*value = strings.TrimSpace(*value)
	if required && *value == "" {
		return invalid("Informe " + label + ".")
	}
	if utf8.RuneCountInString(*value) > limit {
		return invalid(fmt.Sprintf("O campo %s aceita até %d caracteres.", label, limit))
	}
	return nil
}

func amount(cents int64) error {
	if cents <= 0 || cents > maxAmountCents {
		return invalid("Informe um valor maior que zero.")
	}
	return nil
}

func oneOf(value string, options ...string) error {
	for _, option := range options {
		if value == option {
			return nil
		}
	}
	return invalid("Opção inválida.")
}

func first(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func (c *Customer) Validate() error {
	err := first(
		text(&c.Name, "o nome", maxShort, true),
		text(&c.Company, "a empresa", maxShort, false),
		text(&c.Email, "o e-mail", maxShort, false),
		text(&c.Phone, "o telefone", maxShort, false),
		text(&c.Document, "o CPF/CNPJ", maxShort, false),
		text(&c.Notes, "as observações", maxLong, false),
		text(&c.ReferredByID, "quem indicou", maxShort, false),
		oneOf(c.Status, CustomerLead, CustomerActive, CustomerInactive),
	)
	if err == nil && c.Email != "" && !strings.Contains(c.Email, "@") {
		return invalid("E-mail inválido.")
	}
	return err
}

func (o *Order) Validate() error {
	if err := first(
		text(&o.CustomerID, "o cliente", maxShort, true),
		text(&o.Title, "o nome do sistema", maxShort, true),
		text(&o.Description, "a descrição", maxLong, false),
		oneOf(o.Status, OrderQuote, OrderApproved, OrderDevelopment, OrderDelivered, OrderCancelled),
		amount(o.TotalCents),
	); err != nil {
		return err
	}
	if o.Installments < 1 || o.Installments > MaxInstallments {
		return invalid(fmt.Sprintf("As parcelas devem ficar entre 1 e %d.", MaxInstallments))
	}
	if !ValidDate(o.FirstDueDate) {
		return invalid("Informe o primeiro vencimento.")
	}
	return nil
}

// Billable reports whether the order should have open charges.
func (o Order) Billable() bool { return o.Status != OrderQuote && o.Status != OrderCancelled }

func (s *Subscription) Validate() error {
	if err := first(
		text(&s.CustomerID, "o cliente", maxShort, true),
		text(&s.Title, "o nome da assinatura", maxShort, true),
		oneOf(s.Status, SubscriptionTrial, SubscriptionActive, SubscriptionPaused, SubscriptionCancelled),
		amount(s.AmountCents),
	); err != nil {
		return err
	}
	if s.DueDay < 1 || s.DueDay > 31 {
		return invalid("O dia de vencimento deve ficar entre 1 e 31.")
	}
	for _, date := range []string{s.TrialStartDate, s.TrialEndDate} {
		if date != "" && !ValidDate(date) {
			return invalid("Data de demonstração inválida.")
		}
	}
	if s.Status == SubscriptionTrial {
		if s.TrialEndDate == "" {
			return invalid("Informe o fim da demonstração.")
		}
		if s.TrialStartDate > s.TrialEndDate {
			return invalid("A demonstração não pode terminar antes de começar.")
		}
		return nil
	}
	// A demonstration has no first month until it is activated.
	if s.StartMonth == "" && s.TrialEndDate != "" {
		return nil
	}
	if !ValidMonth(s.StartMonth) || s.StartMonth < "2000-01" {
		return invalid("Informe o mês de início.")
	}
	return nil
}

func (e *CashEntry) Validate() error {
	if err := first(
		oneOf(e.Type, CashIn, CashOut),
		amount(e.AmountCents),
		text(&e.Category, "a categoria", maxShort, false),
		text(&e.Description, "a descrição", maxShort, true),
	); err != nil {
		return err
	}
	if !ValidDate(e.Date) {
		return invalid("Informe a data.")
	}
	return nil
}

// OrderCharges splits what is still owed into the installments not yet paid.
func OrderCharges(o Order, paid []Charge) ([]Charge, error) {
	if !o.Billable() {
		return nil, nil
	}
	remaining := o.TotalCents
	used := map[string]bool{}
	for _, charge := range paid {
		remaining -= charge.AmountCents
		used[charge.Reference] = true
	}
	if remaining < 0 {
		return nil, invalid("O total não pode ser menor que o valor já pago.")
	}
	if remaining == 0 {
		return nil, nil
	}

	var free []int
	for n := 1; n <= o.Installments; n++ {
		if !used[installmentReference(n)] {
			free = append(free, n)
		}
	}
	if len(free) == 0 || remaining < int64(len(free)) {
		return nil, invalid("Ajuste o número de parcelas: há saldo sem parcela disponível.")
	}

	start, _ := time.Parse(DateLayout, o.FirstDueDate)
	month := start.Format(MonthLayout)
	share := remaining / int64(len(free))
	charges := make([]Charge, 0, len(free))
	for i, n := range free {
		value := share
		if i == len(free)-1 {
			value = remaining - share*int64(len(free)-1)
		}
		charges = append(charges, Charge{
			CustomerID:  o.CustomerID,
			SourceType:  SourceOrder,
			SourceID:    o.ID,
			Reference:   installmentReference(n),
			Description: fmt.Sprintf("%s (%d/%d)", o.Title, n, o.Installments),
			AmountCents: value,
			DueDate:     DueDateIn(AddMonths(month, n-1), start.Day()),
			Status:      ChargePending,
		})
	}
	return charges, nil
}

func installmentReference(n int) string { return fmt.Sprintf("%03d", n) }

// SubscriptionCharges returns the months still unbilled up to month, inclusive.
func SubscriptionCharges(s Subscription, month string) []Charge {
	if s.Status != SubscriptionActive {
		return nil
	}
	next := s.StartMonth
	if s.BilledThrough != "" && AddMonths(s.BilledThrough, 1) > next {
		next = AddMonths(s.BilledThrough, 1)
	}
	var charges []Charge
	for ; next != "" && next <= month; next = AddMonths(next, 1) {
		charges = append(charges, Charge{
			CustomerID:  s.CustomerID,
			SourceType:  SourceSubscription,
			SourceID:    s.ID,
			Reference:   next,
			Description: fmt.Sprintf("%s (%s/%s)", s.Title, next[5:], next[:4]),
			AmountCents: s.AmountCents,
			DueDate:     DueDateIn(next, s.DueDay),
			Status:      ChargePending,
		})
	}
	return charges
}
