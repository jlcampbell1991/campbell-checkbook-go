package handlers

import (
    "fmt"
    "bytes"
    "context"
    "html/template"
    "net/http"
    "net/http/httptest"
    "testing"
    "github.com/go-chi/chi/v5"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

// MockLineItemRepo implements the LineItemRepo interface for testing.
type MockLineItemRepo struct {
    ShowFn                func(ctx context.Context, id string) (domain.LineItem, error)
    GetTransactionsFn     func(ctx context.Context, lineItemID string, page int) ([]domain.Transaction, error)
    GetPayDayDepositsFn  func(ctx context.Context, lineItemID string) ([]domain.PayDayDeposit, error)
    DeleteTransactionFn   func(ctx context.Context, lineItemID, txID string) error
}

func (m *MockLineItemRepo) Show(ctx context.Context, id string) (domain.LineItem, error) {
    return m.ShowFn(ctx, id)
}
func (m *MockLineItemRepo) GetTransactions(ctx context.Context, lineItemID string, page int) ([]domain.Transaction, error) {
    return m.GetTransactionsFn(ctx, lineItemID, page)
}
func (m *MockLineItemRepo) GetPayDayDeposits(ctx context.Context, lineItemID string) ([]domain.PayDayDeposit, error) {
    return m.GetPayDayDepositsFn(ctx, lineItemID)
}
func (m *MockLineItemRepo) DeleteTransaction(ctx context.Context, lineItemID, txID string) error {
    return m.DeleteTransactionFn(ctx, lineItemID, txID)
}

func loadTemplates() *template.Template {
    // Parse all templates for rendering.
    tmpl, err := template.New("").Funcs(template.FuncMap{
        "IsWithdrawal": func(v interface{}) string { return "" },
        "Format":        func(v interface{}) string { return "" },
        "Value":         func(v interface{}) interface{} { return v },
        "DateFormat":    func(v interface{}) string { return "" },
        "Number":        func(v interface{}) string { return "" },
    }).ParseGlob("../../views/*/*.tmpl")
    if err != nil {
        panic(err)
    }
    return tmpl
}

func TestShowLineItemSuccess(t *testing.T) {
    tmpl := loadTemplates()
    mock := &MockLineItemRepo{
        ShowFn: func(ctx context.Context, id string) (domain.LineItem, error) {
            return domain.LineItem{ID: id, Name: "Test Item", AccountID: "acc1"}, nil
        },
        GetTransactionsFn: func(ctx context.Context, lineItemID string, page int) ([]domain.Transaction, error) {
            return []domain.Transaction{{ID: "tx1", Memo: "First"}, {ID: "tx2", Memo: "Second"}}, nil
        },
        GetPayDayDepositsFn: func(ctx context.Context, lineItemID string) ([]domain.PayDayDeposit, error) {
            return []domain.PayDayDeposit{}, nil
        },
        DeleteTransactionFn: func(ctx context.Context, lineItemID, txID string) error { return nil },
    }

    r := chi.NewRouter()
    r.Get("/line-items/{id}", func(w http.ResponseWriter, r *http.Request) {
        showLineItem(w, r, tmpl, mock)
    })

    req := httptest.NewRequest("GET", "/line-items/123", nil)
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)

    if w.Code != http.StatusOK {
        t.Fatalf("expected status 200, got %d", w.Code)
    }
    body := w.Body.String()
    if !bytes.Contains([]byte(body), []byte("First")) || !bytes.Contains([]byte(body), []byte("Second")) {
        t.Fatalf("response body does not contain transaction memos: %s", body)
    }
}

func TestShowLineItemTransactionError(t *testing.T) {
    tmpl := loadTemplates()
    mock := &MockLineItemRepo{
        ShowFn: func(ctx context.Context, id string) (domain.LineItem, error) {
            return domain.LineItem{ID: id, Name: "Test Item", AccountID: "acc1"}, nil
        },
        GetTransactionsFn: func(ctx context.Context, lineItemID string, page int) ([]domain.Transaction, error) {
            return nil, fmt.Errorf("db error")
        },
        GetPayDayDepositsFn: func(ctx context.Context, lineItemID string) ([]domain.PayDayDeposit, error) {
            return nil, nil
        },
        DeleteTransactionFn: func(ctx context.Context, lineItemID, txID string) error { return nil },
    }

    r := chi.NewRouter()
    r.Get("/line-items/{id}", func(w http.ResponseWriter, r *http.Request) {
        showLineItem(w, r, tmpl, mock)
    })

    req := httptest.NewRequest("GET", "/line-items/123", nil)
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)

    if w.Code != http.StatusInternalServerError {
        t.Fatalf("expected status 500, got %d", w.Code)
    }
    if !bytes.Contains(w.Body.Bytes(), []byte("Unable to load transactions")) {
        t.Fatalf("expected error message in response body: %s", w.Body.String())
    }
}
