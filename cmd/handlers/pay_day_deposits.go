package handlers

import (
    "bytes"
        "fmt"
    "html/template"
    "log"
    "net/http"
    "strconv"
    "time"

    "github.com/go-chi/chi/v5"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/db"
)

// PayDayDepositService holds dependencies for the Pay Day Deposit handlers.
type PayDayDepositService struct {
    repo   db.PayDayRepository
    tmpl   *template.Template
}

// PayDayDepositRoutes returns a chi.Router exposing GET /new and POST / endpoints.
func PayDayDepositRoutes(t *template.Template, repo db.PayDayRepository) chi.Router {
    s := &PayDayDepositService{repo: repo, tmpl: t}
    r := chi.NewRouter()
    r.Get("/new", s.new)
    r.Post("/", s.create)
    return r
}

// new renders the form for creating a Pay Day Deposit.
func (s *PayDayDepositService) new(w http.ResponseWriter, r *http.Request) {
    // Optional line‑item ID can be supplied via query param.
    lineItemID := r.URL.Query().Get("line-item-id")

    // Fetch PayDays – stub may return empty slice.
    payDays, err := s.repo.List(r.Context())
    if err != nil {
        log.Printf("pay‑day list error: %v", err)
        http.Error(w, "internal server error", http.StatusInternalServerError)
        return
    }

    data := struct {
        Title        string
        Action       string
        Method       string
        MaybeDep     *domain.PayDayDeposit
        PayDays      []domain.PayDay
        Items        []domain.LineItem // empty – could be populated later
        MaybeItemId  string
        MaybePayDayId string
        Today        string
    }{
        Title:   "New Pay Day Deposit",
        Action:  "/pay-day-deposits",
        Method:  "post",
        PayDays: payDays,
        Items:   []domain.LineItem{},
        MaybeItemId: lineItemID,
        Today: time.Now().Format("2006-01-02"),
    }

    var body bytes.Buffer
    if err := s.tmpl.ExecuteTemplate(&body, "pay_day_deposits_add.tmpl", data); err != nil {
        log.Printf("pay‑day‑deposit add template error: %v", err)
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    page := struct {
        Title string
        Body  template.HTML
    }{Title: data.Title, Body: template.HTML(body.String())}
    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    if err := s.tmpl.ExecuteTemplate(w, "application.tmpl", page); err != nil {
        log.Printf("layout template error: %v", err)
        http.Error(w, err.Error(), http.StatusInternalServerError)
    }
}

// create parses the submitted form and persists a new Pay Day Deposit.
func (s *PayDayDepositService) create(w http.ResponseWriter, r *http.Request) {
    if err := r.ParseForm(); err != nil {
        http.Error(w, "invalid form data", http.StatusBadRequest)
        return
    }
    amountStr := r.FormValue("amount")
    payDayID := r.FormValue("payDay")
    lineItemID := r.FormValue("lineItem")
    dateStr := r.FormValue("date")
    if amountStr == "" || payDayID == "" || lineItemID == "" {
        http.Error(w, "missing required fields", http.StatusBadRequest)
        return
    }
    amt, err := strconv.ParseFloat(amountStr, 64)
    if err != nil {
        http.Error(w, "invalid amount", http.StatusBadRequest)
        return
    }
    // Parse date if provided, otherwise use today.
    var d time.Time
    if dateStr == "" {
        d = time.Now()
    } else {
        d, err = time.Parse("2006-01-02", dateStr)
        if err != nil {
            http.Error(w, "invalid date", http.StatusBadRequest)
            return
        }
    }
    dep := domain.PayDayDeposit{LineItemID: lineItemID, Amount: amt, Date: d}
    // Insert using repository.
    if _, err := s.repo.InsertDeposit(r.Context(), dep); err != nil {
        log.Printf("insert deposit error: %v", err)
        http.Error(w, "internal server error", http.StatusInternalServerError)
        return
    }
    // Redirect back to the line‑item page.
    redirect := fmt.Sprintf("/line-items/%s", lineItemID)
    http.Redirect(w, r, redirect, http.StatusSeeOther)
}
