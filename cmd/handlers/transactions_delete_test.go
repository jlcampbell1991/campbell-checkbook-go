package handlers

import (
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type mockDeleteRepo struct {
	// fields to capture calls
	showTx       domain.Transaction
	lineItemBal  float64
	updateCalled bool
	updatedID    string
	updatedBal   float64
	deleteCalled bool
	deletedID    string
}

func (m *mockDeleteRepo) Index(page int) ([]domain.Transaction, error) { return nil, nil }
func (m *mockDeleteRepo) Create(ctx context.Context, tx domain.Transaction) (string, error) {
	return "", nil
}
func (m *mockDeleteRepo) GetLineItem(ctx context.Context, id string) (domain.LineItem, error) {
	bal := m.lineItemBal
	return domain.LineItem{ID: id, Name: "TestItem", Balance: &bal}, nil
}
func (m *mockDeleteRepo) Show(ctx context.Context, id string) (domain.Transaction, error) {
	return m.showTx, nil
}
func (m *mockDeleteRepo) Update(ctx context.Context, tx domain.Transaction) error { return nil }
func (m *mockDeleteRepo) UpdateLineItemBalance(ctx context.Context, id string, bal float64) error {
	m.updateCalled = true
	m.updatedID = id
	m.updatedBal = bal
	return nil
}
func (m *mockDeleteRepo) Delete(ctx context.Context, id string) error {
	m.deleteCalled = true
	m.deletedID = id
	return nil
}

func TestTransactionDeleteHandler(t *testing.T) {
	// Prepare mock repo with a deposit transaction.
	repo := &mockDeleteRepo{
		showTx:      domain.Transaction{ID: "tx123", Amount: 10.0, Category: "deposit", LineItemID: "li1"},
		lineItemBal: 100.0,
	}
	funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "Lower": domain.Lower, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
	if err != nil {
		t.Fatalf("template parse error: %v", err)
	}
	router := TransactionRoutes(tmpl, repo)
	// Perform DELETE via GET request to the delete endpoint.
	req := httptest.NewRequest(http.MethodGet, "/tx123/delete", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect status 303, got %d", w.Code)
	}
	loc := w.Header().Get("Location")
	expectedLoc := "/line-items/li1"
	if loc != expectedLoc {
		t.Fatalf("expected redirect to %s, got %s", expectedLoc, loc)
	}
	if !repo.updateCalled {
		t.Fatalf("UpdateLineItemBalance not called")
	}
	if repo.updatedID != "li1" {
		t.Fatalf("UpdateLineItemBalance called with wrong ID: %s", repo.updatedID)
	}
	expectedBal := 90.0 // 100 - 10 (deposit deletion)
	if repo.updatedBal != expectedBal {
		t.Fatalf("expected new balance %v, got %v", expectedBal, repo.updatedBal)
	}
	if !repo.deleteCalled {
		t.Fatalf("Delete not called on repository")
	}
	if repo.deletedID != "tx123" {
		t.Fatalf("Delete called with wrong ID: %s", repo.deletedID)
	}
}
