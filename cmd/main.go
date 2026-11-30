package main

import (
	"bytes"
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
	"time"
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

	// Initialize router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Initialize line items handler and mount routes
	lineItemRepo := db.NewLineItemRepository(pool)
	r.Mount("/line-items", handlers.LineItemRoutes(tmpl, lineItemRepo))

	config.Load()

	// Serve static assets (CSS and JS)
	// Stylesheets are served from static/stylesheets
	stylesDir := http.Dir(filepath.Join("static", "stylesheets"))
	r.Handle("/stylesheets/*", http.StripPrefix("/stylesheets/", http.FileServer(stylesDir)))
	// JavaScripts are served from static/javascripts
	jsDir := http.Dir(filepath.Join("static", "javascripts"))
	r.Handle("/javascripts/*", http.StripPrefix("/javascripts/", http.FileServer(jsDir)))

	// Mount accounts routes (including home page)
	r.Mount("/", handlers.NewAccountsHandler(db.NewAccountRepository(pool), tmpl).Router())
	// Register transactions index route
	r.Mount("/transactions", handlers.TransactionRoutes(tmpl, db.NewTransactionRepository(pool)))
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
