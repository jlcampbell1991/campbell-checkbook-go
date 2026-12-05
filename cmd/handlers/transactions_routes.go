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
	"strings"
)

// transactionService holds dependencies for transaction handlers.
type transactionService struct {
	repo TransactionRepo
	tmpl *template.Template
}

// TransactionRoutes returns a chi.Router with CRUD routes for transactions.
type TransactionRepo interface {
	Index(page int) ([]domain.Transaction, error)
	Create(context.Context, domain.Transaction) (string, error)
	GetLineItem(context.Context, string) (domain.LineItem, error)
	Show(context.Context, string) (domain.Transaction, error)
	Update(context.Context, domain.Transaction) error
	UpdateLineItemBalance(context.Context, string, float64) error
	// NEW: delete a transaction by ID
	FindByTransferID(context.Context, string) ([]domain.Transaction, error)
	DeleteByID(context.Context, string) error
}

func TransactionRoutes(t *template.Template, repo TransactionRepo) chi.Router {
	s := &transactionService{repo: repo, tmpl: t}
	r := chi.NewRouter()
	r.Get("/", s.index)                                  // list transactions (reuse existing logic)
	r.Get("/new", s.new)                                 // render form to create a transaction
	r.Post("/", s.create)                                // handle form submission
	r.Get("/{id}/toggle-reconciled", s.toggleReconciled) // toggle reconciled status (now GET)
	r.Get("/{id}/edit", s.edit)                          // render edit form
	r.Get("/{id}/delete", s.delete)                      // delete transaction
	r.Post("/{id}/edit", s.update)                       // handle edit submission
	return r
}

// index is similar to the original TransactionsIndex but uses the service.
func (s *transactionService) index(w http.ResponseWriter, r *http.Request) {
	// Reuse the existing logic from TransactionsIndex.
	// Parse page query param.
	page := 0
	if pStr := r.URL.Query().Get("page"); pStr != "" {
		if p, err := strconv.Atoi(pStr); err == nil {
			page = p
		}
	}
	log.Printf("Transactions index called: method=%s url=%s page=%d", r.Method, r.URL.Path, page)
	transactions, err := s.repo.Index(page)
	if err != nil {
		log.Printf("Transactions index: failed to fetch page %d: %v", page, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	nextURL := fmt.Sprintf("/transactions?page=%d", page+1)
	bodyData := struct {
		Transactions []domain.Transaction
		NextURL      string
	}{
		Transactions: transactions,
		NextURL:      nextURL,
	}
	var bodyBuf bytes.Buffer
	if err := s.tmpl.ExecuteTemplate(&bodyBuf, "content", bodyData); err != nil {
		log.Printf("body template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	pageData := struct {
		Title string
		Body  template.HTML
	}{
		Title: "Transactions",
		Body:  template.HTML(bodyBuf.String()),
	}
	if err := s.tmpl.ExecuteTemplate(w, "application.tmpl", pageData); err != nil {
		log.Printf("template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// new renders the add‑transaction form.
func (s *transactionService) new(w http.ResponseWriter, r *http.Request) {
	// Prefer query parameters but fallback to URL params for nested routes.
	accountID := r.URL.Query().Get("account_id")
	lineItemID := r.URL.Query().Get("line_item_id")
	if accountID == "" {
		accountID = chi.URLParam(r, "account_id")
	}
	if lineItemID == "" {
		lineItemID = chi.URLParam(r, "line_item_id")
	}
	data := struct {
		AccountID  string
		LineItemID string
		Today      string
	}{
		AccountID:  accountID,
		LineItemID: lineItemID,
		Today:      time.Now().Format("2006-01-02"),
	}

	// Render the form into a buffer first.
	var body bytes.Buffer
	if err := s.tmpl.ExecuteTemplate(&body, "transactions_add.tmpl", data); err != nil {
		log.Printf("add template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	pageData := struct {
		Title string
		Body  template.HTML
	}{
		Title: "New Transaction",
		Body:  template.HTML(body.String()),
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, "application.tmpl", pageData); err != nil {
		log.Printf("layout template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// create parses the submitted form and creates a new transaction.
func (s *transactionService) create(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// Extract and validate fields.
	dateStr := r.FormValue("date")
	memo := r.FormValue("memo")
	amtStr := r.FormValue("amount")
	category := r.FormValue("category")
	accountID := r.FormValue("account_id")
	if accountID == "" {
		accountID = chi.URLParam(r, "account_id")
	}
	lineItemID := r.FormValue("line_item_id")
	if lineItemID == "" {
		lineItemID = chi.URLParam(r, "line_item_id")
	}
	reconciled := r.FormValue("reconciled") != ""
	if dateStr == "" || memo == "" || amtStr == "" {
		http.Error(w, "missing required fields", http.StatusBadRequest)
		return
	}
	d, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		http.Error(w, "invalid date", http.StatusBadRequest)
		return
	}
	amt, err := strconv.ParseFloat(amtStr, 64)
	if err != nil {
		http.Error(w, "invalid amount", http.StatusBadRequest)
		return
	}
	tx := domain.Transaction{Date: d, Memo: memo, Amount: amt, Category: category, AccountID: accountID, LineItemID: lineItemID, Reconciled: reconciled}
	li, err := s.repo.GetLineItem(r.Context(), lineItemID)
	if err != nil {
		log.Printf("line item lookup error: %v", err)
		http.Error(w, "invalid line item", http.StatusBadRequest)
		return
	}
	var current float64
	if li.Balance != nil {
		current = *li.Balance
	}
	var newBal float64
	if strings.EqualFold(tx.Category, "deposit") {
		newBal = current + tx.Amount
	} else {
		newBal = current - tx.Amount
	}
	tx.LineItem = li.Name
	tx.LineItemBalance = newBal
	if err := s.repo.UpdateLineItemBalance(r.Context(), lineItemID, newBal); err != nil {
		log.Printf("update line item balance error: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if _, err := s.repo.Create(r.Context(), tx); err != nil {
		log.Printf("create transaction error: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	// Redirect to line item page if provided, otherwise home.
	redirect := "/"
	if lineItemID != "" {
		redirect = fmt.Sprintf("/line-items/%s", lineItemID)
	}
	http.Redirect(w, r, redirect, http.StatusSeeOther)
}

// toggleReconciled updates the reconciled flag for a transaction and redirects back.
func (s *transactionService) toggleReconciled(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	reconStr := r.URL.Query().Get("reconciled")
	if reconStr == "" {
		http.Error(w, "missing reconciled query param", http.StatusBadRequest)
		return
	}
	reconciled, err := strconv.ParseBool(reconStr)
	if err != nil {
		http.Error(w, "invalid reconciled value", http.StatusBadRequest)
		return
	}
	// Retrieve existing transaction.
	tx, err := s.repo.Show(r.Context(), id)
	if err != nil {
		log.Printf("show transaction error: %v", err)
		http.Error(w, "transaction not found", http.StatusNotFound)
		return
	}
	tx.Reconciled = reconciled
	if err := s.repo.Update(r.Context(), tx); err != nil {
		log.Printf("update transaction error: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	// Redirect back to referer or home.
	redirect := r.Referer()
	if redirect == "" {
		redirect = "/"
	}
	http.Redirect(w, r, redirect, http.StatusSeeOther)
}

// delete removes a transaction and updates the associated line‑item balance.
func (s *transactionService) delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	// Load the transaction to be deleted.
	tx, err := s.repo.Show(r.Context(), id)
	if err != nil {
		log.Printf("show transaction error (delete): %v", err)
		http.Error(w, "transaction not found", http.StatusNotFound)
		return
	}

	// If transaction is part of a transfer, delete all sibling transactions.
	if tx.TransferID != "" {
		siblings, err := s.repo.FindByTransferID(r.Context(), tx.TransferID)
		if err != nil {
			log.Printf("find transactions by transfer ID error: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		for _, t := range siblings {
			li, err := s.repo.GetLineItem(r.Context(), t.LineItemID)
			if err != nil {
				log.Printf("line item lookup error (delete transfer): %v", err)
				http.Error(w, "invalid line item", http.StatusBadRequest)
				return
			}
			var current float64
			if li.Balance != nil {
				current = *li.Balance
			}
			var newBal float64
			if strings.EqualFold(t.Category, "deposit") {
				newBal = current - t.Amount
			} else {
				newBal = current + t.Amount
			}
			if err := s.repo.UpdateLineItemBalance(r.Context(), t.LineItemID, newBal); err != nil {
				log.Printf("update line item balance error (delete transfer): %v", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
			if err := s.repo.DeleteByID(r.Context(), t.ID); err != nil {
				log.Printf("delete transaction error (transfer): %v", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
		}
		// Redirect to the original transaction's line item page.
		redirect := "/"
		if tx.LineItemID != "" {
			redirect = fmt.Sprintf("/line-items/%s", tx.LineItemID)
		}
		http.Redirect(w, r, redirect, http.StatusSeeOther)
		return
	}

	// Single transaction delete flow.
	li, err := s.repo.GetLineItem(r.Context(), tx.LineItemID)
	if err != nil {
		log.Printf("line item lookup error (delete): %v", err)
		http.Error(w, "invalid line item", http.StatusBadRequest)
		return
	}
	var current float64
	if li.Balance != nil {
		current = *li.Balance
	}

	var newBal float64
	if strings.EqualFold(tx.Category, "deposit") {
		newBal = current - tx.Amount
	} else {
		newBal = current + tx.Amount
	}

	if err := s.repo.UpdateLineItemBalance(r.Context(), tx.LineItemID, newBal); err != nil {
		log.Printf("update line item balance error (delete): %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if err := s.repo.DeleteByID(r.Context(), id); err != nil {
		log.Printf("delete transaction error: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	redirect := "/"
	if tx.LineItemID != "" {
		redirect = fmt.Sprintf("/line-items/%s", tx.LineItemID)
	}
	http.Redirect(w, r, redirect, http.StatusSeeOther)
}
