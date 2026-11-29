package handlers

import (
	"bytes"
	"html/template"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type mockTransactionRepoCategory struct{ category string }

func (m *mockTransactionRepoCategory) Index(page int) ([]domain.Transaction, error) {
	return []domain.Transaction{{
		ID:              "tx1",
		Date:            timeNow(),
		Memo:            "Memo",
		Amount:          10,
		Category:        m.category,
		LineItemID:      "li1",
		LineItem:        "Item",
		LineItemBalance: 10,
		Reconciled:      false,
		AccountID:       "a",
		LocationID:      "l",
	}}, nil
}

func TestTransactionsIndexCategoryClass(t *testing.T) {
	cases := []struct {
		name     string
		category string
		expected string
	}{
		{"withdrawal", "withdrawal", "withdrawal"},
		{"deposit", "deposit", "deposit"},
	}
	for _, c := range cases {
		c := c // capture range variable
		t.Run(c.name, func(t *testing.T) {
			mockRepo := &mockTransactionRepoCategory{category: c.category}
			funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "Lower": domain.Lower}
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
