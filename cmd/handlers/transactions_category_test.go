package handlers

import (
	"bytes"
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type mockTransactionRepoBalance struct{ balance float64 }

// helper to provide a constant time for test stability.
func timeNowCat() time.Time { return time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC) }

func (m *mockTransactionRepoBalance) UpdateLineItemBalance(ctx context.Context, id string, bal float64) error {
	return nil
}

func (m *mockTransactionRepoBalance) ToggleReconciled(id string, reconciled bool) error { return nil }

func (m *mockTransactionRepoBalance) Index(page int) ([]domain.Transaction, error) {
	return []domain.Transaction{{
		ID:              "tx1",
		Date:            timeNowCat(),
		Memo:            "Memo",
		Amount:          10,
		Category:        "ignore",
		LineItemID:      "li1",
		LineItem:        "Item",
		LineItemBalance: m.balance,
		Reconciled:      false,
		AccountID:       "a",
		LocationID:      "l",
	}}, nil
}

func TestTransactionsIndexBalanceClass(t *testing.T) {
	cases := []struct {
		name     string
		balance  float64
		expected string
	}{
		{"withdrawal", -5.0, "withdrawal"},
		{"depositZero", 0.0, "deposit"},
		{"depositPositive", 12.34, "deposit"},
	}
	for _, c := range cases {
		c := c // capture range variable
		t.Run(c.name, func(t *testing.T) {
			mockRepo := &mockTransactionRepoBalance{balance: c.balance}
			funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "Lower": domain.Lower, "DateFormat": domain.DateFormat, "Number": domain.Number}
			tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
			if err != nil {
				t.Fatalf("failed to parse templates: %v", err)
			}
			InitTransactions(mockRepo, tmpl)
			r := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/transactions", nil)
			TransactionsIndex(r, req)
			if r.Code != http.StatusOK {
				t.Fatalf("expected status 200, got %d", r.Code)
			}
			body := r.Body.String()
			if !bytes.Contains([]byte(body), []byte("class=\""+c.expected+"\"")) {
				t.Fatalf("expected class %s in output: %s", c.expected, body)
			}
		})
	}
}
