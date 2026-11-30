package handlers

import (
	"bytes"
	"fmt"
	"github.com/go-chi/chi/v5"
	"html/template"
	"log"
	"net/http"
	"strconv"

	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

var (
	transactionRepo interface {
		Index(page int) ([]domain.Transaction, error)
		ToggleReconciled(id string, reconciled bool) error
	}
	tmpl *template.Template
)

// InitTransactions initializes the transaction handler with its dependencies.
func InitTransactions(repo interface {
	Index(page int) ([]domain.Transaction, error)
	ToggleReconciled(id string, reconciled bool) error
}, t *template.Template) {
	transactionRepo = repo
	tmpl = t
}

// TransactionsIndex handles GET "/transactions" and renders the transactions list.
func TransactionsIndex(w http.ResponseWriter, r *http.Request) {
	// Parse page query param.
	page := 0
	if pStr := r.URL.Query().Get("page"); pStr != "" {
		if p, err := strconv.Atoi(pStr); err == nil {
			page = p
		}
	}
	// Log entry for request tracing.
	log.Printf("TransactionsIndex called: method=%s url=%s page=%d", r.Method, r.URL.Path, page)

	// Retrieve transactions.
	transactions, err := transactionRepo.Index(page)
	if err != nil {
		log.Printf("failed to fetch transactions (page %d): %v", page, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	nextURL := fmt.Sprintf("/transactions?page=%d", page+1)
	// Data for the body template.
	bodyData := struct {
		Transactions []domain.Transaction
		NextURL      string
	}{
		Transactions: transactions,
		NextURL:      nextURL,
	}
	// Render body content into a buffer.
	var bodyBuf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&bodyBuf, "content", bodyData); err != nil {
		log.Printf("body template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// Wrap with application layout.
	pageData := struct {
		Title string
		Body  template.HTML
	}{
		Title: "Transactions",
		Body:  template.HTML(bodyBuf.String()),
	}
	if err := tmpl.ExecuteTemplate(w, "application.tmpl", pageData); err != nil {
		log.Printf("template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// TransactionsToggleReconciled handles toggling the reconciled flag of a transaction.
func TransactionsToggleReconciled(w http.ResponseWriter, r *http.Request) {
	// Extract transaction ID from URL path.
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, "missing transaction id", http.StatusBadRequest)
		return
	}
	// Parse reconciled query param (current value).
	reconciledStr := r.URL.Query().Get("reconciled")
	reconciled := false
	if reconciledStr != "" {
		if val, err := strconv.ParseBool(reconciledStr); err == nil {
			reconciled = val
		}
	}
	// Update to opposite value.
	if err := transactionRepo.ToggleReconciled(id, reconciled); err != nil {
		log.Printf("failed to toggle reconciled for %s: %v", id, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	// Redirect back to referer or transactions list.
	ref := r.Referer()
	if ref == "" {
		ref = "/transactions"
	}
	http.Redirect(w, r, ref, http.StatusSeeOther)
}
