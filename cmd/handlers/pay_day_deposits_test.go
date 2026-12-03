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

// mock implementations

type mockPayDayRepo struct {
	indexFn  func(context.Context) ([]domain.PayDay, error)
	insertFn func(context.Context, domain.PayDayDeposit) (string, error)
}

func (m *mockPayDayRepo) Index(ctx context.Context) ([]domain.PayDay, error) { return m.indexFn(ctx) }
func (m *mockPayDayRepo) InsertDeposit(ctx context.Context, dep domain.PayDayDeposit) (string, error) {
	return m.insertFn(ctx, dep)
}

type mockLineItemRepo struct {
	listFn func(context.Context) ([]domain.LineItem, error)
}

func (m *mockLineItemRepo) ListActive(ctx context.Context) ([]domain.LineItem, error) {
	return m.listFn(ctx)
}

// minimal templates needed for rendering
var testTmpl = template.Must(template.New("").Parse(`{{define "application.tmpl"}}<html><head><title>{{.Title}}</title></head><body>{{.Body}}</body></html>{{end}} {{define "pay_day_deposits_form.tmpl"}}<form></form>{{end}}`))

func TestNewPayDayDepositHandler(t *testing.T) {
	pdRepo := &mockPayDayRepo{indexFn: func(context.Context) ([]domain.PayDay, error) { return []domain.PayDay{{ID: "1", Name: "PD1"}}, nil }}
	liRepo := &mockLineItemRepo{listFn: func(context.Context) ([]domain.LineItem, error) {
		return []domain.LineItem{{ID: "li1", Name: "Item1"}}, nil
	}}
	r := PayDayDepositRoutes(testTmpl, pdRepo, liRepo)
	req := httptest.NewRequest(http.MethodGet, "/new", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("<form")) {
		t.Fatalf("response does not contain form")
	}
}

func TestCreatePayDayDepositHandler(t *testing.T) {
	captured := struct{ dep domain.PayDayDeposit }{}
	pdRepo := &mockPayDayRepo{insertFn: func(ctx context.Context, d domain.PayDayDeposit) (string, error) {
		captured.dep = d
		return "new-id", nil
	}}
	r := PayDayDepositRoutes(testTmpl, pdRepo, nil)
	form := "amount=100.5&pay_day_id=1&line_item_id=li1&date=2023-01-02"
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(form))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect status, got %d", w.Code)
	}
	loc := w.Header().Get("Location")
	expected := "/line-items/li1"
	if loc != expected {
		t.Fatalf("expected redirect to %s, got %s", expected, loc)
	}
	if captured.dep.Amount != 100.5 || captured.dep.LineItemID != "li1" {
		t.Fatalf("deposit not captured correctly: %+v", captured.dep)
	}
}
