# Implementation Specification: New Line Items Not Being Selected

## 1. Objective

When a user creates a new line item via the **POST** endpoint `/accounts/{account_id}/line-items`, the record is persisted in the database, but it does not appear on the home page (`/`). This is because newly inserted line items are not marked as **active**, and the queries that render accounts filter on `items.active = true`. The goal is to ensure that newly created line items are selected and displayed correctly.

## 2. Existing Architecture and Relevant Code

| Component | File | Role |
|-----------|------|------|
| HTTP handler for line‑item creation | `cmd/main.go` (lines 96‑121) | Parses the form, builds a `domain.LineItem`, calls `LineItemRepo.Insert`, then redirects to the account page. |
| Repository interface for line items | `cmd/handlers/line_items.go` (lines 17‑23) | Defines `Insert`, `Show`, `GetTransactions`, `GetPayDayDeposits`, `DeleteTransaction`. |
| Concrete repository implementation | `internal/db/line_item_repository.go` (lines 173‑188) | Performs the `INSERT` into `checkbook_line_items`. |
| Domain model | `internal/domain/lineitem.go` | `type LineItem struct { ID string; Name string; Balance *float64; Active bool; AccountID string; ... }` |
| Account index query | `internal/db/account_repo.go` (function `Index`) | Retrieves accounts and their line items with the clause `items.active = true`. |
| Home page template | `views/accounts/account_items_layout.tmpl` | Renders each line item from `.LineItems`. |

The `Insert` method currently inserts only `id, name, balance, account_id`. The `active` column in the `checkbook_line_items` table defaults to **false** (or NULL), causing the `Index` query to filter the new line item out.

## 3. Required Changes

### 3.1 Files to Modify

1. **`internal/db/line_item_repository.go`**
   - Update the `INSERT` statement to include the `active` column and set it to `true` for every new line item.
   - Adjust the `QueryRow` call to pass the additional argument.
   - Add a brief comment explaining why the `active` flag is set.

2. **(Optional) `internal/db/mock_line_item_repo.go`** – no functional change required, but ensure the mock’s `InsertFn` signature matches the updated repository (it already returns `(string, error)` and does not depend on the column list).

3. **`cmd/main.go`** – no code change needed; the handler already redirects to the account page after insertion.

### 3.2 Files to Create

*None*. All required functionality can be achieved by updating the existing repository implementation.

## 4. Implementation Plan

1. Open `internal/db/line_item_repository.go`.
2. Locate the `Insert` method (lines around 173).
3. Change the SQL constant:
   ```go
   const query = `INSERT INTO checkbook_line_items (id, name, balance, account_id, active) VALUES ($1, $2, $3, $4, true) RETURNING id`
   ```
   - If the table uses a different column order, verify the column names with the database schema (assumed to be `active` boolean).
4. Ensure the `QueryRow` call passes the same four parameters (`newID, li.Name, bal, li.AccountID`). No extra parameter is needed because `true` is literal in the query.
5. Run `go test ./...` to ensure no compilation errors.
6. Run `go vet ./...` and `gofmt -s -w .` (the formatting step will be performed automatically by the OpenCode workflow).
7. Manually verify the behavior:
   - Start the server (`make run`).
   - Create a line item via the web form.
   - Confirm the new line item appears on the home page (account index) without needing a page refresh beyond the redirect.

## 5. Code Samples and Technical Details

```go
// internal/db/line_item_repository.go
func (r *LineItemRepository) Insert(ctx context.Context, li domain.LineItem) (string, error) {
    // NOTE: `active` is set to true so that the newly created line item is included
    // in the account index query, which filters on `items.active = true`.
    const query = `INSERT INTO checkbook_line_items (id, name, balance, account_id, active) VALUES ($1, $2, $3, $4, true) RETURNING id`
    newID := uuid.New().String()
    var bal interface{}
    if li.Balance != nil {
        bal = *li.Balance
    } else {
        bal = nil
    }
    var id string
    if err := r.Pool.QueryRow(ctx, query, newID, li.Name, bal, li.AccountID).Scan(&id); err != nil {
        return "", err
    }
    return id, nil
}
```

## 6. Error Handling and Edge Cases

- If the `INSERT` fails (e.g., due to a constraint violation), the error is logged by the caller (`cmd/main.go`) and a `500 Internal Server Error` is returned to the client.
- The `active` flag is hard‑coded to `true`; there is currently no UI to create inactive line items, so this aligns with existing UX.
- No change to existing tests is required because they mock the repository layer; however, future integration tests that verify visibility should now pass.

## 7. Testing Requirements

1. **Unit tests** – none need to be added; existing tests compile against the updated method.
2. **Integration test (manual)** – after implementing the change, run the server and perform the POST flow to ensure the line item appears on the account page.
3. **Future automated test suggestion** – add a test that:
   - Starts an in‑memory PostgreSQL (or uses a test DB),
   - Calls the POST endpoint,
   - Queries the `AccountRepository.Index` result and asserts that the new line item is present.
   This is optional for now.

## 8. Acceptance Criteria

- [ ] Creating a line item via the POST endpoint does not return an error and redirects to the account page (`/accounts/{account_id}`).
- [ ] The newly created line item is listed on the home page (account index) immediately after the redirect.
- [ ] No existing tests fail (`go test ./...` passes).
- [ ] `go vet ./...` reports no issues.
- [ ] All source files are formatted with `gofmt` (`gofmt -s -w .`).

## 9. Outstanding Questions and Assumptions

- **Assumption**: The `checkbook_line_items` table has an `active` boolean column. If the column name differs, the developer must adjust the query accordingly.
- **Assumption**: Setting `active` to `true` unconditionally is acceptable for the current product requirements (no UI for inactive items).
- **Question**: Does the database enforce a NOT NULL constraint on `active`? If so, the literal `true` satisfies it.
- **Question**: Are there any triggers or additional business logic that rely on the `active` flag being explicitly provided? If they exist, the literal `true` is still appropriate.

---
*Prepared for the implementing LLM coding agent.*