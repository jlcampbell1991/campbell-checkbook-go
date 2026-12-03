package handlers

import (
    "context"
    "net/http"
    "net/http/httptest"
    "net/url"
    "strings"
    "testing"
    "github.com/go-chi/chi/v5"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
    "html/template"
)

// stubPayDayRepo implements PayDayRepository for testing.
type stubPayDayRepo struct{}

func (s *stubPayDayRepo) List(ctx context.Context) ([]domain.PayDay, error) {
    return []domain.PayDay{{ID: "pd1", Name: "PayDay 1"}}, nil
}

func (s *stubPayDayRepo) InsertDeposit(ctx context.Context, dep domain.PayDayDeposit) (string, error) {
    return "dep1", nil
}

func TestPayDayDepositNew(t *testing.T) {
    funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
    if err != nil {
        t.Fatalf("parse templates: %v", err)
    }
    r := chi.NewRouter()
    r.Mount("/pay-day-deposits", PayDayDepositRoutes(tmpl, &stubPayDayRepo{}))

    req := httptest.NewRequest("GET", "/pay-day-deposits/new?line-item-id=li1", nil)
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    if w.Code != http.StatusOK {
        t.Fatalf("expected 200, got %d", w.Code)
    }
    if !strings.Contains(w.Body.String(), "<form") {
        t.Fatalf("response does not contain form")
    }
}

func TestPayDayDepositCreate(t *testing.T) {
    funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
    if err != nil {
        t.Fatalf("parse templates: %v", err)
    }
    r := chi.NewRouter()
    r.Mount("/pay-day-deposits", PayDayDepositRoutes(tmpl, &stubPayDayRepo{}))

    form := url.Values{}
    form.Set("amount", "100")
    form.Set("payDay", "pd1")
    form.Set("lineItem", "li1")
    form.Set("date", "2026-11-20")
    req := httptest.NewRequest("POST", "/pay-day-deposits", strings.NewReader(form.Encode()))
    req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    if w.Code != http.StatusSeeOther {
        t.Fatalf("expected 303 SeeOther, got %d", w.Code)
    }
    loc := w.Header().Get("Location")
    if loc != "/line-items/li1" {
        t.Fatalf("unexpected redirect location: %s", loc)
    }
}
