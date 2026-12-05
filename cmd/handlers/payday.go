package handlers

import (
    "bytes"
    "context"
    "fmt"
    "html/template"
    "log"
    "net/http"

    "github.com/go-chi/chi/v5"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/db"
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
func PayDayRoutes(t *template.Template, pdRepo PayDayRepo, txRepo *db.TransactionRepository) chi.Router {
    r := chi.NewRouter()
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
    // Show a specific Pay Day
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
    // Get Paid endpoint – creates deposit transactions and redirects home
    r.Get("/{id}/get-paid", func(w http.ResponseWriter, r *http.Request) {
        getPaidHandler(w, r, t, pdRepo, txRepo)
    })
    return r
}

func getPaidHandler(w http.ResponseWriter, r *http.Request, tmpl *template.Template, pdRepo PayDayRepo, txRepo *db.TransactionRepository) {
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
            Date:            d.Date,
            Memo:            fmt.Sprintf("Pay Day %s", payDay.Name),
            Amount:          d.Amount,
            Category:        "deposit",
            LineItemID:      d.LineItemID,
            AccountID:       "",
            Reconciled:      false,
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
    http.Redirect(w, r, "/", http.StatusSeeOther)
}
