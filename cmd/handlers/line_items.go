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
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/db"
)

// LineItemRoutes returns a router for line item related endpoints.
func LineItemRoutes(t *template.Template, repo *db.LineItemRepository) chi.Router {
    r := chi.NewRouter()
    r.Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
        showLineItem(w, r, t, repo)
    })
    return r
}

func showLineItem(w http.ResponseWriter, r *http.Request, tmpl *template.Template, repo *db.LineItemRepository) {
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
    transactions, _ := repo.GetTransactions(ctx, id, page)
    deps, _ := repo.GetPayDayDeposits(ctx, id)
    nextURL := fmt.Sprintf("/line-items/%s?page=%d", id, page+1)

    // Prepare body data for template.
    bodyData := struct {
        LineItem    domain.LineItem
        Deps        []domain.PayDayDeposit
        Transactions []domain.Transaction
        NextURL     string
    }{
        LineItem:    lineItem,
        Deps:        deps,
        Transactions: transactions,
        NextURL:     nextURL,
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
