package handlers

import (
	"bytes"
	"context"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
	"html/template"
	"net/http"
	"net/http/httptest"
	"testing"
)

// mockPayDayRepo2 implements PayDayRepo for tests.
type mockPayDayRepo2 struct {
	showFn     func(context.Context, string) (domain.PayDay, error)
	markPaidFn func(context.Context, string) error
	// other methods not needed for these tests
}

func (m *mockPayDayRepo2) Index(context.Context) ([]domain.PayDay, error) { return nil, nil }
func (m *mockPayDayRepo2) Show(ctx context.Context, id string) (domain.PayDay, error) {
	return m.showFn(ctx, id)
}
func (m *mockPayDayRepo2) GetDeposits(context.Context, string) ([]struct {
	domain.PayDayDeposit
	LineItemName string
}, error) {
	return nil, nil
}
func (m *mockPayDayRepo2) MarkPaid(ctx context.Context, id string) error {
	return m.markPaidFn(ctx, id)
}

var testTmpl2 = template.Must(template.New("").Parse(`{{define "application.tmpl"}}<html><head><title>{{.Title}}</title></head><body>{{.Body}}</body></html>{{end}} {{define "pay_days_get_paid"}}<form action="/pay-days/{{.PayDay.ID}}/pay" method="post"></form>{{end}}`))

func TestGetPaidHandler(t *testing.T) {
	pd := domain.PayDay{ID: "123", Name: "Payroll", Total: 1000.0, Active: true}
	repo := &mockPayDayRepo2{showFn: func(context.Context, string) (domain.PayDay, error) { return pd, nil }}
	r := PayDayRoutes(testTmpl2, repo)
	req := httptest.NewRequest(http.MethodGet, "/123/get-paid", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("/pay-days/123/pay")) {
		t.Fatalf("response does not contain expected form action: %s", w.Body.String())
	}
}

func TestPayDayPayHandler(t *testing.T) {
	called := false
	repo := &mockPayDayRepo2{markPaidFn: func(context.Context, string) error { called = true; return nil }}
	r := PayDayRoutes(testTmpl2, repo)
	req := httptest.NewRequest(http.MethodPost, "/123/pay", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect status 303, got %d", w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "/pay-days" {
		t.Fatalf("expected redirect to /pay-days, got %s", loc)
	}
	if !called {
		t.Fatalf("MarkPaid was not called")
	}
}
