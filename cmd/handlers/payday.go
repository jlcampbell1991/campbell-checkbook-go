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
}

// PayDayRoutes registers routes for pay day related pages.
func PayDayRoutes(t *template.Template, repo PayDayRepo) chi.Router {
    r := chi.NewRouter()
    r.Get("/", func(w http.ResponseWriter, r *http.Request) {
        payDays, err := repo.Index(r.Context())
        if err != nil {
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
    return r
}
