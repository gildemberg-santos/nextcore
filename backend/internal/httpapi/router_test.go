package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gildemberg-santos/nextcore/api/internal/platform/ratelimit"
	"github.com/gildemberg-santos/nextcore/api/internal/repository"
	"github.com/gildemberg-santos/nextcore/api/internal/service"
)

type client struct {
	t    *testing.T
	http *http.Client
	base string
}

func (c client) call(method, path string, body any, wantStatus int) map[string]any {
	c.t.Helper()
	var reader io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	}
	request, _ := http.NewRequest(method, c.base+"/api/v1/admin"+path, reader)
	response, err := c.http.Do(request)
	if err != nil {
		c.t.Fatal(err)
	}
	defer response.Body.Close()
	var envelope map[string]any
	_ = json.NewDecoder(response.Body).Decode(&envelope)
	if response.StatusCode != wantStatus {
		c.t.Fatalf("%s %s: status %d, want %d (%v)", method, path, response.StatusCode, wantStatus, envelope)
	}
	return envelope
}

func data(envelope map[string]any) map[string]any { return envelope["data"].(map[string]any) }

func items(envelope map[string]any) []any { return envelope["data"].([]any) }

// TestAdminFlow needs MONGO_TEST_URI and is skipped without it.
func TestAdminFlow(t *testing.T) {
	uri := os.Getenv("MONGO_TEST_URI")
	if uri == "" {
		t.Skip("MONGO_TEST_URI not set")
	}
	ctx := context.Background()
	store, err := repository.Connect(ctx, uri, "nextcore_test_"+time.Now().Format("150405000000"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close(ctx)
	if err := store.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	auth := service.NewAuth(store)
	const password = "test-only-password"
	if _, err := auth.BootstrapOwner(ctx, "Test", "owner@example.test", password); err != nil {
		t.Fatal(err)
	}
	limiter, _ := ratelimit.New(5, time.Minute)
	server := httptest.NewServer(NewRouter(Dependencies{
		Auth: auth, Business: service.NewBusiness(store, time.UTC),
		CookieName: "test_admin", LoginLimiter: limiter, Logger: slog.Default(),
	}))
	defer server.Close()
	jar, _ := cookiejar.New(nil)
	c := client{t: t, http: &http.Client{Jar: jar}, base: server.URL}

	c.call("GET", "/customers", nil, 401)
	forged, _ := http.NewRequest("POST", server.URL+"/api/v1/admin/auth/logout", nil)
	forged.Header.Set("Origin", "https://attacker.example")
	response, err := c.http.Do(forged)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin mutation: status %d", response.StatusCode)
	}
	c.call("POST", "/auth/login", map[string]string{"email": "owner@example.test", "password": "wrong"}, 401)
	c.call("POST", "/auth/login", map[string]string{"email": "Owner@Example.test", "password": password}, 200)

	customer := data(c.call("POST", "/customers", map[string]any{"name": "Cliente Teste", "status": "active"}, 201))
	id := customer["id"].(string)

	month := time.Now().UTC().Format("2006-01")
	today := time.Now().UTC().Format("2006-01-02")
	order := map[string]any{
		"customerId": id, "title": "Sistema", "totalCents": 100000, "installments": 3,
		"firstDueDate": today, "status": "quote",
	}
	orderID := data(c.call("POST", "/orders", order, 201))["id"].(string)
	if got := len(items(c.call("GET", "/charges", nil, 200))); got != 0 {
		t.Fatalf("quote must not be charged, got %d", got)
	}
	order["status"] = "approved"
	c.call("PUT", "/orders/"+orderID, order, 200)
	charges := items(c.call("GET", "/charges", nil, 200))
	if len(charges) != 3 {
		t.Fatalf("want 3 installments, got %d", len(charges))
	}
	first := charges[0].(map[string]any)
	firstID := first["id"].(string)
	c.call("POST", "/charges/"+firstID+"/pay", map[string]string{}, 200)
	c.call("POST", "/charges/"+firstID+"/pay", map[string]string{}, 409)
	c.call("DELETE", "/orders/"+orderID, nil, 422)
	c.call("DELETE", "/customers/"+id, nil, 422)

	// Changing the total keeps the paid installment and splits the rest.
	order["totalCents"] = 133333
	c.call("PUT", "/orders/"+orderID, order, 200)
	var sum float64
	for _, item := range items(c.call("GET", "/charges", nil, 200)) {
		sum += item.(map[string]any)["amountCents"].(float64)
	}
	if sum != 133333 {
		t.Fatalf("charges must add up to the total, got %v", sum)
	}

	subscription := map[string]any{
		"customerId": id, "title": "Suporte", "amountCents": 5000, "dueDay": 31,
		"startMonth": month, "status": "active",
	}
	c.call("POST", "/subscriptions", subscription, 201)
	c.call("GET", "/charges", nil, 200)
	if got := len(items(c.call("GET", "/charges", nil, 200))); got != 4 {
		t.Fatalf("monthly charge must be created once, got %d charges", got)
	}

	c.call("POST", "/cash", map[string]any{"type": "out", "amountCents": 1000, "date": today, "description": "Despesa"}, 201)
	flow := data(c.call("GET", "/cash?month="+month, nil, 200))
	want := first["amountCents"].(float64) - 1000
	if flow["closingCents"].(float64) != want {
		t.Fatalf("closing = %v, want %v", flow["closingCents"], want)
	}
	dashboard := data(c.call("GET", "/dashboard", nil, 200))
	if dashboard["monthlyRevenueCents"].(float64) != 5000 || dashboard["balanceCents"].(float64) != want {
		t.Fatalf("unexpected dashboard: %v", dashboard)
	}

	history := dashboard["history"].([]any)
	current := history[len(history)-1].(map[string]any)
	if len(history) != 6 || current["month"] != month || current["balanceCents"].(float64) != want ||
		current["outCents"].(float64) != 1000 {
		t.Fatalf("unexpected history: %v", history)
	}
	var receivable float64
	for _, item := range dashboard["receivables"].([]any) {
		receivable += item.(map[string]any)["amountCents"].(float64)
	}
	if receivable != dashboard["pendingCents"].(float64)-dashboard["overdueCents"].(float64) {
		t.Fatalf("receivables %v do not match pending: %v", receivable, dashboard)
	}
	approved := dashboard["ordersByStatus"].([]any)[1].(map[string]any)
	if approved["count"].(float64) != 1 || approved["totalCents"].(float64) != 133333 {
		t.Fatalf("unexpected orders by status: %v", dashboard["ordersByStatus"])
	}

	// Demonstration: nothing is billed until it is activated.
	friend := data(c.call("POST", "/customers", map[string]any{"name": "Indicado", "status": "active", "referredById": id}, 201))["id"].(string)
	c.call("PUT", "/customers/"+id, map[string]any{"name": "Cliente Teste", "status": "active", "referredById": friend}, 422)
	c.call("DELETE", "/customers/"+id, nil, 422)
	trial := map[string]any{
		"customerId": friend, "title": "Agenda", "amountCents": 10000, "dueDay": 31,
		"status": "trial", "trialEndDate": time.Now().UTC().AddDate(0, 0, 10).Format("2006-01-02"),
	}
	before := len(items(c.call("GET", "/charges", nil, 200)))
	trialID := data(c.call("POST", "/subscriptions", trial, 201))["id"].(string)
	if got := len(items(c.call("GET", "/charges", nil, 200))); got != before {
		t.Fatalf("a demonstration must not be billed, got %d charges", got-before)
	}
	if got := len(data(c.call("GET", "/dashboard", nil, 200))["trials"].([]any)); got != 1 {
		t.Fatalf("want 1 trial on the dashboard, got %d", got)
	}
	referral := func() (string, float64) {
		first := items(c.call("GET", "/referrals", nil, 200))[0].(map[string]any)
		state := first["referred"].([]any)[0].(map[string]any)["state"].(string)
		return state, first["discountPercent"].(float64)
	}
	if state, percent := referral(); state != "trial" || percent != 0 {
		t.Fatalf("referral during trial = %s %v", state, percent)
	}
	trial["status"] = "active"
	activated := data(c.call("PUT", "/subscriptions/"+trialID, trial, 200))
	if activated["startMonth"] != month {
		t.Fatalf("activation must start this month, got %v", activated["startMonth"])
	}
	if state, percent := referral(); state != "waiting" || percent != 0 {
		t.Fatalf("referral before first payment = %s %v", state, percent)
	}
	for _, item := range items(c.call("GET", "/charges", nil, 200)) {
		if charge := item.(map[string]any); charge["customerId"] == friend {
			c.call("POST", "/charges/"+charge["id"].(string)+"/pay", map[string]string{}, 200)
		}
	}
	if state, percent := referral(); state != "qualified" || percent != 10 {
		t.Fatalf("referral after payment = %s %v", state, percent)
	}
	// The discount applies to fees generated from now on.
	discounted := data(c.call("POST", "/subscriptions", map[string]any{
		"customerId": id, "title": "Extra", "amountCents": 20000, "dueDay": 31, "startMonth": month, "status": "active",
	}, 201))["id"].(string)
	var fee float64
	for _, item := range items(c.call("GET", "/charges", nil, 200)) {
		if charge := item.(map[string]any); charge["sourceId"] == discounted {
			fee = charge["amountCents"].(float64)
		}
	}
	if fee != 18000 {
		t.Fatalf("discounted fee = %v, want 18000", fee)
	}
	c.call("PUT", "/subscriptions/"+trialID, map[string]any{
		"customerId": friend, "title": "Agenda", "amountCents": 10000, "dueDay": 31,
		"status": "trial", "trialEndDate": today,
	}, 422)

	// Changing the password rotates the session and retires the old password.
	change := func(current, next string) map[string]string {
		return map[string]string{"currentPassword": current, "newPassword": next}
	}
	const next = "another-test-password"
	otherJar, _ := cookiejar.New(nil)
	other := client{t: t, http: &http.Client{Jar: otherJar}, base: server.URL}
	c.call("POST", "/auth/password", change("wrong", next), 422)
	c.call("POST", "/auth/password", change(password, "short"), 422)
	// A login elsewhere replaces the session, so sign in again here afterwards.
	other.call("POST", "/auth/login", map[string]string{"email": "owner@example.test", "password": password}, 200)
	other.call("POST", "/auth/password", change(password, next), 204)
	other.call("GET", "/auth/me", nil, 200)
	c.call("GET", "/auth/me", nil, 401)
	other.call("POST", "/auth/login", map[string]string{"email": "owner@example.test", "password": password}, 401)
	c.call("POST", "/auth/login", map[string]string{"email": "owner@example.test", "password": next}, 200)

	c.call("POST", "/auth/logout", nil, 204)
	c.call("GET", "/customers", nil, 401)
}
