# Implementation Specification: Transactions/New Doesn't Render HTML

## 1. Objective

Fix the **"New Transaction"** page (`/accounts/{account_id}/line-items/{line_item_id}/transactions/new`) so that the server returns rendered HTML instead of the raw template source. The page must be served with the correct `Content‑Type: text/html; charset=utf-8` header and must render the `transactions_add.tmpl` template correctly.

## 2. Existing Architecture and Relevant Code

- **Template**: `views/transactions/add.tmpl` defines `{{define "transactions_add.tmpl"}} … {{end}}`. It expects a struct with fields `AccountID` and `LineItemID`.
- **Router registration** (nested route) – `cmd/main.go` registers a chi `GET` handler that extracts `account_id` and `line_item_id` from the URL and executes the template directly:
  ```go
  if err := tmpl.ExecuteTemplate(w, "transactions_add.tmpl", data); err != nil { … }
  ```
- **Service‑level handler** – `cmd/handlers/transactions_routes.go` implements `transactionService.new` for the `/transactions/new` route. It also executes the same template directly to `http.ResponseWriter`.
- Both handlers write the rendered template **without** setting a `Content‑Type` header, causing browsers to treat the response as plain‑text and display the markup literally.
- Existing tests (`transactions_nested_new_test.go`) only assert that the response body contains the expected title; they do not verify the header.

## 3. Required Changes

### 3.1 Files to Modify

| File | Change | Reason |
|------|--------|--------|
| `cmd/main.go` (lines 73‑88) | Insert `w.Header().Set("Content-Type", "text/html; charset=utf-8")` **before** calling `tmpl.ExecuteTemplate`. | Ensures the nested route returns proper HTML.
| `cmd/handlers/transactions_routes.go` (function `new`) | Insert the same header setting before executing the template. | Guarantees the `/transactions/new` endpoint also returns correct HTML.

### 3.2 Files to Create

| File | Responsibility |
|------|----------------|
| `cmd/handlers/transactions_new_contenttype_test.go` | New unit test that verifies the `Content‑Type` header is `text/html; charset=utf-8` for both the service‑level `new` handler and the nested route defined in `main.go`. The test will spin up a temporary chi router mirroring the production registration, issue a GET request to each endpoint, and assert on `rec.Header().Get("Content-Type")`.

## 4. Implementation Plan

1. **Update `cmd/main.go`**
   - Locate the anonymous handler for the nested route (lines 73‑88).
   - Add the header line immediately after extracting the URL parameters and before template execution.
   - The final block will look like:
   ```go
   data := struct { AccountID string; LineItemID string }{AccountID: accountID, LineItemID: lineItemID}
   w.Header().Set("Content-Type", "text/html; charset=utf-8")
   if err := tmpl.ExecuteTemplate(w, "transactions_add.tmpl", data); err != nil { … }
   ```
2. **Update `cmd/handlers/transactions_routes.go`**
   - In `func (s *transactionService) new` (lines 84‑106), add the same header line before `s.tmpl.ExecuteTemplate`.
   - Ensure imports already include `net/http`; no new imports required.
3. **Add a new test file**
   - Create `cmd/handlers/transactions_new_contenttype_test.go`.
   - Re‑use the existing template parsing logic (`template.New("”).Funcs(...).ParseGlob("../../views/**/*.tmpl")`).
   - Build a chi router:
     ```go
     r := chi.NewRouter()
     r.Mount("/transactions", TransactionRoutes(tmpl, &mockRepo{}))
     r.Get("/accounts/{account_id}/line-items/{line_item_id}/transactions/new", nestedHandler)
     ```
   - `nestedHandler` can be copied from `main.go` (or call the same inline logic) to keep the test realistic.
   - Perform two sub‑tests:
     * **Service‑level** – `GET /transactions/new?account_id=foo&line_item_id=bar`.
     * **Nested** – `GET /accounts/foo/line-items/bar/transactions/new`.
   - For each request, assert:
     ```go
     if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
         t.Fatalf("expected Content-Type text/html; charset=utf-8, got %s", ct)
     }
     ```
   - Also retain the existing body‑content assertion (`bytes.Contains(..., []byte("New Transaction"))`).
4. **Run `go test ./...`** to ensure all existing tests still pass and the new test succeeds.
5. **Run `gofmt -s -w .`** (automatically enforced by the repository’s conventions) – no additional lint changes are required.

## 5. Code Samples and Technical Details

### Header insertion (both files)
```go
w.Header().Set("Content-Type", "text/html; charset=utf-8")
```
Place this line **immediately before** the call to `ExecuteTemplate`.

### New test file skeleton
```go
package handlers

import (
    "bytes"
    "html/template"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/go-chi/chi/v5"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

// Minimal mock that satisfies TransactionRepo – only needed for router construction.
 type mockRepo struct{}
 func (m *mockRepo) Index(page int) ([]domain.Transaction, error) { return nil, nil }
 func (m *mockRepo) Create(context.Context, domain.Transaction) (string, error) { return "id", nil }

func TestTransactionNewContentType(t *testing.T) {
    funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "Lower": domain.Lower}
    tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
    if err != nil { t.Fatalf("template parse: %v", err) }

    // Service‑level route
    r := chi.NewRouter()
    r.Mount("/transactions", TransactionRoutes(tmpl, &mockRepo{}))

    // Nested route – copy the inline handler from main.go
    r.Get("/accounts/{account_id}/line-items/{line_item_id}/transactions/new", func(w http.ResponseWriter, r *http.Request) {
        accountID := chi.URLParam(r, "account_id")
        lineItemID := chi.URLParam(r, "line_item_id")
        data := struct { AccountID, LineItemID string }{accountID, lineItemID}
        w.Header().Set("Content-Type", "text/html; charset=utf-8")
        if err := tmpl.ExecuteTemplate(w, "transactions_add.tmpl", data); err != nil {
            t.Fatalf("template error: %v", err)
        }
    })

    tests := []struct{ name, url string }{
        {"service", "/transactions/new?account_id=acc&line_item_id=li"},
        {"nested", "/accounts/acc/line-items/li/transactions/new"},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            rec := httptest.NewRecorder()
            req := httptest.NewRequest(http.MethodGet, tt.url, nil)
            r.ServeHTTP(rec, req)
            if rec.Code != http.StatusOK {
                t.Fatalf("expected 200, got %d", rec.Code)
            }
            if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
                t.Fatalf("wrong Content-Type: %s", ct)
            }
            if !bytes.Contains(rec.Body.Bytes(), []byte("New Transaction")) {
                t.Fatalf("response missing form title")
            }
        })
    }
}
```
The test mirrors production behaviour and validates the new header.

## 6. Error Handling and Edge Cases

- If `tmpl.ExecuteTemplate` fails, the existing error‑logging and `http.Error` behaviour remains unchanged.
- Setting the header **must precede** any write to `ResponseWriter`; otherwise the header write will be ignored. The implementation places the call right before template execution, satisfying this requirement.
- No changes to request parsing logic; the existing fallback to URL params stays intact.

## 7. Testing Requirements

1. **Run existing test suite** – ensure no regressions.
2. **New test** (`transactions_new_contenttype_test.go`) must pass, confirming:
   - HTTP 200 status.
   - `Content-Type` header exactly `text/html; charset=utf-8`.
   - Body contains the string `New Transaction`.
3. **Manual verification** (optional): start the server and visit the URL in a browser; the form should render normally.

## 8. Acceptance Criteria

- [ ] GET `/accounts/{account_id}/line-items/{line_item_id}/transactions/new` returns **HTTP 200** and **Content‑Type `text/html; charset=utf-8`**.
- [ ] The response body contains the rendered HTML form (title “New Transaction” and input fields) – not the literal template source.
- [ ] The existing `/transactions/new` endpoint behaves identically (returns proper header and rendered HTML).
- [ ] All existing tests continue to pass.
- [ ] New test `transactions_new_contenttype_test.go` passes.
- [ ] Code is formatted with `gofmt` and passes `go vet`.

## 9. Outstanding Questions and Assumptions

- The repository currently does not enforce a default `Content‑Type` for all handlers. This change is limited to the two handlers that render templates directly. If other handlers later render HTML without a layout, they may need the same header – but that is outside the scope of this ticket.
- No changes to middleware or global response handling are required.
- The test uses a minimal mock repository; it assumes that the template parsing path (`../../views/**/*.tmpl`) resolves correctly relative to the test file, which matches the existing pattern used in other tests.