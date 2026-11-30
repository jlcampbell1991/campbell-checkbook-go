package handlers

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

func TestTransactionEditPostRedirectWithReferer(t *testing.T) {
	funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "Lower": domain.Lower, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
	if err != nil {
		t.Fatalf("template parse error: %v", err)
	}
	repo := &mockEditRepo{showTx: domain.Transaction{ID: "tx1", Date: time.Now(), Memo: "Old Memo", Amount: 5.0, Category: "withdrawal", AccountID: "acc1", LineItemID: "li1"}}
	repo.lineItem = domain.LineItem{ID: "li1", Name: "TestItem", Balance: func() *float64 { b := 20.0; return &b }()}
	router := TransactionRoutes(tmpl, repo)

	// Perform GET with Referer header to capture prev_url
	referer := "http://example.com/transactions"
	getReq := httptest.NewRequest(http.MethodGet, "/tx1/edit", nil)
	getReq.Header.Set("Referer", referer)
	getW := httptest.NewRecorder()
	router.ServeHTTP(getW, getReq)
	if getW.Code != http.StatusOK {
		t.Fatalf("GET edit page expected 200, got %d", getW.Code)
	}
	body := getW.Body.String()
	// Extract hidden prev_url value
	search := "name=\"prev_url\" value=\""
	idx := strings.Index(body, search)
	if idx == -1 {
		t.Fatalf("prev_url hidden field not found in edit form")
	}
	start := idx + len(search)
	end := strings.Index(body[start:], "\"")
	if end == -1 {
		t.Fatalf("unable to parse prev_url value")
	}
	prevURL := body[start : start+end]

	// Build POST form including prev_url
	form := url.Values{}
	form.Set("date", "2023-01-01")
	form.Set("memo", "New Memo")
	form.Set("amount", "10.00")
	form.Set("category", "deposit")
	form.Set("account_id", "acc1")
	form.Set("line_item_id", "li1")
	form.Set("prev_url", prevURL)
	postReq := httptest.NewRequest(http.MethodPost, "/tx1/edit", strings.NewReader(form.Encode()))
	postReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	postW := httptest.NewRecorder()
	router.ServeHTTP(postW, postReq)
	if postW.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect, got %d", postW.Code)
	}
	if loc := postW.Header().Get("Location"); loc != referer {
		t.Fatalf("expected redirect to %s, got %s", referer, loc)
	}
}
