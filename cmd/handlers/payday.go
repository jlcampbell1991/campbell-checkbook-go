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
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/db"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

// PayDayRepo defines repository methods needed by handlers.
type PayDayRepo interface {
	Index(ctx context.Context) ([]domain.PayDay, error)
	Show(ctx context.Context, id string) (domain.PayDay, error)
	GetDeposits(ctx context.Context, payDayID string) ([]struct {
		domain.PayDayDeposit
		LineItemName string
	}, error)
	Insert(ctx context.Context, req *domain.PayDayReq) (*domain.PayDay, error)
	Update(ctx context.Context, req *domain.PayDayReq, id string) (*domain.PayDay, error)
}

// payDayService aggregates dependencies for PayDay handlers.
type payDayService struct {
	repo         PayDayRepo
	accountRepo  *db.AccountRepository
	lineItemRepo *db.LineItemRepository
	txRepo       *db.TransactionRepository
	tmpl         *template.Template
}

// PayDayRoutes registers routes for pay day related pages.
func PayDayRoutes(t *template.Template, pdRepo PayDayRepo, acctRepo *db.AccountRepository, liRepo *db.LineItemRepository, txRepo *db.TransactionRepository) chi.Router {
	service := &payDayService{repo: pdRepo, accountRepo: acctRepo, lineItemRepo: liRepo, txRepo: txRepo, tmpl: t}
	r := chi.NewRouter()
	// Existing routes
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		payDays, err := pdRepo.Index(r.Context())
		if err != nil {
			log.Printf("pay day index error: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		data := struct {
			Title   string
			PayDays []domain.PayDay
			Body    template.HTML
		}{
			Title:   "Pay Days",
			PayDays: payDays,
		}
		var bodyBuf bytes.Buffer
		if err := t.ExecuteTemplate(&bodyBuf, "pay_days_body", data); err != nil {
			log.Printf("pay day body template error: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data.Body = template.HTML(bodyBuf.String())
		if err := t.ExecuteTemplate(w, "application.tmpl", data); err != nil {
			log.Printf("pay day layout template error: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	// Show route
	r.Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		payDay, err := pdRepo.Show(r.Context(), id)
		if err != nil {
			http.Error(w, "pay day not found", http.StatusNotFound)
			return
		}
		deposits, err := pdRepo.GetDeposits(r.Context(), id)
		if err != nil {
			log.Printf("pay day deposits retrieval error for id %s: %v", id, err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		var total float64
		for _, d := range deposits {
			total += d.Amount
		}
		data := struct {
			Title    string
			PayDay   domain.PayDay
			Deposits []struct {
				domain.PayDayDeposit
				LineItemName string
			}
			DepositsTotal float64
			Body          template.HTML
		}{
			Title:         payDay.Name,
			PayDay:        payDay,
			Deposits:      deposits,
			DepositsTotal: total,
		}
		var bodyBuf bytes.Buffer
		if err := t.ExecuteTemplate(&bodyBuf, "pay_days_show", data); err != nil {
			log.Printf("pay day show template error: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data.Body = template.HTML(bodyBuf.String())
		if err := t.ExecuteTemplate(w, "application.tmpl", data); err != nil {
			log.Printf("pay day layout template error: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})
	// New Pay Day form routes
	r.Get("/new", service.new)
	r.Post("/", service.create)
	r.Get("/{id}/edit", service.edit)
	r.Post("/{id}/edit", service.update)
	// Get Paid route
	r.Get("/{id}/get-paid", func(w http.ResponseWriter, r *http.Request) {
		getPaidHandler(w, r, t, pdRepo, txRepo)
	})
	return r
}

// getPaidHandler remains unchanged.
func getPaidHandler(w http.ResponseWriter, r *http.Request, tmpl *template.Template, pdRepo PayDayRepo, txRepo TransactionRepo) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")

	// Load PayDay
	payDay, err := pdRepo.Show(ctx, id)
	if err != nil {
		http.Error(w, "pay day not found", http.StatusNotFound)
		return
	}

	// Load deposits
	deposits, err := pdRepo.GetDeposits(ctx, id)
	if err != nil {
		log.Printf("pay day deposits retrieval error for %s: %v", id, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	for _, d := range deposits {
		// Retrieve line item for name and current balance
		li, err := txRepo.GetLineItem(ctx, d.LineItemID)
		if err != nil {
			log.Printf("line item %s lookup error: %v", d.LineItemID, err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		// Compute new balance (add deposit amount)
		var current float64
		if li.Balance != nil {
			current = *li.Balance
		}
		newBal := current + d.Amount

		// Build transaction
		tx := domain.Transaction{
			Date:            time.Now(),
			Memo:            fmt.Sprintf("Pay Day %s", payDay.Name),
			Amount:          d.Amount,
			Category:        "deposit",
			LineItemID:      d.LineItemID,
			AccountID:       "",
			Reconciled:      true, // Pay Day transactions are automatically reconciled
			LineItem:        li.Name,
			LineItemBalance: newBal,
		}

		// Update line item balance then create transaction
		if err := txRepo.UpdateLineItemBalance(ctx, d.LineItemID, newBal); err != nil {
			log.Printf("balance update error for line item %s: %v", d.LineItemID, err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		if _, err := txRepo.Create(ctx, tx); err != nil {
			log.Printf("transaction create error: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}
	http.Redirect(w, r, "/transactions", http.StatusSeeOther)
}

// new renders the form for creating a Pay Day.
func (s *payDayService) new(w http.ResponseWriter, r *http.Request) {
	accounts, err := s.accountRepo.Index(r.Context())
	if err != nil {
		log.Printf("account index error: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	data := struct {
		Title    string
		Action   string
		Method   string
		Accounts []domain.Account
	}{
		Title:    "New Pay Day",
		Action:   "/pay-days",
		Method:   "post",
		Accounts: accounts,
	}
	var body bytes.Buffer
	if err := s.tmpl.ExecuteTemplate(&body, "pay_days_form.tmpl", data); err != nil {
		log.Printf("pay day form template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	page := struct {
		Title string
		Body  template.HTML
	}{Title: data.Title, Body: template.HTML(body.String())}
	if err := s.tmpl.ExecuteTemplate(w, "application.tmpl", page); err != nil {
		log.Printf("layout template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// create processes the new Pay Day form submission.
func (s *payDayService) create(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form data", http.StatusBadRequest)
		return
	}
	name := r.FormValue("name")
	totalStr := r.FormValue("total")
	accountID := r.FormValue("account")
	if name == "" || totalStr == "" || accountID == "" {
		http.Error(w, "missing required fields", http.StatusBadRequest)
		return
	}
	total, err := strconv.ParseFloat(totalStr, 64)
	if err != nil {
		http.Error(w, "invalid total", http.StatusBadRequest)
		return
	}
	req := &domain.PayDayReq{Name: name, Total: total, AccountID: accountID}
	if _, err := s.repo.Insert(r.Context(), req); err != nil {
		log.Printf("pay day insert error: %v", err)
		http.Error(w, "failed to create pay day", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/pay-days", http.StatusSeeOther)
}

// edit renders the edit form for an existing Pay Day.
func (s *payDayService) edit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	payDay, err := s.repo.Show(r.Context(), id)
	if err != nil {
		http.Error(w, "pay day not found", http.StatusNotFound)
		return
	}
	accounts, err := s.accountRepo.Index(r.Context())
	if err != nil {
		log.Printf("account index error: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	data := struct {
		Title    string
		Action   string
		Method   string
		PayDay   domain.PayDay
		Accounts []domain.Account
	}{
		Title:    "Edit Pay Day",
		Action:   fmt.Sprintf("/pay-days/%s/edit", id),
		Method:   "post",
		PayDay:   payDay,
		Accounts: accounts,
	}
	var body bytes.Buffer
	if err := s.tmpl.ExecuteTemplate(&body, "pay_days_form.tmpl", data); err != nil {
		log.Printf("pay day edit form template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	page := struct {
		Title string
		Body  template.HTML
	}{Title: data.Title, Body: template.HTML(body.String())}
	if err := s.tmpl.ExecuteTemplate(w, "application.tmpl", page); err != nil {
		log.Printf("layout template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// update processes the edit Pay Day form submission.
func (s *payDayService) update(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form data", http.StatusBadRequest)
		return
	}
	id := chi.URLParam(r, "id")
	name := r.FormValue("name")
	totalStr := r.FormValue("total")
	accountID := r.FormValue("account")
	if name == "" || totalStr == "" || accountID == "" {
		http.Error(w, "missing required fields", http.StatusBadRequest)
		return
	}
	total, err := strconv.ParseFloat(totalStr, 64)
	if err != nil {
		http.Error(w, "invalid total", http.StatusBadRequest)
		return
	}
	req := &domain.PayDayReq{Name: name, Total: total, AccountID: accountID}
	if _, err := s.repo.Update(r.Context(), req, id); err != nil {
		log.Printf("pay day update error: %v", err)
		http.Error(w, "failed to update pay day", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/pay-days/%s", id), http.StatusSeeOther)
}
