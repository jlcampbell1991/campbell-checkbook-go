package handlers

import (
	"bytes"
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type mockCreateRepo struct {
	createdTx    *domain.Transaction
	createCalled bool
	// New fields for line item balance update verification
	updateCalled bool
	updatedID    string
	updatedBal   float64
}

func (m *mockCreateRepo) Index(page int) ([]domain.Transaction, error) { return nil, nil }
func (m *mockCreateRepo) GetAll() ([]domain.Transaction, error)        { return nil, nil }
func (m *mockCreateRepo) Create(ctx context.Context, tx domain.Transaction) (string, error) {
	m.createdTx = &tx
	m.createCalled = true
	return "new-id", nil
}
func (m *mockCreateRepo) GetLineItem(ctx context.Context, id string) (domain.LineItem, error) {
	bal := 10.0
	return domain.LineItem{ID: id, Name: "TestItem", Balance: &bal}, nil
}
func (m *mockCreateRepo) Show(ctx context.Context, id string) (domain.Transaction, error) {
	return domain.Transaction{}, nil
}
func (m *mockCreateRepo) Update(ctx context.Context, tx domain.Transaction) error { return nil }
func (m *mockCreateRepo) DeleteByID(ctx context.Context, id string) error         { return nil }

func (m *mockCreateRepo) FindByTransferID(ctx context.Context, transferID string) ([]domain.Transaction, error) {
	return nil, nil
}

func (m *mockCreateRepo) UpdateLineItemBalance(ctx context.Context, id string, bal float64) error {
	m.updateCalled = true
	m.updatedID = id
	m.updatedBal = bal
	return nil
}

func TestTransactionNewForm(t *testing.T) {
	funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "Lower": domain.Lower, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
	if err != nil {
		t.Fatalf("template parse error: %v", err)
	}
	router := TransactionRoutes(tmpl, &mockCreateRepo{})
	// Use chi router directly.
	r := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/new", nil)
	router.ServeHTTP(r, req)
	if r.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", r.Code)
	}
	if !bytes.Contains(r.Body.Bytes(), []byte("New Transaction")) {
		t.Fatalf("response missing form title")
	}
}

func TestTransactionCreate(t *testing.T) {
	funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "Lower": domain.Lower, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
	if err != nil {
		t.Fatalf("template parse error: %v", err)
	}
	repo := &mockCreateRepo{}
	router := TransactionRoutes(tmpl, repo)
	form := url.Values{}
	form.Set("date", "2023-01-01")
	form.Set("memo", "Test Memo")
	form.Set("amount", "12.34")
	form.Set("category", "deposit")
	form.Set("account_id", "acc1")
	form.Set("line_item_id", "li1")
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect status, got %d", w.Code)
	}
	if !repo.createCalled {
		t.Fatalf("repo Create not called")
	}
	if repo.createdTx == nil {
		t.Fatalf("transaction not passed correctly")
	}
	if repo.createdTx.LineItem != "TestItem" {
		t.Fatalf("expected line item name 'TestItem', got %s", repo.createdTx.LineItem)
	}
	expectedBal := 22.34 // 10.0 + 12.34
	if repo.createdTx.LineItemBalance != expectedBal {
		t.Fatalf("expected line item balance %v, got %v", expectedBal, repo.createdTx.LineItemBalance)
	}
	// Verify redirect location contains line item path.
	loc := w.Header().Get("Location")
	if loc != "/line-items/li1" {
		t.Fatalf("unexpected redirect location: %s", loc)
	}
	// Verify that line item balance update was called with correct parameters.
	if !repo.updateCalled {
		t.Fatalf("repo UpdateLineItemBalance not called")
	}
	if repo.updatedID != "li1" {
		t.Fatalf("unexpected line-item ID for balance update: %s", repo.updatedID)
	}
	if repo.updatedBal != expectedBal {
		t.Fatalf("expected balance %v, got %v", expectedBal, repo.updatedBal)
	}
}

func TestTransactionCreateWithdrawal(t *testing.T) {
	funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "Lower": domain.Lower, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
	if err != nil {
		t.Fatalf("template parse error: %v", err)
	}
	repo := &mockCreateRepo{}
	router := TransactionRoutes(tmpl, repo)
	form := url.Values{}
	form.Set("date", "2023-01-01")
	form.Set("memo", "Withdraw Memo")
	form.Set("amount", "12.34")
	form.Set("category", "withdrawal")
	form.Set("account_id", "acc2")
	form.Set("line_item_id", "li2")
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect status, got %d", w.Code)
	}
	if repo.createdTx == nil {
		t.Fatalf("transaction not passed correctly")
	}
	if repo.createdTx.LineItem != "TestItem" {
		t.Fatalf("expected line item name 'TestItem', got %s", repo.createdTx.LineItem)
	}
	expectedBal := -2.34 // 10.0 - 12.34
	if repo.createdTx.LineItemBalance != expectedBal {
		t.Fatalf("expected line item balance %v, got %v", expectedBal, repo.createdTx.LineItemBalance)
	}
	// Verify that line item balance update was called with correct parameters.
	if !repo.updateCalled {
		t.Fatalf("repo UpdateLineItemBalance not called")
	}
	if repo.updatedID != "li2" {
		t.Fatalf("unexpected line-item ID for balance update: %s", repo.updatedID)
	}
	if repo.updatedBal != expectedBal {
		t.Fatalf("expected balance %v, got %v", expectedBal, repo.updatedBal)
	}
}
