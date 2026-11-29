# Implementation Specification: Transactions Form Line Item

## 1. Objective
Create backend support so that when a user submits the **New Transaction** form from the nested URL
```
/accounts/{account_id}/line-items/{line_item_id}/transactions/new
```
the posted transaction is automatically associated with the `line_item_id` extracted from the request path. The implementation must:
- Render the form with a correct `action` attribute that posts to the nested endpoint.
- Accept POST requests both on the existing flat `/transactions` endpoint **and** on the nested `/accounts/{account_id}/line-items/{line_item_id}/transactions` endpoint.
- Use the `line_item_id` (and `account_id`) from the URL when the corresponding form fields are missing or empty.
- Preserve existing behaviour for the flat endpoint.
- Include unit‑tests that verify the association and correct redirects.

## 2. Existing Architecture and Relevant Code
| Component | Path | Purpose |
|-----------|------|---------|
| Transaction service (handlers) | `cmd/handlers/transactions_routes.go` | Provides `transactionService` with `new` (GET) and `create` (POST) handlers. The `create` handler reads `account_id` and `line_item_id` from form values only. |
| Transaction repository interface | `cmd/handlers/transactions_routes.go` (interface) | `Create(context.Context, domain.Transaction) (string, error)` stores a transaction. |
| Transaction domain model | `internal/domain/transaction.go` | Struct fields include `AccountID` and `LineItemID`. |
| Templates | `views/transactions/add.tmpl` | Renders the new‑transaction form. The form currently posts to `/transactions` and includes hidden fields for `account_id` and `line_item_id`. |
| Nested GET route (form display) | `cmd/main.go` (lines 75‑108) | Handles `GET /accounts/{account_id}/line-items/{line_item_id}/transactions/new` and renders the same template. |
| Tests covering flat POST | `cmd/handlers/transactions_new_test.go` | Verifies that a POST to `/transactions` creates a transaction and redirects to `/line-items/<line_item_id>`. |
| Tests for nested GET | `cmd/handlers/transactions_nested_new_test.go` & `transactions_new_contenttype_test.go` | Verify that the nested GET returns HTTP 200 and renders HTML. |

The project follows the global Go conventions (`gofmt`, `go vet`, `go test`). All changes must run through these checks.

## 3. Required Changes
### 3.1 Files to Modify
1. **`views/transactions/add.tmpl`**
   - Change the `<form>` `action` attribute from a static `/transactions` to the nested path using the supplied IDs:
     ```html
     <form method="POST" action="/accounts/{{.AccountID}}/line-items/{{.LineItemID}}/transactions">
     ```
   - Keep the hidden inputs; they act as a fallback for the flat endpoint.
2. **`cmd/handlers/transactions_routes.go`**
   - Update `create` method:
     - After parsing the form, if `account_id` or `line_item_id` are empty, read them from `chi.URLParam(r, "account_id")` and `chi.URLParam(r, "line_item_id")` respectively.
     - This makes the handler usable for both flat and nested POST routes.
3. **`cmd/main.go`**
   - Add a **POST** route for the nested endpoint right after the existing nested GET route:
     ```go
     r.Post("/accounts/{account_id}/line-items/{line_item_id}/transactions", func(w http.ResponseWriter, r *http.Request) {
         // Re‑use the same service instance as the flat route.
         // The handler will pick up URL params if form fields are missing.
         // Create a temporary router to call the service method.
         // For simplicity we invoke the same logic directly.
         // The transactionService instance is created earlier in main.go via
         // handlers.TransactionRoutes(tmpl, db.NewTransactionRepository(pool)) –
         // we will retrieve it via a closure.
     })
     ```
   - To avoid duplicating service construction, instantiate the service once before routing and reuse it for both the flat and nested routes.
4. **`cmd/handlers/transactions_new_test.go`** (or a new test file)
   - Add a test `TestNestedTransactionCreate` that:
     - Builds the router with the new nested POST route.
     - Submits a POST request **without** the hidden `line_item_id` field (only `account_id` present) to the nested URL.
     - Asserts that `repo.Create` receives a `Transaction` whose `LineItemID` matches the URL param.
     - Checks that the redirect location is `/line-items/<line_item_id>`.
5. **`cmd/handlers/transactions_routes_test.go`** (optional) – update any imports if needed after service changes.

### 3.2 Files to Create
- **`cmd/handlers/transactions_routes_test.go`** (if a separate test file is preferred) – contains the new nested POST test described above.

## 4. Implementation Plan
1. **Template Update** – edit `add.tmpl` to use the dynamic `action` URL.
2. **Service Adjustment** – modify `transactionService.create` to fallback to URL params for `account_id` and `line_item_id` when form values are empty.
3. **Router Extension** – in `cmd/main.go`:
   - Create a single `transactionService` instance before mounting routes.
   - Register the flat routes via `TransactionRoutes` as before.
   - Register the nested POST route that calls the same `create` method on the same service instance.
4. **Tests** – add a new test exercising the nested POST flow.
5. **Run Checks** – execute `go test ./...`, `go vet ./...`, and `gofmt -s -w .`.
6. **Documentation** – ensure comments explain the dual‑endpoint behaviour.

## 5. Code Samples and Technical Details
### 5.1 `add.tmpl` snippet
```gohtml
{{define "transactions_add.tmpl"}}
<h2>New Transaction</h2>
<form method="POST" action="/accounts/{{.AccountID}}/line-items/{{.LineItemID}}/transactions">
    ...
    <input type="hidden" name="account_id" value="{{.AccountID}}">
    <input type="hidden" name="line_item_id" value="{{.LineItemID}}">
    <button type="submit" style="width:100%;">Create</button>
</form>
{{end}}
```
### 5.2 `transactionService.create` changes (excerpt)
```go
func (s *transactionService) create(w http.ResponseWriter, r *http.Request) {
    if err := r.ParseForm(); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    // Prefer form values, fall back to URL params.
    accountID := r.FormValue("account_id")
    if accountID == "" {
        accountID = chi.URLParam(r, "account_id")
    }
    lineItemID := r.FormValue("line_item_id")
    if lineItemID == "" {
        lineItemID = chi.URLParam(r, "line_item_id")
    }
    // ... existing validation and parsing ...
    tx := domain.Transaction{Date: d, Memo: memo, Amount: amt, Category: category,
        AccountID: accountID, LineItemID: lineItemID, Reconciled: reconciled}
    // ... repo.Create and redirect logic unchanged ...
}
```
### 5.3 `cmd/main.go` router additions (excerpt)
```go
// Initialise the shared service once.
transactionService := &handlers.TransactionService{ // actually use the constructor pattern
    // The TransactionRoutes function already creates a service; reuse its repo and tmpl.
    // We'll create it manually to keep a reference.
}
// Simpler: reuse the router returned by TransactionRoutes for flat routes.
transactionRouter := handlers.TransactionRoutes(tmpl, db.NewTransactionRepository(pool))
// Flat routes
r.Mount("/transactions", transactionRouter)

// Nested POST route – reuse the same service implementation.
r.Post("/accounts/{account_id}/line-items/{line_item_id}/transactions", func(w http.ResponseWriter, r *http.Request) {
    // We can call the same handler method directly.
    // Create a temporary service that wraps the repo and tmpl.
    s := &handlers.transactionService{repo: db.NewTransactionRepository(pool), tmpl: tmpl}
    s.create(w, r)
})
```
*(Exact construction may vary; the key point is to invoke `s.create` with the same dependencies.)*

## 6. Error Handling and Edge Cases
- **Missing IDs**: If both the form field and URL param are missing, return `400 Bad Request` with a clear message.
- **Invalid date/amount**: Existing validation remains unchanged.
- **Redirect**: After successful creation, redirect to `/line-items/<line_item_id>` if a line item ID is known; otherwise fallback to `/`.
- **Content‑Type**: Ensure the nested GET still sets `Content-Type: text/html; charset=utf-8` (already present).

## 7. Testing Requirements
1. **Existing flat POST test** – must continue to pass unchanged.
2. **New nested POST test** (`TestNestedTransactionCreate`):
   - Use the same mock repository as `TestTransactionCreate`.
   - POST to `/accounts/acc123/line-items/li456/transactions` **without** `line_item_id` hidden field (or set it empty) but include `account_id`.
   - Verify:
     * `repo.Create` is called.
     * `createdTx.LineItemID == "li456"`.
     * Redirect location is `/line-items/li456`.
3. **GET nested form test** – already exists; ensure it still passes.
4. Run `go test ./...` and ensure no regressions.

## 8. Acceptance Criteria
- [ ] The form rendered at `/accounts/{account_id}/line-items/{line_item_id}/transactions/new` posts to the nested URL.
- [ ] Submitting the form (POST) to the nested URL creates a transaction with the correct `AccountID` and `LineItemID` (derived from URL when not present in form).
- [ ] The existing flat POST endpoint (`/transactions`) continues to work unchanged.
- [ ] After creation, the server redirects to `/line-items/{line_item_id}` if available, otherwise to `/`.
- [ ] All unit tests (`go test ./...`) pass.
- [ ] `go vet ./...` reports no issues.
- [ ] `gofmt -s -w .` has been run and the repository is formatted.

## 9. Outstanding Questions and Assumptions
- **Assumption**: The hidden fields in the form remain for backward compatibility; they are not removed.
- **Question**: Should the nested POST route also accept a query‑string version (`?account_id=...&line_item_id=...`)? The current implementation falls back to URL params, which satisfies the primary requirement.
- **Assumption**: No other parts of the code rely on the form action being exactly `/transactions`; updating the template will not break other tests because they target the handler directly rather than the rendered HTML.

---
*This specification is intended for a downstream LLM coding agent. No code has been modified yet.*