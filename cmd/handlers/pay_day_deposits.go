package handlers

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

// PayDayDepositRepo provides access to Pay Days and deposit insertion.
type PayDayDepositRepo interface {
	Index(ctx context.Context) ([]domain.PayDay, error)
	InsertDeposit(ctx context.Context, dep domain.PayDayDeposit) (string, error)
}

// LineItemRepo provides access to line items for the dropdown.
type PayDayLineItemRepo interface {
	ListActive(ctx context.Context) ([]domain.LineItem, error)
}

// PayDayDepositRoutes registers routes for creating Pay Day Deposits.
func PayDayDepositRoutes(t *template.Template, pdRepo PayDayDepositRepo, liRepo PayDayLineItemRepo) chi.Router {
	r := chi.NewRouter()
	r.Get("/new", func(w http.ResponseWriter, r *http.Request) {
		newPayDayDeposit(w, r, t, pdRepo, liRepo)
	})
	r.Post("/", func(w http.ResponseWriter, r *http.Request) {
		createPayDayDeposit(w, r, t, pdRepo)
	})
	return r
}

// newPayDayDeposit renders the form for a new deposit.
func newPayDayDeposit(w http.ResponseWriter, r *http.Request, tmpl *template.Template, pdRepo PayDayDepositRepo, liRepo PayDayLineItemRepo) {
	ctx := r.Context()
	maybeItemID := r.URL.Query().Get("line_item_id")
	// Fetch pay days and line items.
	payDays, err := pdRepo.Index(ctx)
	if err != nil {
		log.Printf("pay day index error: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	items, err := liRepo.ListActive(ctx)
	if err != nil {
		log.Printf("line item list error: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	data := struct {
		Title           string
		Action          string
		Method          string
		PayDays         []domain.PayDay
		Items           []domain.LineItem
		MaybeLineItemID string
		Today           string
	}{
		Title:           "New Pay Day Deposit",
		Action:          "/pay-day-deposits",
		Method:          "post",
		PayDays:         payDays,
		Items:           items,
		MaybeLineItemID: maybeItemID,
		Today:           time.Now().Format("2006-01-02"),
	}
	var body bytes.Buffer
	if err := tmpl.ExecuteTemplate(&body, "pay_day_deposits_form.tmpl", data); err != nil {
		log.Printf("deposit form template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	page := struct {
		Title string
		Body  template.HTML
	}{Title: data.Title, Body: template.HTML(body.String())}
	if err := tmpl.ExecuteTemplate(w, "application.tmpl", page); err != nil {
		log.Printf("layout template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// createPayDayDeposit processes the submitted form.
func createPayDayDeposit(w http.ResponseWriter, r *http.Request, tmpl *template.Template, pdRepo PayDayDepositRepo) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form data", http.StatusBadRequest)
		return
	}
	amountStr := r.FormValue("amount")
	payDayID := r.FormValue("pay_day_id")
	lineItemID := r.FormValue("line_item_id")
	dateStr := r.FormValue("date")
	if amountStr == "" || payDayID == "" || lineItemID == "" || dateStr == "" {
		http.Error(w, "missing required fields", http.StatusBadRequest)
		return
	}
	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil {
		http.Error(w, "invalid amount", http.StatusBadRequest)
		return
	}
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		http.Error(w, "invalid date", http.StatusBadRequest)
		return
	}
	dep := domain.PayDayDeposit{LineItemID: lineItemID, Amount: amount, Date: date}
	if _, err := pdRepo.InsertDeposit(r.Context(), dep); err != nil {
		log.Printf("deposit insert error: %v", err)
		http.Error(w, "failed to create deposit", http.StatusInternalServerError)
		return
	}
	// Redirect to line item page.
	http.Redirect(w, r, fmt.Sprintf("/line-items/%s", lineItemID), http.StatusSeeOther)
}
