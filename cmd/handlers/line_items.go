package handlers

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

// LineItemRoutes returns a router for line item related endpoints.
type LineItemRepo interface {
	Insert(ctx context.Context, li domain.LineItem) (string, error)
	Show(ctx context.Context, id string) (domain.LineItem, error)
	GetTransactions(ctx context.Context, lineItemID string, page int) ([]domain.Transaction, error)
	GetPayDayDeposits(ctx context.Context, lineItemID string) ([]domain.PayDayDeposit, error)
	DeleteTransaction(ctx context.Context, lineItemID, txID string) error
}

func LineItemRoutes(t *template.Template, repo LineItemRepo) chi.Router {
	r := chi.NewRouter()
	r.Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
		showLineItem(w, r, t, repo)
	})
	r.Get("/{id}/transactions/{txID}/delete", func(w http.ResponseWriter, r *http.Request) {
		deleteTransaction(w, r, repo)
	})
	return r
}

func showLineItem(w http.ResponseWriter, r *http.Request, tmpl *template.Template, repo LineItemRepo) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	page := 0
	if pStr := r.URL.Query().Get("page"); pStr != "" {
		if p, err := strconv.Atoi(pStr); err == nil {
			page = p
		}
	}
	// Retrieve data using repository (stubbed for now).
	lineItem, err := repo.Show(ctx, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	transactions, err := repo.GetTransactions(ctx, id, page)
	if err != nil {
		log.Printf("failed to load transactions for line item %s: %v", id, err)
		http.Error(w, "Unable to load transactions", http.StatusInternalServerError)
		return
	}
	deps, depErr := repo.GetPayDayDeposits(ctx, id)
	if depErr != nil {
		log.Printf("failed to load pay day deposits for line item %s: %v", id, depErr)
	}
	nextURL := fmt.Sprintf("/line-items/%s?page=%d", id, page+1)

	// Prepare body data for template.
	bodyData := struct {
		LineItem     domain.LineItem
		Deps         []domain.PayDayDeposit
		Transactions []domain.Transaction
		NextURL      string
	}{
		LineItem:     lineItem,
		Deps:         deps,
		Transactions: transactions,
		NextURL:      nextURL,
	}

	// Render body into buffer.
	var bodyBuf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&bodyBuf, "line_items_show", bodyData); err != nil {
		log.Printf("line item body template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// Wrap with application layout.
	pageData := struct {
		Title string
		Body  template.HTML
	}{
		Title: fmt.Sprintf("Line Item %s", lineItem.Name),
		Body:  template.HTML(bodyBuf.String()),
	}
	if err := tmpl.ExecuteTemplate(w, "application.tmpl", pageData); err != nil {
		log.Printf("application template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// deleteTransaction handles deletion of a transaction belonging to a line item.
func deleteTransaction(w http.ResponseWriter, r *http.Request, repo LineItemRepo) {
	ctx := r.Context()
	lineItemID := chi.URLParam(r, "id")
	txID := chi.URLParam(r, "txID")
	if lineItemID == "" || txID == "" {
		http.Error(w, "missing identifiers", http.StatusBadRequest)
		return
	}
	if err := repo.DeleteTransaction(ctx, lineItemID, txID); err != nil {
		log.Printf("failed to delete transaction %s for line item %s: %v", txID, lineItemID, err)
		http.Error(w, "failed to delete transaction", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/line-items/%s", lineItemID), http.StatusSeeOther)
}
