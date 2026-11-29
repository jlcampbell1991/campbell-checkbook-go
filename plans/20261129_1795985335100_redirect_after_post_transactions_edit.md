# Implementation Specification: Redirect After POST Transactions Edit

## 1. Objective
Create a proper post‑edit redirect for transactions. After a user edits a transaction (GET `/transactions/{id}/edit` → form → POST `/transactions/{id}/edit`), the server should redirect the browser back to the page the user came from **before** the edit form was displayed (the referring page), rather than always redirecting to the root (`/`).

## 2. Existing Architecture and Relevant Code
| File | Purpose |
|------|---------|
| `cmd/handlers/transactions_routes.go` | Sets up the chi router and defines the `edit` (GET) and `update` (POST) handlers via `transactionService`.
| `cmd/handlers/transactions_edit.go` | Implements `edit` (renders the edit form) and `update` (processes the submitted form). Currently `update` redirects to `r.Referer()` (or `/`).
| `views/transactions/edit.tmpl` | HTML template for the edit form. It contains hidden fields for `account_id` and `line_item_id` but no field to carry the original referring URL.
| `internal/domain/transaction.go` | Domain model – unchanged for this task.
| Tests (`transactions_edit_test.go`) | Verify rendering of the edit form and that a POST returns `StatusSeeOther`. The tests do not assert the `Location` header.

The project follows the global Go conventions (`gofmt`, `go vet`, etc.) and uses chi for routing.

## 3. Required Changes
### 3.1 Files to Modify
| File | Change |
|------|--------|
| `cmd/handlers/transactions_edit.go` | 1. In `edit` (GET) capture the request's `Referer` header (the page that linked to the edit form). Add this value to the template data struct as `PrevURL` (string).<br>2. In `update` (POST) read a new hidden form field `prev_url` (or similar). Use its value for the redirect if present; otherwise fall back to the existing logic (`r.Referer()` then `/`). Ensure the redirect uses `http.StatusSeeOther`.
| `views/transactions/edit.tmpl` | Add a hidden `<input type="hidden" name="prev_url" value="{{.PrevURL}}">` inside the form so the original referring URL is submitted with the POST.
| `cmd/handlers/transactions_edit_test.go` | Extend the existing test (or add a new test) to verify that when a `Referer` header is supplied on the GET request, the subsequent POST redirects to that URL. The test should set the `Referer` header on the GET request, capture the hidden `prev_url` value from the rendered form, then perform the POST with that value and assert `Location` header equals the original referer.

No new files are required.

## 4. Implementation Plan
1. **Edit GET handler**
   - Retrieve `r.Referer()` (may be empty). Store in a variable `prev := r.Referer()`.
   - Extend the `data` struct (currently fields ID, Date, Memo, …) with a new field `PrevURL string`.
   - Populate it with `prev`.
2. **Template Update**
   - Add the hidden input after the existing hidden fields.
3. **Update POST handler**
   - After parsing the form, read `prevURL := r.FormValue("prev_url")`.
   - Determine redirect target:
     ```go
     redirect := "/"
     if prevURL != "" {
         redirect = prevURL
     } else if r.Referer() != "" {
         redirect = r.Referer()
     }
     ```
   - Keep existing fallback to `/`.
4. **Test Adjustments**
   - In `TestTransactionEditPost`, perform a GET to obtain the form HTML, extract the hidden `prev_url` value (can be done by parsing the body string for `name="prev_url" value="..."`).
   - Use that value in the POST request's form data.
   - Set `Referer` header on the GET request to a known URL, e.g., `http://example.com/transactions`.
   - Assert that `w.Header().Get("Location")` equals that URL.
5. Run `go test ./...` to ensure all tests (including modified one) pass.
6. Run `gofmt -s -w .` and `go vet ./...` to satisfy conventions.

## 5. Code Samples and Technical Details
### 5.1 `edit` handler (excerpt)
```go
func (s *transactionService) edit(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")
    tx, err := s.repo.Show(r.Context(), id)
    // ... existing error handling ...
    data := struct {
        ID         string
        Date       time.Time
        Memo       string
        Amount     float64
        Category   string
        AccountID  string
        LineItemID string
        PrevURL    string // new field
    }{
        ID:         tx.ID,
        Date:       tx.Date,
        Memo:       tx.Memo,
        Amount:     tx.Amount,
        Category:   tx.Category,
        AccountID:  tx.AccountID,
        LineItemID: tx.LineItemID,
        PrevURL:    r.Referer(), // capture referring page
    }
    // render template as before
}
```
### 5.2 Template change (excerpt)
```html
{{define "transactions_edit.tmpl"}}
<h2>Edit Transaction</h2>
<form method="POST" action="/transactions/{{.ID}}/edit">
    ... existing fields ...
    <input type="hidden" name="account_id" value="{{.AccountID}}">
    <input type="hidden" name="line_item_id" value="{{.LineItemID}}">
    <input type="hidden" name="prev_url" value="{{.PrevURL}}">
    <button type="submit">Update</button>
</form>
{{end}}
```
### 5.3 `update` handler redirect logic (excerpt)
```go
func (s *transactionService) update(w http.ResponseWriter, r *http.Request) {
    if err := r.ParseForm(); err != nil { /* ... */ }
    // ... process form fields and update transaction ...
    // Determine redirect target
    redirect := "/"
    if prev := r.FormValue("prev_url"); prev != "" {
        redirect = prev
    } else if ref := r.Referer(); ref != "" {
        redirect = ref
    }
    http.Redirect(w, r, redirect, http.StatusSeeOther)
}
```
### 5.4 Test snippet (pseudo‑code)
```go
func TestTransactionEditPostRedirect(t *testing.T) {
    // Render form with referer header
    referer := "http://example.com/transactions"
    getReq := httptest.NewRequest(http.MethodGet, "/tx1/edit", nil)
    getReq.Header.Set("Referer", referer)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, getReq)
    // extract prev_url from body (simple string search)
    body := w.Body.String()
    // assume pattern: name="prev_url" value="..."
    // extract using strings.Split or regexp (omitted for brevity)
    prevURL := extractPrevURL(body)
    // POST with same form values plus prev_url
    form := url.Values{}
    // set required fields ...
    form.Set("prev_url", prevURL)
    postReq := httptest.NewRequest(http.MethodPost, "/tx1/edit", strings.NewReader(form.Encode()))
    postReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
    w2 := httptest.NewRecorder()
    router.ServeHTTP(w2, postReq)
    if loc := w2.Header().Get("Location"); loc != referer {
        t.Fatalf("expected redirect to %s, got %s", referer, loc)
    }
}
```
The actual test implementation can use `strings.Index`/`strings.Trim` to pull the hidden value.

## 6. Error Handling and Edge Cases
* If the original referer is empty, the hidden field will be empty; the POST handler falls back to the request's `Referer` (which will be the edit page) and finally to `/`.
* The hidden field must be URL‑escaped automatically by the browser when the form is submitted; no additional server‑side sanitisation is required beyond treating it as a plain string.
* Invalid or malicious URLs are not a security concern for an internal redirect (same‑origin), but the handler should not attempt to validate the scheme; it simply uses the value.

## 7. Testing Requirements
1. **Existing tests** must continue to pass.
2. **New test** (or extended `TestTransactionEditPost`) verifies that:
   - The GET request with a `Referer` header results in the rendered form containing a hidden `prev_url` field with that exact value.
   - The subsequent POST redirects (`StatusSeeOther`) to the same URL.
3. Ensure coverage for the fallback case (no referer) – the existing test already covers that path (redirect to `/`). No change needed.

Run:
```
go test ./...
```
All tests should succeed.

## 8. Acceptance Criteria
- [ ] `edit` GET handler includes the original referer URL in the template data.
- [ ] `edit.tmpl` contains a hidden `prev_url` input populated with that value.
- [ ] `update` POST handler redirects to the `prev_url` value when present; otherwise falls back to the original logic.
- [ ] Updated/added tests confirm the redirect behaviour with a non‑empty referer.
- [ ] `go test ./...` passes with 100% of existing tests and the new test.
- [ ] Code is formatted (`gofmt -s -w .`) and passes `go vet ./...`.

## 9. Outstanding Questions and Assumptions
1. **Assumption**: The referring page URL is safe to redirect to (same origin). No validation is required.
2. **Question**: Should the hidden field be named `prev_url` or something else? The spec chooses `prev_url`; if the codebase uses a different convention, adjust accordingly.
3. **Assumption**: No other handlers rely on the existing redirect behaviour; the change is isolated to the transaction edit flow.
4. **Question**: Do we need to update any documentation (e.g., README) about the new hidden field? Not required for this task.

---
*The specification is ready for implementation by another LLM coding agent.*