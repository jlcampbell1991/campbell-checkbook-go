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

type AccountRepository interface {
	Index(ctx context.Context) ([]domain.Account, error)
	Show(ctx context.Context, id string) (domain.Account, error)
	Destroy(ctx context.Context, id string) error
	GetTransactions(ctx context.Context, id string, page int) ([]domain.Transaction, error)
	GetDislocated(ctx context.Context, id string) ([]domain.Transaction, error)
	Insert(ctx context.Context, name string) (string, error)
}

type AccountsHandler struct {
	repo AccountRepository
	tmpl *template.Template
}

// NewAccountsHandler creates a new handler with the given repository and parsed templates.
func NewAccountsHandler(repo AccountRepository, tmpl *template.Template) *AccountsHandler {
	return &AccountsHandler{repo: repo, tmpl: tmpl}
}

// Router returns a chi router with the accounts routes.
func (h *AccountsHandler) Router() http.Handler {
	r := chi.NewRouter()
	r.Get("/", h.index)
	r.Get("/accounts/new", h.new)
	r.Post("/accounts", h.create)
	r.Get("/accounts/{id}", h.show)
	r.Get("/accounts/{id}/delete", h.delete)
	return r
}

// index handles GET "/" and renders the accounts index page.
func (h *AccountsHandler) index(w http.ResponseWriter, r *http.Request) {
	accounts, err := h.repo.Index(r.Context())
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	data := struct {
		Title    string
		Accounts []domain.Account
		Body     template.HTML
	}{
		Title:    "Home",
		Accounts: accounts,
	}
	var bodyBuf bytes.Buffer
	if err := h.tmpl.ExecuteTemplate(&bodyBuf, "body", data); err != nil {
		log.Printf("body template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data.Body = template.HTML(bodyBuf.String())
	if err := h.tmpl.ExecuteTemplate(w, "application.tmpl", data); err != nil {
		log.Printf("template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// show handles GET "/accounts/{id}" and renders the account detail page.
func (h *AccountsHandler) show(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	page := 0
	if pStr := r.URL.Query().Get("page"); pStr != "" {
		if p, err := strconv.Atoi(pStr); err == nil {
			page = p
		}
	}
	// Load account
	acct, err := h.repo.Show(ctx, id)
	if err != nil {
		http.Error(w, "account not found", http.StatusNotFound)
		return
	}
	// Load transactions and dislocated
	transactions, err := h.repo.GetTransactions(ctx, id, page)
	if err != nil {
		log.Printf("failed to load transactions for account %s: %v", id, err)
		http.Error(w, "Unable to load transactions", http.StatusInternalServerError)
		return
	}
	dislocated, err := h.repo.GetDislocated(ctx, id)
	if err != nil {
		log.Printf("failed to load dislocated transactions for account %s: %v", id, err)
		dislocated = nil
	}
	// Compute dlTotal
	var dlTotal float64
	for _, dl := range dislocated {
		if dl.Category == "withdrawal" {
			dlTotal -= dl.Amount
		} else {
			dlTotal += dl.Amount
		}
	}
	nextURL := fmt.Sprintf("/accounts/%s?page=%d", id, page+1)
	// Prepare data for template
	data := struct {
		Account      domain.Account
		Transactions []domain.Transaction
		Dislocated   []domain.Transaction
		DlTotal      float64
		NextURL      string
	}{
		Account:      acct,
		Transactions: transactions,
		Dislocated:   dislocated,
		DlTotal:      dlTotal,
		NextURL:      nextURL,
	}
	var bodyBuf bytes.Buffer
	if err := h.tmpl.ExecuteTemplate(&bodyBuf, "accounts_show", data); err != nil {
		log.Printf("accounts show template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	pageData := struct {
		Title string
		Body  template.HTML
	}{
		Title: fmt.Sprintf("Account %s", acct.Name),
		Body:  template.HTML(bodyBuf.String()),
	}
	if err := h.tmpl.ExecuteTemplate(w, "application.tmpl", pageData); err != nil {
		log.Printf("layout template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// delete handles GET "/accounts/{id}/delete" to remove the account.
func (h *AccountsHandler) delete(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    id := chi.URLParam(r, "id")
    if err := h.repo.Destroy(ctx, id); err != nil {
        log.Printf("failed to delete account %s: %v", id, err)
        http.Error(w, "failed to delete account", http.StatusInternalServerError)
        return
    }
    http.Redirect(w, r, "/", http.StatusSeeOther)
}

// new renders a form to create a new account.
func (h *AccountsHandler) new(w http.ResponseWriter, r *http.Request) {
    data := struct {
        Title string
    }{Title: "New Account"}
    h.renderPage(w, "accounts_form.tmpl", data)
}

// create processes the new account form submission.
func (h *AccountsHandler) create(w http.ResponseWriter, r *http.Request) {
    if err := r.ParseForm(); err != nil {
        http.Error(w, "bad request", http.StatusBadRequest)
        return
    }
    name := r.FormValue("name")
    if name == "" {
        http.Error(w, "name required", http.StatusBadRequest)
        return
    }
    if _, err := h.repo.Insert(r.Context(), name); err != nil {
        log.Printf("account insert error: %v", err)
        http.Error(w, "failed to create account", http.StatusInternalServerError)
        return
    }
    http.Redirect(w, r, "/", http.StatusSeeOther)
}

// renderPage is a helper used by other handlers.
func (h *AccountsHandler) renderPage(w http.ResponseWriter, tmplName string, data interface{}) {
    var body bytes.Buffer
    if err := h.tmpl.ExecuteTemplate(&body, tmplName, data); err != nil {
        log.Printf("template error %s: %v", tmplName, err)
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    page := struct {
        Title string
        Body  template.HTML
    }{Title: data.(struct{Title string}).Title, Body: template.HTML(body.String())}
    if err := h.tmpl.ExecuteTemplate(w, "application.tmpl", page); err != nil {
        log.Printf("layout error: %v", err)
        http.Error(w, err.Error(), http.StatusInternalServerError)
    }
}
