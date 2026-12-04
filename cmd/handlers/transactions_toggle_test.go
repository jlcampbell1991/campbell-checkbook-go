package handlers

import (
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type mockToggleRepo struct {
	// capture calls
	showTx       domain.Transaction
	updateCalled bool
	updatedTx    domain.Transaction
}

func (m *mockToggleRepo) Index(page int) ([]domain.Transaction, error) { return nil, nil }
func (m *mockToggleRepo) Create(ctx context.Context, tx domain.Transaction) (string, error) {
	return "", nil
}
func (m *mockToggleRepo) GetLineItem(ctx context.Context, id string) (domain.LineItem, error) {
	return domain.LineItem{}, nil
}
func (m *mockToggleRepo) Show(ctx context.Context, id string) (domain.Transaction, error) {
	return m.showTx, nil
}
func (m *mockToggleRepo) Update(ctx context.Context, tx domain.Transaction) error {
	m.updateCalled = true
	m.updatedTx = tx
	return nil
}
func (m *mockToggleRepo) UpdateLineItemBalance(ctx context.Context, id string, bal float64) error {
	return nil
}
func (m *mockToggleRepo) DeleteByID(ctx context.Context, id string) error { return nil }

func (m *mockToggleRepo) FindByTransferID(ctx context.Context, transferID string) ([]domain.Transaction, error) {
	return nil, nil
}

func TestToggleReconciledHandler(t *testing.T) {
	// initial transaction not reconciled
	repo := &mockToggleRepo{showTx: domain.Transaction{ID: "tx1", Reconciled: false}}
	funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "Lower": domain.Lower, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
	if err != nil {
		t.Fatalf("template parse error: %v", err)
	}
	router := TransactionRoutes(tmpl, repo)
	// request toggling to true (opposite of false)
	req := httptest.NewRequest(http.MethodGet, "/tx1/toggle-reconciled?reconciled=true", nil)
	req.Header.Set("Referer", "/transactions")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected status %d, got %d", http.StatusSeeOther, w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "/transactions" {
		t.Fatalf("expected redirect to /transactions, got %s", loc)
	}
	if !repo.updateCalled {
		t.Fatalf("repo.Update not called")
	}
	if repo.updatedTx.Reconciled != true {
		t.Fatalf("expected reconciled flag true, got %v", repo.updatedTx.Reconciled)
	}
}
