package handlers

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

// edit renders the edit form for a transaction.
func (s *transactionService) edit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	tx, err := s.repo.Show(r.Context(), id)
	if err != nil {
		log.Printf("show transaction error: %v", err)
		http.Error(w, "transaction not found", http.StatusNotFound)
		return
	}
	// Prepare data for template.
	data := struct {
		ID         string
		Date       time.Time
		Memo       string
		Amount     float64
		Category   string
		AccountID  string
		LineItemID string
		PrevURL    string
	}{
		ID:         tx.ID,
		Date:       tx.Date,
		Memo:       tx.Memo,
		Amount:     tx.Amount,
		Category:   tx.Category,
		AccountID:  tx.AccountID,
		LineItemID: tx.LineItemID,
		PrevURL:    r.Referer(),
	}
	var body bytes.Buffer
	if err := s.tmpl.ExecuteTemplate(&body, "transactions_edit.tmpl", data); err != nil {
		log.Printf("edit template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	page := struct {
		Title string
		Body  template.HTML
	}{
		Title: "Edit Transaction",
		Body:  template.HTML(body.String()),
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, "application.tmpl", page); err != nil {
		log.Printf("layout template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// update processes the edit form submission.
func (s *transactionService) update(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	id := chi.URLParam(r, "id")
	// Load existing transaction.
	tx, err := s.repo.Show(r.Context(), id)
	if err != nil {
		log.Printf("show transaction error: %v", err)
		http.Error(w, "transaction not found", http.StatusNotFound)
		return
	}
	// Extract form values.
	dateStr := r.FormValue("date")
	memo := r.FormValue("memo")
	amtStr := r.FormValue("amount")
	category := r.FormValue("category")
	accountID := r.FormValue("account_id")
	if accountID == "" {
		accountID = tx.AccountID
	}
	lineItemID := r.FormValue("line_item_id")
	if lineItemID == "" {
		lineItemID = tx.LineItemID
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
	// Capture original amount before overwriting.
	originalAmt := tx.Amount
	// Update transaction fields.
	tx.Date = d
	tx.Memo = memo
	tx.Amount = amt
	tx.Category = category
	tx.AccountID = accountID
	tx.LineItemID = lineItemID
	tx.Reconciled = reconciled
	// Compute difference.
	diff := amt - originalAmt
	// Recalculate line item balance using difference.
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
		newBal = current + diff
	} else {
		newBal = current - diff
	}
	tx.LineItem = li.Name
	tx.LineItemBalance = newBal
	// Persist changes.
	if err := s.repo.Update(r.Context(), tx); err != nil {
		log.Printf("update transaction error: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if err := s.repo.UpdateLineItemBalance(r.Context(), lineItemID, newBal); err != nil {
		log.Printf("update line item balance error: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	// Redirect back.
	redirect := r.FormValue("prev_url")
	if redirect == "" {
		redirect = r.Referer()
	}
	if redirect == "" {
		redirect = "/"
	}
	http.Redirect(w, r, redirect, http.StatusSeeOther)
}
