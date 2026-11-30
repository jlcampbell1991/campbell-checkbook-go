package handlers

import (
	"bytes"
	"html/template"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type mockTransactionRepo struct{}

func (m *mockTransactionRepo) ToggleReconciled(id string, reconciled bool) error { return nil }

func (m *mockTransactionRepo) Index(page int) ([]domain.Transaction, error) {
	// Return a single transaction with known values.
	t := domain.Transaction{
		ID:              "tx1",
		Date:            timeNow(), // placeholder, will set below
		Memo:            "Test Memo",
		Amount:          123.45,
		Category:        "testcat",
		LineItemID:      "li1",
		LineItem:        "Item 1",
		LineItemBalance: 100.0,
		Reconciled:      false,
		AccountID:       "acc1",
		LocationID:      "loc1",
	}
	return []domain.Transaction{t}, nil
}

// helper to provide a constant time for test stability.
func timeNow() time.Time { return time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC) }

func TestTransactionsIndexHandler(t *testing.T) {
	// Parse templates with helpers.
	funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
	if err != nil {
		t.Fatalf("failed to parse templates: %v", err)
	}
	// Initialize handler with mock repo.
	InitTransactions(&mockTransactionRepo{}, tmpl)
	r := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/transactions?page=2", nil)
	TransactionsIndex(r, req)
	if r.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", r.Code)
	}
	body := r.Body.String()
	if !bytes.Contains([]byte(body), []byte("Test Memo")) {
		t.Fatalf("response does not contain memo: %s", body)
	}
	if !bytes.Contains([]byte(body), []byte("/transactions?page=3")) {
		t.Fatalf("next link not correct: %s", body)
	}
}
