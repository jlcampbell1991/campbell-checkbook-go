package handlers

import (
	"bytes"
	"context"
	"html/template"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type PayDayRepo interface {
	Index(ctx context.Context) ([]domain.PayDay, error)
	Show(ctx context.Context, id string) (domain.PayDay, error)
	GetDeposits(ctx context.Context, payDayID string) ([]struct {
		domain.PayDayDeposit
		LineItemName string
	}, error)
}

// PayDayRoutes registers routes for pay day related pages.
func PayDayRoutes(t *template.Template, repo PayDayRepo) chi.Router {
	r := chi.NewRouter()
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		payDays, err := repo.Index(r.Context())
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
	// Show a specific Pay Day
	r.Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		payDay, err := repo.Show(r.Context(), id)
		if err != nil {
			http.Error(w, "pay day not found", http.StatusNotFound)
			return
		}
		deposits, err := repo.GetDeposits(r.Context(), id)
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
	return r
}
