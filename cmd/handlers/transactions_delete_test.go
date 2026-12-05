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
	showTx           domain.Transaction
	txs              []domain.Transaction
	lineItemBalances map[string]float64
	updateCalls      []struct {
		ID  string
		Bal float64
	}
	deleteCalls []string
}

func (m *mockDeleteRepo) Index(page int) ([]domain.Transaction, error) { return nil, nil }
func (m *mockDeleteRepo) Create(ctx context.Context, tx domain.Transaction) (string, error) {
	return "", nil
}
func (m *mockDeleteRepo) GetLineItem(ctx context.Context, id string) (domain.LineItem, error) {
	bal, ok := m.lineItemBalances[id]
	if !ok {
		bal = 0
	}
	return domain.LineItem{ID: id, Name: "TestItem", Balance: &bal}, nil
}
func (m *mockDeleteRepo) Show(ctx context.Context, id string) (domain.Transaction, error) {
	return m.showTx, nil
}
func (m *mockDeleteRepo) Update(ctx context.Context, tx domain.Transaction) error { return nil }
func (m *mockDeleteRepo) UpdateLineItemBalance(ctx context.Context, id string, bal float64) error {
	m.updateCalls = append(m.updateCalls, struct {
		ID  string
		Bal float64
	}{ID: id, Bal: bal})
	return nil
}

func (m *mockDeleteRepo) FindByTransferID(ctx context.Context, transferID string) ([]domain.Transaction, error) {
	var result []domain.Transaction
	for _, tx := range m.txs {
		if tx.TransferID == transferID {
			result = append(result, tx)
		}
	}
	return result, nil
}
func (m *mockDeleteRepo) DeleteByID(ctx context.Context, id string) error {
	m.deleteCalls = append(m.deleteCalls, id)
	return nil
}

func TestTransactionDeleteHandler(t *testing.T) {
	// Prepare mock repo with a deposit transaction.
	repo := &mockDeleteRepo{
		showTx:           domain.Transaction{ID: "tx123", Amount: 10.0, Category: "deposit", LineItemID: "li1"},
		txs:              []domain.Transaction{{ID: "tx123", Amount: 10.0, Category: "deposit", LineItemID: "li1"}},
		lineItemBalances: map[string]float64{"li1": 100.0},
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
	if len(repo.updateCalls) != 1 {
		t.Fatalf("UpdateLineItemBalance called %d times, expected 1", len(repo.updateCalls))
	}
	if repo.updateCalls[0].ID != "li1" {
		t.Fatalf("UpdateLineItemBalance called with wrong ID: %s", repo.updateCalls[0].ID)
	}
	expectedBal := 90.0 // 100 - 10 (deposit deletion)
	if repo.updateCalls[0].Bal != expectedBal {
		t.Fatalf("expected new balance %v, got %v", expectedBal, repo.updateCalls[0].Bal)
	}
	if len(repo.deleteCalls) != 1 {
		t.Fatalf("Delete called %d times, expected 1", len(repo.deleteCalls))
	}
	if repo.deleteCalls[0] != "tx123" {
		t.Fatalf("Delete called with wrong ID: %s", repo.deleteCalls[0])
	}
}
