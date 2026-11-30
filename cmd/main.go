package main

import (
	"fmt"
	"strconv"

	"database/sql"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"context"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jlcampbell1991/campbell-checkbook-go/cmd/handlers"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/config"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/db"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

func main() {
	// Load DB configuration from environment (and .env file if present)
	cfg := db.Load()
	dsn := db.BuildPostgresURL(cfg)

	// Test DB connection
	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("failed to open DB connection:", err)
	}
	defer conn.Close()
	if err = conn.Ping(); err != nil {
		log.Fatal("failed to ping DB:", err)
	}
	log.Println("DB connection successful")
	// Initialize pgx pool for repository usage
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatal("failed to create pgx pool:", err)
	}
	defer pool.Close()

	// Run migrations (no-op if none present)
	db.RunMigrations(dsn)

	// Parse all layout templates
	tmpl, err := template.New("").Funcs(template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "Lower": domain.Lower}).ParseGlob("views/**/*.tmpl")
	if err != nil {
		log.Fatalf("failed to parse templates: %v", err)
	}
	// Initialize transaction handler with its repository and templates
	// Initialize transaction service routes
	handlers.TransactionRoutes(tmpl, db.NewTransactionRepository(pool)) // ensure stub repo used

	// Initialize line item repository
	lineItemRepo := db.NewLineItemRepository(pool)

	config.Load()
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Serve static assets (CSS and JS)
	// Stylesheets are served from static/stylesheets
	stylesDir := http.Dir(filepath.Join("static", "stylesheets"))
	r.Handle("/stylesheets/*", http.StripPrefix("/stylesheets/", http.FileServer(stylesDir)))
	// JavaScripts are served from static/javascripts
	jsDir := http.Dir(filepath.Join("static", "javascripts"))
	r.Handle("/javascripts/*", http.StripPrefix("/javascripts/", http.FileServer(jsDir)))

	// Initialize line item repository
	lineItemRepo := db.NewLineItemRepository(pool)

	// GET – render the new line‑item form
	r.Get("/accounts/{account_id}/line-items/new", func(w http.ResponseWriter, r *http.Request) {
		accountID := chi.URLParam(r, "account_id")
		data := struct {
			Title     string
			Action    string
			Method    string
			AccountID string
		}{
			Title:     "New Line Item",
			Action:    fmt.Sprintf("/accounts/%s/line-items", accountID),
			Method:    "post",
			AccountID: accountID,
		}
	// Render the form directly
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "line_items_form.tmpl", data); err != nil {
		log.Printf("line‑item form template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	})

	// POST – create the line‑item and redirect
	r.Post("/accounts/{account_id}/line-items", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form data", http.StatusBadRequest)
			return
		}
		name := r.FormValue("name")
		balStr := r.FormValue("balance")
		acct := chi.URLParam(r, "account_id")
		if name == "" || balStr == "" {
			http.Error(w, "missing required fields", http.StatusBadRequest)
			return
		}
		bal, err := strconv.ParseFloat(balStr, 64)
		if err != nil {
			http.Error(w, "invalid balance", http.StatusBadRequest)
			return
		}
		li := domain.LineItem{Name: name, Balance: &bal, AccountID: acct}
		if _, err := lineItemRepo.Insert(r.Context(), li); err != nil {
			log.Printf("line‑item insert error: %v", err)
			http.Error(w, "failed to create line item", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/accounts/%s", acct), http.StatusSeeOther)
	})

	// Mount accounts routes (including home page)
	r.Mount("/", handlers.NewAccountsHandler(db.NewAccountRepository(pool), tmpl).Router())
	// Register transactions index route
	r.Mount("/transactions", handlers.TransactionRoutes(tmpl, db.NewTransactionRepository(pool)))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	log.Printf("Server listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
