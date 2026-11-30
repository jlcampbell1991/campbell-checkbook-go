package handlers

import (
	"bytes"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

func TestNestedTransactionCreate(t *testing.T) {
	funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "Lower": domain.Lower, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
	if err != nil {
		t.Fatalf("template parse error: %v", err)
	}
	repo := &mockCreateRepo{}
	// Base transaction router
	txRouter := TransactionRoutes(tmpl, repo)
	r := chi.NewRouter()
	// Flat routes (optional)
	r.Mount("/transactions", txRouter)
	// Nested POST route reusing same transaction router
	r.Mount("/accounts/{account_id}/line-items/{line_item_id}/transactions", txRouter)

	// Prepare form without line_item_id (empty), include account_id
	form := url.Values{}
	form.Set("date", "2023-01-01")
	form.Set("memo", "Nested Test Memo")
	form.Set("amount", "99.99")
	form.Set("category", "TestCat")
	form.Set("account_id", "accNested")
	// line_item_id omitted to test fallback from URL
	req := httptest.NewRequest(http.MethodPost, "/accounts/accNested/line-items/liNested/transactions", bytes.NewBufferString(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect status, got %d", w.Code)
	}
	if !repo.createCalled {
		t.Fatalf("repo Create not called")
	}
	if repo.createdTx == nil || repo.createdTx.LineItemID != "liNested" {
		t.Fatalf("transaction LineItemID not set from URL, got %v", repo.createdTx)
	}
	// Verify line item balance update called correctly
	if !repo.updateCalled {
		t.Fatalf("repo UpdateLineItemBalance not called")
	}
	if repo.updatedID != "liNested" {
		t.Fatalf("unexpected line-item ID for balance update: %s", repo.updatedID)
	}
	if repo.updatedBal != repo.createdTx.LineItemBalance {
		t.Fatalf("expected balance %v, got %v", repo.createdTx.LineItemBalance, repo.updatedBal)
	}
	loc := w.Header().Get("Location")
	if loc != "/line-items/liNested" {
		t.Fatalf("unexpected redirect location: %s", loc)
	}
}
