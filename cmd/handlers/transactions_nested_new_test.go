package handlers

import (
	"bytes"
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type mockNestedRepo struct {
	createdTx    *domain.Transaction
	createCalled bool
}

func (m *mockNestedRepo) Index(page int) ([]domain.Transaction, error) { return nil, nil }
func (m *mockNestedRepo) GetAll() ([]domain.Transaction, error)        { return nil, nil }
func (m *mockNestedRepo) Create(ctx context.Context, tx domain.Transaction) (string, error) {
	m.createdTx = &tx
	m.createCalled = true
	return "new-id", nil
}
func (m *mockNestedRepo) GetLineItem(ctx context.Context, id string) (domain.LineItem, error) {
	bal := 10.0
	return domain.LineItem{ID: id, Name: "TestItem", Balance: &bal}, nil
}
func (m *mockNestedRepo) Show(ctx context.Context, id string) (domain.Transaction, error) {
	return domain.Transaction{}, nil
}
func (m *mockNestedRepo) Update(ctx context.Context, tx domain.Transaction) error { return nil }

func (m *mockNestedRepo) UpdateLineItemBalance(ctx context.Context, id string, bal float64) error {
	return nil
}
func (m *mockNestedRepo) DeleteByID(ctx context.Context, id string) error { return nil }

func (m *mockNestedRepo) FindByTransferID(ctx context.Context, transferID string) ([]domain.Transaction, error) {
	return nil, nil
}

func TestNestedTransactionNewForm(t *testing.T) {
	funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "Lower": domain.Lower, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
	if err != nil {
		t.Fatalf("template parse error: %v", err)
	}
	// Build router similar to main.go
	r := chi.NewRouter()
	// Flat routes (needed for repo dependency)
	r.Mount("/transactions", TransactionRoutes(tmpl, &mockNestedRepo{}))
	// Nested route registration
	r.Get("/accounts/{account_id}/line-items/{line_item_id}/transactions/new", func(w http.ResponseWriter, r *http.Request) {
		accountID := chi.URLParam(r, "account_id")
		lineItemID := chi.URLParam(r, "line_item_id")
		data := struct {
			AccountID  string
			LineItemID string
			Today      string
		}{AccountID: accountID, LineItemID: lineItemID, Today: ""}
		if err := tmpl.ExecuteTemplate(w, "transactions_add.tmpl", data); err != nil {
			t.Fatalf("template error: %v", err)
		}
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/accounts/acc123/line-items/li456/transactions/new", nil)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("New Transaction")) {
		t.Fatalf("response missing form title")
	}
}
