package main

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jlcampbell1991/campbell-checkbook-go/cmd/handlers"

	"github.com/jlcampbell1991/campbell-checkbook-go/internal/db"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment file (custom or default) before any other init.
	envPath := ".env"
	if len(os.Args) > 1 {
		envPath = os.Args[1]
	}
	if err := godotenv.Load(envPath); err != nil {
		log.Fatalf("failed to load env file %s: %v", envPath, err)
	}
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
	tmpl, err := template.New("").Funcs(template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "DateFormat": domain.DateFormat, "Number": domain.Number}).ParseGlob("views/**/*.tmpl")
	if err != nil {
		log.Fatalf("failed to parse templates: %v", err)
	}

	// Initialize router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Initialize line items handler and mount routes
	accountRepo := db.NewAccountRepository(pool)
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
		var body bytes.Buffer
		if err := tmpl.ExecuteTemplate(&body, "line_items_form.tmpl", data); err != nil {
			log.Printf("line‑item form template error: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		page := struct {
			Title string
			Body  template.HTML
		}{Title: data.Title, Body: template.HTML(body.String())}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.ExecuteTemplate(w, "application.tmpl", page); err != nil {
			log.Printf("layout template error: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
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

	r.Mount("/line-items", handlers.LineItemRoutes(tmpl, lineItemRepo))
	r.Mount("/budget", handlers.BudgetRoutes(tmpl, lineItemRepo))

	// Transfer routes for creating new transfers between line items.
	r.Mount("/transfers", handlers.TransferRoutes(tmpl, db.NewTransferRepository(pool), lineItemRepo, db.NewTransactionRepository(pool)))

	// config.Load() removed – env loaded earlier

	// Serve static assets (CSS and JS)
	stylesDir := http.Dir(filepath.Join("static", "stylesheets"))
	r.Handle("/stylesheets/*", http.StripPrefix("/stylesheets/", http.FileServer(stylesDir)))
	jsDir := http.Dir(filepath.Join("static", "javascripts"))
	r.Handle("/javascripts/*", http.StripPrefix("/javascripts/", http.FileServer(jsDir)))

	// Mount accounts routes (including home page)
	r.Mount("/", handlers.NewAccountsHandler(accountRepo, tmpl).Router())

	// Mount transactions routes (including nested routes).
	r.Mount("/transactions", handlers.TransactionRoutes(tmpl, db.NewTransactionRepository(pool)))

	// Pay Days routes
	payDayRepo := db.NewPayDayRepository(pool)
	r.Mount("/pay-days", handlers.PayDayRoutes(tmpl, payDayRepo, accountRepo, lineItemRepo, db.NewTransactionRepository(pool)))
	// Pay Day Deposits routes
	r.Mount("/pay-day-deposits", handlers.PayDayDepositRoutes(tmpl, payDayRepo, lineItemRepo))
	// Nested "new transaction" route used by the UI.
	r.Get("/accounts/{account_id}/line-items/{line_item_id}/transactions/new", func(w http.ResponseWriter, r *http.Request) {
		accountID := chi.URLParam(r, "account_id")
		lineItemID := chi.URLParam(r, "line_item_id")
		data := struct {
			AccountID  string
			LineItemID string
			Today      string
		}{
			AccountID:  accountID,
			LineItemID: lineItemID,
			Today:      time.Now().Format("2006-01-02"),
		}

		// Render form into a buffer.
		var body bytes.Buffer
		if err := tmpl.ExecuteTemplate(&body, "transactions_add.tmpl", data); err != nil {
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
		if err := tmpl.ExecuteTemplate(w, "application.tmpl", pageData); err != nil {
			log.Printf("layout template error: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	// Nested POST route for creating transaction associated with line item
	r.Mount("/accounts/{account_id}/line-items/{line_item_id}/transactions", handlers.TransactionRoutes(tmpl, db.NewTransactionRepository(pool)))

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
