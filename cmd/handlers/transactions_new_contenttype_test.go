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

type mockTxnRepo struct{}

func (m *mockTxnRepo) Index(page int) ([]domain.Transaction, error) { return nil, nil }
func (m *mockTxnRepo) Create(ctx context.Context, tx domain.Transaction) (string, error) {
    return "id", nil
}

func TestTransactionNewContentType(t *testing.T) {
    funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "Lower": domain.Lower}
    tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
    if err != nil {
        t.Fatalf("template parse error: %v", err)
    }

    // Service‑level route
    r := chi.NewRouter()
    r.Mount("/transactions", TransactionRoutes(tmpl, &mockTxnRepo{}))

    // Nested route – replicate logic from main.go
    r.Get("/accounts/{account_id}/line-items/{line_item_id}/transactions/new", func(w http.ResponseWriter, r *http.Request) {
        accountID := chi.URLParam(r, "account_id")
        lineItemID := chi.URLParam(r, "line_item_id")
        data := struct {
            AccountID  string
            LineItemID string
        }{AccountID: accountID, LineItemID: lineItemID}
        w.Header().Set("Content-Type", "text/html; charset=utf-8")
        if err := tmpl.ExecuteTemplate(w, "transactions_add.tmpl", data); err != nil {
            t.Fatalf("template error: %v", err)
        }
    })

    tests := []struct {
        name string
        url  string
    }{{
        name: "service",
        url:  "/transactions/new?account_id=acc&line_item_id=li",
    }, {
        name: "nested",
        url:  "/accounts/acc/line-items/li/transactions/new",
    }}

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            rec := httptest.NewRecorder()
            req := httptest.NewRequest(http.MethodGet, tt.url, nil)
            r.ServeHTTP(rec, req)
            if rec.Code != http.StatusOK {
                t.Fatalf("expected 200, got %d", rec.Code)
            }
            if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
                t.Fatalf("wrong Content-Type: %s", ct)
            }
            if !bytes.Contains(rec.Body.Bytes(), []byte("New Transaction")) {
                t.Fatalf("response missing form title")
            }
        })
    }
}
