# Implementation Specification: Implement TransactionsRepo.Update

## 1. Objective
Create the missing HTTP edit‑update flow for transactions and ensure the `TransactionRepo.Update` method is correctly invoked to persist changes. This enables users to modify an existing transaction (date, memo, amount, category, reconciled flag, line‑item association, etc.) via the web UI.

## 2. Existing Architecture and Relevant Code
| Component | Path | Role |
|-----------|------|------|
| Domain model | `internal/domain/transaction.go` | `domain.Transaction` struct used throughout the codebase. |
| Repository interface (used by handlers) | `cmd/handlers/transactions_routes.go` (lines 24‑33) | Declares `Update(context.Context, domain.Transaction) error`. |
| Repository implementation | `internal/db/transaction_repo.go` (lines 171‑190) | Performs an `UPDATE` SQL statement on `checkbook_transactions`. |
| Existing handlers | `cmd/handlers/transactions_routes.go` | Provides `index`, `new`, `create`, `toggleReconciled`. No edit/update handlers exist yet. |
| Templates | `views/transactions/*.tmpl` | Contains `add.tmpl` for creation; a similar `edit.tmpl` will be needed (out of scope for this spec). |
| Router setup | `cmd/handlers/transactions_routes.go` (function `TransactionRoutes`) | Registers routes on a chi router. |

## 3. Required Changes
### 3.1 Files to Modify
| File | Change | Reason |
|------|--------|--------|
| `cmd/handlers/transactions_routes.go` | 1. Extend `TransactionRepo` interface comment to note the `Update` contract (already present).<br>2. In `TransactionRoutes`, add two new routes:<br>   - `r.Get("/{id}/edit", s.editForm)` – renders an edit form pre‑populated with the transaction data.<br>   - `r.Post("/{id}", s.update)` – processes the submitted form and calls `repo.Update`.
| | 3. Implement two new handler methods on `transactionService`:
| |   - `editForm(w http.ResponseWriter, r *http.Request)`:
| |     * Extract `id` from URL, fetch transaction via `repo.Show`.
| |     * Load the edit template (e.g., `transactions_edit.tmpl`).
| |     * Populate template data with the transaction fields and a `Today` value for the date input.
| |   - `update(w http.ResponseWriter, r *http.Request)`:
| |     * Parse form (similar to `create`).
| |     * Validate required fields (`date`, `memo`, `amount`).
| |     * Parse `date` and `amount`.
| |     * Resolve `line_item_id` and fetch the line item to obtain its name.
| |     * Compute the new `LineItemBalance` using the same logic as in `create` (add for "deposit", subtract otherwise).
| |     * Build a `domain.Transaction` with the existing `ID` (from URL) and all updated fields.
| |     * Call `repo.Update(r.Context(), tx)`. Propagate any error as HTTP 500.
| |     * Update the line‑item balance via `repo.UpdateLineItemBalance` (same as `create`).
| |     * Redirect back to the referring page or to `/transactions`.
| | 4. Add appropriate logging and error handling mirroring existing handlers.
| | 5. Update imports to include any new packages (`strconv`, `time`, etc.) used in the new handlers.
| `views/transactions` | (Optional) Add a new template file `edit.tmpl` for the edit form. **Not required** for the specification; the implementing agent can create a placeholder or reuse `add.tmpl`.
| `internal/db/transaction_repo.go` | Verify that the existing `Update` method updates **all mutable columns**, including `line_item`, `line_item_balance`, and `updated_at`. No code change is required unless the method currently omits any of these columns (it does not). Document that the method must be called with a fully populated `domain.Transaction`.

### 3.2 Files to Create
None required for the core implementation. If the team wishes to add a dedicated edit template, they may create `views/transactions/edit.tmpl`, but this is outside the mandatory scope.

## 4. Implementation Plan
1. **Read** `cmd/handlers/transactions_routes.go` to locate the `TransactionRepo` interface and `TransactionRoutes` function.
2. **Edit** the file:
   - Add the two route registrations after the existing ones.
   - Implement `editForm` and `update` methods on `transactionService` following the logic described above.
   - Ensure proper extraction of the transaction ID using `chi.URLParam(r, "id")`.
   - Re‑use existing parsing/validation code from `create` where possible.
   - After updating, call `repo.UpdateLineItemBalance` to keep the line‑item balance in sync.
   - Log each major step (fetch, parse, update) with `log.Printf` for debugging.
3. **Update imports** at the top of the file to include any newly referenced packages (`strconv`, `time`).
4. **Run gofmt** (`gofmt -s -w .`).
5. **Run go vet** and **go test ./...** to ensure the repository builds and existing tests still pass.
6. **Manual verification** (optional): start the server, navigate to `/transactions/{id}/edit`, submit changes, and confirm the DB row updates and line‑item balance changes.

## 5. Code Samples and Technical Details
```go
// In TransactionRoutes (cmd/handlers/transactions_routes.go)
func TransactionRoutes(t *template.Template, repo TransactionRepo) chi.Router {
    s := &transactionService{repo: repo, tmpl: t}
    r := chi.NewRouter()
    r.Get("/", s.index)
    r.Get("/new", s.new)
    r.Post("/", s.create)
    r.Get("/{id}/toggle-reconciled", s.toggleReconciled)
    // New edit/update routes
    r.Get("/{id}/edit", s.editForm) // renders edit form
    r.Post("/{id}", s.update)       // processes form submission
    return r
}
```

```go
// editForm handler (cmd/handlers/transactions_routes.go)
func (s *transactionService) editForm(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")
    tx, err := s.repo.Show(r.Context(), id)
    if err != nil {
        log.Printf("show transaction error: %v", err)
        http.Error(w, "transaction not found", http.StatusNotFound)
        return
    }
    // Prepare data for the template – reuse same struct as in `new` but include ID and existing values.
    data := struct {
        ID            string
        AccountID     string
        LineItemID    string
        Date          string // formatted for <input type="date">
        Memo          string
        Amount        string // keep as string for the form
        Category      string
        Reconciled    bool
        Today         string
    }{
        ID:         tx.ID,
        AccountID:  tx.AccountID,
        LineItemID: tx.LineItemID,
        Date:       tx.Date.Format("2006-01-02"),
        Memo:       tx.Memo,
        Amount:     fmt.Sprintf("%v", tx.Amount),
        Category:   tx.Category,
        Reconciled: tx.Reconciled,
        Today:      time.Now().Format("2006-01-02"),
    }
    var body bytes.Buffer
    if err := s.tmpl.ExecuteTemplate(&body, "transactions_edit.tmpl", data); err != nil {
        log.Printf("edit template error: %v", err)
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    page := struct {
        Title string
        Body  template.HTML
    }{Title: "Edit Transaction", Body: template.HTML(body.String())}
    if err := s.tmpl.ExecuteTemplate(w, "application.tmpl", page); err != nil {
        log.Printf("layout template error: %v", err)
        http.Error(w, err.Error(), http.StatusInternalServerError)
    }
}
```

```go
// update handler (cmd/handlers/transactions_routes.go)
func (s *transactionService) update(w http.ResponseWriter, r *http.Request) {
    if err := r.ParseForm(); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    id := chi.URLParam(r, "id")
    // Extract fields – same validation as in create.
    dateStr := r.FormValue("date")
    memo := r.FormValue("memo")
    amtStr := r.FormValue("amount")
    category := r.FormValue("category")
    accountID := r.FormValue("account_id")
    lineItemID := r.FormValue("line_item_id")
    reconciled := r.FormValue("reconciled") != ""
    if dateStr == "" || memo == "" || amtStr == "" {
        http.Error(w, "missing required fields", http.StatusBadRequest)
        return
    }
    d, err := time.Parse("2006-01-02", dateStr)
    if err != nil {
        http.Error(w, "invalid date", http.StatusBadRequest)
        return
    }
    amt, err := strconv.ParseFloat(amtStr, 64)
    if err != nil {
        http.Error(w, "invalid amount", http.StatusBadRequest)
        return
    }
    // Resolve line‑item name.
    li, err := s.repo.GetLineItem(r.Context(), lineItemID)
    if err != nil {
        log.Printf("line item lookup error: %v", err)
        http.Error(w, "invalid line item", http.StatusBadRequest)
        return
    }
    // Compute new balance.
    var current float64
    if li.Balance != nil {
        current = *li.Balance
    }
    var newBal float64
    if strings.EqualFold(category, "deposit") {
        newBal = current + amt
    } else {
        newBal = current - amt
    }
    tx := domain.Transaction{ID: id, Date: d, Memo: memo, Amount: amt, Category: category,
        AccountID: accountID, LineItemID: lineItemID, Reconciled: reconciled,
        LineItem: li.Name, LineItemBalance: newBal}
    // Persist transaction.
    if err := s.repo.Update(r.Context(), tx); err != nil {
        log.Printf("update transaction error: %v", err)
        http.Error(w, "internal server error", http.StatusInternalServerError)
        return
    }
    // Keep line‑item balance in sync.
    if err := s.repo.UpdateLineItemBalance(r.Context(), lineItemID, newBal); err != nil {
        log.Printf("update line item balance error: %v", err)
        http.Error(w, "internal server error", http.StatusInternalServerError)
        return
    }
    // Redirect back.
    redirect := r.Referer()
    if redirect == "" {
        redirect = "/transactions"
    }
    http.Redirect(w, r, redirect, http.StatusSeeOther)
}
```

## 6. Error Handling and Edge Cases
* Missing or malformed form fields → `400 Bad Request`.
* Invalid transaction ID (not found) → `404 Not Found`.
* Failure to fetch line item → `400 Bad Request`.
* Database errors from `repo.Update` or `repo.UpdateLineItemBalance` → log and return `500 Internal Server Error`.
* If the request lacks a `Referer` header, fall back to `/transactions`.
* All handlers must set `Content-Type: text/html; charset=utf-8` for rendered pages (as done in existing handlers).

## 7. Testing Requirements
* **Unit tests** for the new handlers should be added (e.g., `transactions_edit_test.go`). They can use a mock repository implementing the `TransactionRepo` interface, similar to `mockCreateRepo` in `transactions_new_test.go`.
* Test cases:
  1. GET `/transactions/{id}/edit` returns `200` and renders a form containing the transaction's existing values.
  2. POST `/transactions/{id}` with valid data calls `repo.Update` and `repo.UpdateLineItemBalance` with the correct arguments and redirects (`303 See Other`).
  3. Invalid form data results in `400`.
  4. Repository errors propagate as `500`.
* Existing tests must continue to pass.

## 8. Acceptance Criteria
- **Compilation**: `go build ./...` succeeds.
- **Formatting**: `gofmt -s -w .` makes no changes.
- **Static analysis**: `go vet ./...` reports no issues.
- **Route registration**: `TransactionRoutes` includes the new `GET /{id}/edit` and `POST /{id}` endpoints.
- **Handlers**: `editForm` renders an HTML page with a pre‑filled transaction edit form; `update` parses the form, updates the transaction via `repo.Update`, updates line‑item balance, and redirects.
- **Repository usage**: `repo.Update` is invoked with a fully populated `domain.Transaction` (including `ID`).
- **Tests**: All existing tests continue to pass; new unit tests for edit/update (if added) pass.
- **Logging**: Errors are logged using `log.Printf` consistent with other handlers.

## 9. Outstanding Questions and Assumptions
1. **Template availability** – The spec assumes an `transactions_edit.tmpl` template will be created. If it does not exist, the implementing agent can reuse `transactions_add.tmpl` as a placeholder.
2. **Redirect target** – The spec redirects back to the `Referer` header; if absent, it falls back to `/transactions`. This mirrors the behaviour of `toggleReconciled`.
3. **Line‑item balance logic** – The same deposit/withdrawal logic used in `create` is reused here. If business rules change, they should be updated in both places.
4. **Authentication/authorization** – Not addressed; existing handlers do not perform auth checks, so the new handlers follow the same pattern.

---
*Specification prepared for hand‑off to the implementation agent.*