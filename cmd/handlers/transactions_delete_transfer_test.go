package handlers

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

func TestTransactionDeleteTransferHandler(t *testing.T) {
	// Two transactions sharing a TransferID, with different line items.
	tx1 := domain.Transaction{ID: "tx1", Amount: 20.0, Category: "deposit", LineItemID: "liA", TransferID: "tr123"}
	tx2 := domain.Transaction{ID: "tx2", Amount: 20.0, Category: "withdrawal", LineItemID: "liB", TransferID: "tr123"}
	repo := &mockDeleteRepo{
		showTx:           tx1,
		txs:              []domain.Transaction{tx1, tx2},
		lineItemBalances: map[string]float64{"liA": 200.0, "liB": 300.0},
	}
	funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "Lower": domain.Lower, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
	if err != nil {
		t.Fatalf("template parse error: %v", err)
	}
	router := TransactionRoutes(tmpl, repo)
	// Delete the first transaction (part of transfer)
	req := httptest.NewRequest(http.MethodGet, "/tx1/delete", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect status 303, got %d", w.Code)
	}
	// Expect redirects to the line item of the original transaction.
	expectedLoc := "/line-items/liA"
	if loc := w.Header().Get("Location"); loc != expectedLoc {
		t.Fatalf("expected redirect to %s, got %s", expectedLoc, loc)
	}
	// Verify balance updates: deposit reduces balance, withdrawal increases balance.
	if len(repo.updateCalls) != 2 {
		t.Fatalf("expected 2 UpdateLineItemBalance calls, got %d", len(repo.updateCalls))
	}
	// Find updates for each line item.
	balMap := map[string]float64{}
	for _, c := range repo.updateCalls {
		balMap[c.ID] = c.Bal
	}
	// liA had 200, deposit of 20 should reduce to 180.
	if balMap["liA"] != 180.0 {
		t.Fatalf("expected liA balance 180, got %v", balMap["liA"])
	}
	// liB had 300, withdrawal of 20 should increase to 320.
	if balMap["liB"] != 320.0 {
		t.Fatalf("expected liB balance 320, got %v", balMap["liB"])
	}
	// Verify both transactions deleted.
	if len(repo.deleteCalls) != 2 {
		t.Fatalf("expected 2 Delete calls, got %d", len(repo.deleteCalls))
	}
	expectedDeletes := map[string]bool{"tx1": true, "tx2": true}
	for _, id := range repo.deleteCalls {
		if !expectedDeletes[id] {
			t.Fatalf("unexpected delete ID %s", id)
		}
		delete(expectedDeletes, id)
	}
	if len(expectedDeletes) != 0 {
		t.Fatalf("not all expected IDs deleted, remaining: %v", expectedDeletes)
	}
}
