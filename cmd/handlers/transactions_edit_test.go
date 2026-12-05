package handlers

import (
	"bytes"
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type mockEditRepo struct {
	showCalled              bool
	showID                  string
	showTx                  domain.Transaction
	updateCalled            bool
	updatedTx               domain.Transaction
	getLineItemCalled       bool
	lineItemID              string
	lineItem                domain.LineItem
	updateLineItemBalCalled bool
	updatedLineItemID       string
	updatedLineItemBal      float64
}

func (m *mockEditRepo) Index(page int) ([]domain.Transaction, error) { return nil, nil }
func (m *mockEditRepo) Create(ctx context.Context, tx domain.Transaction) (string, error) {
	return "", nil
}
func (m *mockEditRepo) GetLineItem(ctx context.Context, id string) (domain.LineItem, error) {
	m.getLineItemCalled = true
	m.lineItemID = id
	return m.lineItem, nil
}
func (m *mockEditRepo) Show(ctx context.Context, id string) (domain.Transaction, error) {
	m.showCalled = true
	m.showID = id
	return m.showTx, nil
}
func (m *mockEditRepo) Update(ctx context.Context, tx domain.Transaction) error {
	m.updateCalled = true
	m.updatedTx = tx
	return nil
}
func (m *mockEditRepo) UpdateLineItemBalance(ctx context.Context, id string, bal float64) error {
	m.updateLineItemBalCalled = true
	m.updatedLineItemID = id
	m.updatedLineItemBal = bal
	return nil
}

func (m *mockEditRepo) DeleteByID(ctx context.Context, id string) error { return nil }

func (m *mockEditRepo) FindByTransferID(ctx context.Context, transferID string) ([]domain.Transaction, error) {
	return nil, nil
}

func TestTransactionEditGet(t *testing.T) {
	funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "Lower": domain.Lower, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
	if err != nil {
		t.Fatalf("template parse error: %v", err)
	}
	repo := &mockEditRepo{showTx: domain.Transaction{ID: "tx1", Date: time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC), Memo: "Test Memo", Amount: 12.34, Category: "deposit", AccountID: "acc1", LineItemID: "li1"}}
	router := TransactionRoutes(tmpl, repo)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/tx1/edit", nil)
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	body := w.Body.String()
	if !bytes.Contains([]byte(body), []byte("Edit Transaction")) {
		t.Fatalf("response missing title")
	}
	if !bytes.Contains([]byte(body), []byte("Test Memo")) {
		t.Fatalf("response missing memo")
	}
}

func TestTransactionEditPost(t *testing.T) {
	funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "Lower": domain.Lower, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
	if err != nil {
		t.Fatalf("template parse error: %v", err)
	}
	repo := &mockEditRepo{showTx: domain.Transaction{ID: "tx1", Date: time.Now(), Memo: "Old Memo", Amount: 5.0, Category: "withdrawal", AccountID: "acc1", LineItemID: "li1"}}
	repo.lineItem = domain.LineItem{ID: "li1", Name: "TestItem", Balance: func() *float64 { b := 20.0; return &b }()}
	router := TransactionRoutes(tmpl, repo)
	form := url.Values{}
	form.Set("date", "2023-01-01")
	form.Set("memo", "New Memo")
	form.Set("amount", "10.00")
	form.Set("category", "deposit")
	form.Set("account_id", "acc1")
	form.Set("line_item_id", "li1")
	req := httptest.NewRequest(http.MethodPost, "/tx1/edit", bytes.NewBufferString(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect, got %d", w.Code)
	}
	if !repo.updateCalled {
		t.Fatalf("repo Update not called")
	}
	if repo.updatedTx.Memo != "New Memo" || repo.updatedTx.Amount != 10.0 || repo.updatedTx.Category != "deposit" {
		t.Fatalf("transaction not updated correctly: %+v", repo.updatedTx)
	}
	expectedBal := 25.0 // original 20 + (10 - 5) deposit
	if repo.updatedTx.LineItemBalance != expectedBal {
		t.Fatalf("expected line item balance %v, got %v", expectedBal, repo.updatedTx.LineItemBalance)
	}
	if !repo.updateLineItemBalCalled || repo.updatedLineItemBal != expectedBal {
		t.Fatalf("UpdateLineItemBalance not called correctly")
	}
}
