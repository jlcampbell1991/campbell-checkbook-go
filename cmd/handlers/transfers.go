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

// TransferRepo defines the repository methods needed by the handlers.
type TransferRepo interface {
	Insert(ctx context.Context, t domain.Transfer) (string, error)
	Show(ctx context.Context, id string) (domain.Transfer, error)
}

type LineItemLister interface {
	ListActive(ctx context.Context) ([]domain.LineItem, error)
}

// TransferRoutes registers routes for creating transfers.
func TransferRoutes(t *template.Template, repo TransferRepo, liRepo LineItemLister) chi.Router {
	r := chi.NewRouter()
	r.Get("/new", func(w http.ResponseWriter, r *http.Request) { newTransferForm(w, r, t, liRepo) })
	r.Post("/", func(w http.ResponseWriter, r *http.Request) { createTransfer(w, r, t, repo) })
	return r
}

// newTransferForm renders the HTML form for a new transfer.
func newTransferForm(w http.ResponseWriter, r *http.Request, tmpl *template.Template, liRepo LineItemLister) {
	srcID := r.URL.Query().Get("line-item-id")
	lineItems, err := liRepo.ListActive(r.Context())
	if err != nil {
		log.Printf("list active line items error: %v", err)
		http.Error(w, "failed to load line items", http.StatusInternalServerError)
		return
	}
	data := struct {
		SourceLineItemID string
		Today            string
		LineItems        []domain.LineItem
	}{
		SourceLineItemID: srcID,
		Today:            time.Now().Format("2006-01-02"),
		LineItems:        lineItems,
	}
	var body bytes.Buffer
	if err := tmpl.ExecuteTemplate(&body, "transfers_add.tmpl", data); err != nil {
		log.Printf("transfer form template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	page := struct {
		Title string
		Body  template.HTML
	}{Title: "New Transfer", Body: template.HTML(body.String())}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "application.tmpl", page); err != nil {
		log.Printf("layout template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// createTransfer parses form values, validates them, and inserts a new transfer.
func createTransfer(w http.ResponseWriter, r *http.Request, tmpl *template.Template, repo TransferRepo) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form data", http.StatusBadRequest)
		return
	}
	src := r.FormValue("source_line_item_id")
	dst := r.FormValue("dest_line_item_id")
	amtStr := r.FormValue("amount")
	memo := r.FormValue("memo")
	dateStr := r.FormValue("date")
	if src == "" || dst == "" || amtStr == "" || dateStr == "" {
		http.Error(w, "missing required fields", http.StatusBadRequest)
		return
	}
	if src == dst {
		http.Error(w, "source and destination cannot be the same", http.StatusBadRequest)
		return
	}
	amt, err := strconv.ParseFloat(amtStr, 64)
	if err != nil || amt <= 0 {
		http.Error(w, "invalid amount", http.StatusBadRequest)
		return
	}
	dt, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		http.Error(w, "invalid date", http.StatusBadRequest)
		return
	}
	tr := domain.Transfer{Date: dt, Memo: memo, Amount: amt, SourceLineItemID: src, DestLineItemID: dst}
	if _, err := repo.Insert(r.Context(), tr); err != nil {
		log.Printf("transfer insert error: %v", err)
		http.Error(w, "failed to create transfer", http.StatusInternalServerError)
		return
	}
	// Redirect back to the source line‑item view.
	redirect := fmt.Sprintf("/line-items/%s", src)
	http.Redirect(w, r, redirect, http.StatusSeeOther)
}
