package handlers

import (
	"bytes"
	"context"
	"log"
	"net/http"
	"strconv"
	"html/template"

	"github.com/go-chi/chi/v5"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/db"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type PayDayRepo interface {
	Index(ctx context.Context) ([]domain.PayDay, error)
	Show(ctx context.Context, id string) (domain.PayDay, error)
	GetDeposits(ctx context.Context, payDayID string) ([]struct {
		domain.PayDayDeposit
		LineItemName string
	}, error)
	Insert(ctx context.Context, req *domain.PayDayReq) (*domain.PayDay, error)
	Update(ctx context.Context, req *domain.PayDayReq, id string) (*domain.PayDay, error)
}

type payDayService struct {
	repo        PayDayRepo
	accountRepo *db.AccountRepository
	tmpl        *template.Template
}

func PayDayRoutes(t *template.Template, pdRepo PayDayRepo, acctRepo *db.AccountRepository) chi.Router {
	s := &payDayService{repo: pdRepo, accountRepo: acctRepo, tmpl: t}
	r := chi.NewRouter()
	r.Get("/", s.index)
	r.Get("/new", s.new)
	r.Post("/", s.create)
	r.Get("/{id}", s.show)
	r.Get("/{id}/edit", s.edit)
	r.Post("/{id}/edit", s.update)
	r.Get("/{id}/deactivate", s.deactivate)
	r.Get("/{id}/reactivate", s.reactivate)
	r.Get("/{id}/get-paid", s.getPaid)
	return r
}

func (s *payDayService) index(w http.ResponseWriter, r *http.Request) {
	// Simple stub: render empty list.
	data := struct {
		Title   string
		PayDays []domain.PayDay
	}{Title: "Pay Days", PayDays: []domain.PayDay{}}
	s.renderPage(w, "pay_days_index.tmpl", data)
}

func (s *payDayService) show(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	pd, err := s.repo.Show(r.Context(), id)
	if err != nil {
		http.Error(w, "pay day not found", http.StatusNotFound)
		return
	}
	deposits, _ := s.repo.GetDeposits(r.Context(), id)
	data := struct {
		Title    string
		PayDay   domain.PayDay
		Deposits []struct {
			domain.PayDayDeposit
			LineItemName string
		}
	}{Title: pd.Name, PayDay: pd, Deposits: deposits}
	s.renderPage(w, "pay_days_show.tmpl", data)
}

func (s *payDayService) new(w http.ResponseWriter, r *http.Request) {
	accounts, err := s.accountRepo.Index(r.Context())
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	data := struct {
		Title    string
		Action   string
		Method   string
		Accounts []domain.Account
	}{Title: "New Pay Day", Action: "/pay-days", Method: "post", Accounts: accounts}
	s.renderPage(w, "pay_days_form.tmpl", data)
}

func (s *payDayService) create(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	req := &domain.PayDayReq{
		Name:      r.FormValue("name"),
		Total:     parseFloat(r.FormValue("total")),
		AccountID: r.FormValue("accountId"),
	}
	_, err := s.repo.Insert(r.Context(), req)
	if err != nil {
		http.Error(w, "failed to create", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/pay-days", http.StatusSeeOther)
}

func (s *payDayService) edit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	pd, err := s.repo.Show(r.Context(), id)
	if err != nil {
		http.Error(w, "pay day not found", http.StatusNotFound)
		return
	}
	accounts, err := s.accountRepo.Index(r.Context())
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	data := struct {
		Title    string
		Action   string
		Method   string
		PayDay   domain.PayDay
		Accounts []domain.Account
	}{Title: "Edit Pay Day", Action: "/pay-days/" + id + "/edit", Method: "post", PayDay: pd, Accounts: accounts}
	s.renderPage(w, "pay_days_form.tmpl", data)
}

func (s *payDayService) update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	req := &domain.PayDayReq{
		Name:      r.FormValue("name"),
		Total:     parseFloat(r.FormValue("total")),
		AccountID: r.FormValue("accountId"),
	}
	_, err := s.repo.Update(r.Context(), req, id)
	if err != nil {
		http.Error(w, "failed to update", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/pay-days/"+id, http.StatusSeeOther)
}

func (s *payDayService) deactivate(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) }
func (s *payDayService) reactivate(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) }
func (s *payDayService) getPaid(w http.ResponseWriter, r *http.Request)    { http.NotFound(w, r) }

func (s *payDayService) renderPage(w http.ResponseWriter, tmplName string, data interface{}) {
	var body bytes.Buffer
	if err := s.tmpl.ExecuteTemplate(&body, tmplName, data); err != nil {
		log.Printf("template error %s: %v", tmplName, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	page := struct {
		Title string
		Body  template.HTML
	}{Title: "Pay Day", Body: template.HTML(body.String())}
	if err := s.tmpl.ExecuteTemplate(w, "application.tmpl", page); err != nil {
		log.Printf("layout error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func parseFloat(v string) float64 {
	f, _ := strconv.ParseFloat(v, 64)
	return f
}
