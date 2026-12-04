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

type BudgetRepo interface {
	ListActiveWithBudget(context.Context) ([]domain.LineItem, error)
}

type budgetService struct {
	repo BudgetRepo
	tmpl *template.Template
}

func BudgetRoutes(t *template.Template, repo BudgetRepo) chi.Router {
	s := &budgetService{repo: repo, tmpl: t}
	r := chi.NewRouter()
	r.Get("/", s.index)
	return r
}

func (s *budgetService) index(w http.ResponseWriter, r *http.Request) {
	items, err := s.repo.ListActiveWithBudget(r.Context())
	if err != nil {
		log.Printf("budget list error: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	type viewItem struct {
		ID     string
		Name   string
		Budget float64 // doubled value
	}
	var view []viewItem
	var total float64
	for _, li := range items {
		if li.Budget != nil && *li.Budget > 0 {
			doubled := *li.Budget * 2
			view = append(view, viewItem{ID: li.ID, Name: li.Name, Budget: doubled})
			total += doubled
		}
	}
	// Render body content first
	bodyData := struct {
		Title string
		Items []viewItem
		Total float64
	}{Title: "Monthly Budget", Items: view, Total: total}
	var bodyBuf bytes.Buffer
	if err := s.tmpl.ExecuteTemplate(&bodyBuf, "budget_body", bodyData); err != nil {
		log.Printf("budget body template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// Wrap with application layout
	pageData := struct {
		Title string
		Body  template.HTML
	}{Title: "Monthly Budget", Body: template.HTML(bodyBuf.String())}
	if err := s.tmpl.ExecuteTemplate(w, "application.tmpl", pageData); err != nil {
		log.Printf("budget template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
