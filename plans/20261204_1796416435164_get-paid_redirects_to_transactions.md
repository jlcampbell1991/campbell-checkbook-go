# Implementation Specification: Get-Paid Redirects to Transactions

## 1. Objective
Modify the **Get Paid** endpoint (`GET /pay-days/{id}/get-paid`) so that after processing any deposits it redirects the client to the **Transactions** list page (`/transactions`) instead of the home page (`/`). Update associated unit test to reflect the new redirect location.

## 2. Existing Architecture and Relevant Code
- **Handler registration** is performed in `cmd/handlers/payday.go` within `PayDayRoutes`. The route `/{id}/get-paid` calls `getPaidHandler`.
- **`getPaidHandler`** (lines 109‑168) loads the PayDay, its deposits, creates corresponding transactions, updates line‑item balances, and finally performs a redirect:
  ```go
  http.Redirect(w, r, "/", http.StatusSeeOther)
  ```
- **Unit test** for the handler resides in `cmd/handlers/payday_test.go` (`TestGetPaidHandler_NoDepositsRedirect`). It asserts that the `Location` header equals `"/"`.
- The project uses the **chi** router, standard `net/http`, and `html/template`. No other components depend on the redirect target.

## 3. Required Changes
### 3.1 Files to Modify
| File | Change | Reason |
|------|--------|--------|
| `cmd/handlers/payday.go` | Change the redirect URL from `"/"` to `"/transactions"` in `getPaidHandler`. | Aligns endpoint behavior with the new requirement. |
| `cmd/handlers/payday_test.go` | Update the expected `Location` header in `TestGetPaidHandler_NoDepositsRedirect` from `"/"` to `"/transactions"`. | Test must reflect the updated redirect location. |

### 3.2 Files to Create
None. All required functionality already exists; only small modifications are needed.

## 4. Implementation Plan
1. **Edit `cmd/handlers/payday.go`** – locate the line containing `http.Redirect(w, r, "/", http.StatusSeeOther)` and replace the path with `"/transactions"`.
2. **Edit `cmd/handlers/payday_test.go`** – modify the assertion that checks the `Location` header to expect `"/transactions"`.
3. Run `go test ./...` to ensure all tests, including the modified one, pass.
4. Run `gofmt -s -w .` (or rely on repository CI) to keep formatting consistent.
5. Verify that no other code paths reference the literal `"/"` as a post‑pay‑day redirect (search showed only the two locations above).

## 5. Code Samples and Technical Details
- **Redirect change** (payday.go):
  ```go
-  http.Redirect(w, r, "/", http.StatusSeeOther)
+  http.Redirect(w, r, "/transactions", http.StatusSeeOther)
  ```
- **Test assertion change** (payday_test.go):
  ```go
-  if loc := w.Header().Get("Location"); loc != "/" {
+  if loc := w.Header().Get("Location"); loc != "/transactions" {
  ```
No additional imports or error handling changes are required.

## 6. Error Handling and Edge Cases
- The handler already returns appropriate HTTP errors for missing PayDay or deposit retrieval failures; the redirect change does not affect those paths.
- If future code re‑uses the same redirect constant elsewhere, consider extracting a `const postPayDayRedirect = "/transactions"` to avoid duplication, but that is outside the current scope.

## 7. Testing Requirements
- **Unit test update**: `TestGetPaidHandler_NoDepositsRedirect` must expect `/transactions`.
- Run the full test suite to confirm no regressions:
  ```bash
  go test ./...
  ```
- Ensure the test still passes when there are no deposits (the handler skips transaction creation and directly redirects).
- No integration tests need modification because they rely on the generic redirect behavior.

## 8. Acceptance Criteria
- [ ] `getPaidHandler` redirects to `/transactions` (verified by reading source and by test).
- [ ] `TestGetPaidHandler_NoDepositsRedirect` passes and asserts the new location.
- [ ] All repository tests (`go test ./...`) pass.
- [ ] Code is formatted with `gofmt` and passes `go vet`.
- [ ] No other files are unintentionally modified.

## 9. Outstanding Questions and Assumptions
- **Assumption**: No other part of the application relies on the previous `/` redirect for navigation logic. A repository-wide search confirmed only the two locations.
- **Question**: Should the redirect be a permanent (`301`) or keep the current `303 See Other`? The existing behavior uses `StatusSeeOther`; we retain it.
- **Assumption**: The `/transactions` route is already implemented and functional (it exists in the codebase and is tested elsewhere).

---
*Specification authored by the grooming agent. Implementing agent should apply the described changes and run the verification steps.*