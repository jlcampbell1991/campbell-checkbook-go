package handlers

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type mockBudgetRepo struct {
	items []domain.LineItem
	err   error
}

func (m *mockBudgetRepo) ListActiveWithBudget(ctx context.Context) ([]domain.LineItem, error) {
	return m.items, m.err
}

func TestBudgetHandlerIndex(t *testing.T) {
	// Prepare template with required funcs
	tmpl, err := template.New("").Funcs(template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "DateFormat": domain.DateFormat, "Number": domain.Number}).ParseGlob("../../views/**/*.tmpl")
	if err != nil {
		t.Fatalf("parse templates: %v", err)
	}
	// Prepare mock data
	bud1 := 100.0
	bud2 := 0.0
	items := []domain.LineItem{{ID: "1", Name: "Item1", Budget: &bud1}, {ID: "2", Name: "Item2", Budget: &bud2}, {ID: "3", Name: "Item3", Budget: nil}}
	repo := &mockBudgetRepo{items: items}
	handler := &budgetService{repo: repo, tmpl: tmpl}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	handler.index(w, req)
	res := w.Result()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", res.StatusCode)
	}
	body := w.Body.String()
	// Expect only Item1 appears with doubled budget 200.00
	if !bytes.Contains([]byte(body), []byte("Item1")) {
		t.Errorf("expected Item1 in response")
	}
	if !bytes.Contains([]byte(body), []byte("$200.00")) {
		t.Errorf("expected doubled budget $200.00 in response")
	}
	// Total should be $200.00
	if !bytes.Contains([]byte(body), []byte("<strong>$200.00</strong>")) {
		t.Errorf("expected total $200.00 in response")
	}
	// Ensure Item2 and Item3 are not present
	if bytes.Contains([]byte(body), []byte("Item2")) {
		t.Errorf("Item2 should be omitted due to zero budget")
	}
	if bytes.Contains([]byte(body), []byte("Item3")) {
		t.Errorf("Item3 should be omitted due to nil budget")
	}
}

func TestBudgetHandlerError(t *testing.T) {
	tmpl, _ := template.New("").Funcs(template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "DateFormat": domain.DateFormat, "Number": domain.Number}).ParseGlob("../../views/**/*.tmpl")
	repo := &mockBudgetRepo{err: fmt.Errorf("db error")}
	handler := &budgetService{repo: repo, tmpl: tmpl}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	handler.index(w, req)
	if w.Result().StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 status on repo error")
	}
}
