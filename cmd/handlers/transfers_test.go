package handlers

import (
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/jlcampbell1991/campbell-checkbook-go/internal/db"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

func parseTemplates() *template.Template {
	tmpl, err := template.New("").Funcs(template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "DateFormat": domain.DateFormat, "Number": domain.Number}).ParseFiles("../../views/layouts/application.tmpl", "../../views/layouts/menu.tmpl", "../../views/transfers/add.tmpl")
	if err != nil {
		panic(err)
	}
	return tmpl
}

func TestTransferNewForm(t *testing.T) {
	tmpl := parseTemplates()
	mockRepo := &db.MockTransferRepo{}
	mockLineItemRepo := &db.MockLineItemRepo{ListActiveFn: func(ctx context.Context) ([]domain.LineItem, error) {
		return []domain.LineItem{{ID: "abc123", Name: "Source", Balance: nil}, {ID: "def456", Name: "Dest", Balance: nil}}, nil
	}}
	r := TransferRoutes(tmpl, mockRepo, mockLineItemRepo)

	req := httptest.NewRequest(http.MethodGet, "/new?line-item-id=abc123", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "<option value=\"abc123\" selected>") {
		t.Fatalf("response does not contain source select with correct selected option")
	}
}

func TestTransferCreateSuccess(t *testing.T) {
	tmpl := parseTemplates()
	inserted := false
	var capturedAmount float64
	mockRepo := &db.MockTransferRepo{InsertFn: func(ctx context.Context, tr domain.Transfer) (string, error) {
		inserted = true
		capturedAmount = tr.Amount
		return "new-id", nil
	}}
	mockLineItemRepo := &db.MockLineItemRepo{ListActiveFn: func(ctx context.Context) ([]domain.LineItem, error) {
		return []domain.LineItem{{ID: "abc123", Name: "Source", Balance: nil}, {ID: "def456", Name: "Dest", Balance: nil}}, nil
	}}
	r := TransferRoutes(tmpl, mockRepo, mockLineItemRepo)

	form := url.Values{}
	form.Set("source_line_item_id", "src1")
	form.Set("dest_line_item_id", "dst1")
	form.Set("amount", "12.34")
	form.Set("date", "2023-01-02")
	form.Set("memo", "test memo")
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected status %d, got %d", http.StatusSeeOther, w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "/line-items/src1" {
		t.Fatalf("unexpected redirect location: %s", loc)
	}
	if !inserted {
		t.Fatalf("repo Insert was not called")
	}
	if capturedAmount != 12.34 {
		t.Fatalf("amount not parsed correctly, got %f", capturedAmount)
	}
}

func TestTransferCreateValidation(t *testing.T) {
	tmpl := parseTemplates()
	mockRepo := &db.MockTransferRepo{}
	mockLineItemRepo := &db.MockLineItemRepo{ListActiveFn: func(ctx context.Context) ([]domain.LineItem, error) {
		return []domain.LineItem{{ID: "abc123", Name: "Source", Balance: nil}, {ID: "def456", Name: "Dest", Balance: nil}}, nil
	}}
	r := TransferRoutes(tmpl, mockRepo, mockLineItemRepo)

	cases := []struct {
		name   string
		values url.Values
	}{
		{"missing source", url.Values{"dest_line_item_id": {"dst"}, "amount": {"10"}, "date": {"2023-01-01"}}},
		{"missing dest", url.Values{"source_line_item_id": {"src"}, "amount": {"10"}, "date": {"2023-01-01"}}},
		{"same ids", url.Values{"source_line_item_id": {"same"}, "dest_line_item_id": {"same"}, "amount": {"10"}, "date": {"2023-01-01"}}},
		{"invalid amount", url.Values{"source_line_item_id": {"src"}, "dest_line_item_id": {"dst"}, "amount": {"abc"}, "date": {"2023-01-01"}}},
		{"invalid date", url.Values{"source_line_item_id": {"src"}, "dest_line_item_id": {"dst"}, "amount": {"10"}, "date": {"not-a-date"}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.values.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected 400 Bad Request, got %d", w.Code)
			}
		})
	}
}
