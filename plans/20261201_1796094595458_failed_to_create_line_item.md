# Implementation Specification: Failed To Create Line Item

## 1. Objective
Implement the missing ID generation for line‑item creation so that a POST to `/accounts/{account_id}/line-items` succeeds. The current implementation attempts to `INSERT … RETURNING id` but the `id` column in the database does not have a default value, causing a `NULL` scan error (`cannot scan NULL into *string`). We need to generate a UUID in Go, include it in the INSERT statement, and return the generated ID.

## 2. Existing Architecture and Relevant Code
- **Domain model**: `internal/domain/lineitem.go` defines `type LineItem struct { ID string; Name string; Balance *float64; ... }`.
- **Repository interface**: `cmd/handlers/line_items.go` uses `LineItemRepo.Insert(ctx, li)` which currently forwards to `internal/db/line_item_repository.go`.
- **Current Insert implementation** (`internal/db/line_item_repository.go`):
  ```go
  const query = `INSERT INTO checkbook_line_items (name, balance, account_id) VALUES ($1, $2, $3) RETURNING id`
  var id string
  var bal interface{}
  if li.Balance != nil { bal = *li.Balance } else { bal = nil }
  if err := r.Pool.QueryRow(ctx, query, li.Name, bal, li.AccountID).Scan(&id); err != nil {
      return "", err
  }
  return id, nil
  ```
- **Handler** (`cmd/main.go`): parses form, builds `domain.LineItem{Name: name, Balance: &bal, AccountID: acct}` and calls `Insert`. The handler expects a successful insert and redirects.
- **Tests**: No unit test currently covers the Insert path, but integration tests will exercise the POST endpoint.

## 3. Required Changes
### 3.1 Files to Modify
| File | Change | Reason |
|------|--------|--------|
| `internal/db/line_item_repository.go` | 1. Add import for `github.com/google/uuid` (or `github.com/jackc/pgx/v5/pgxpool` already present). 2. Generate a new UUID before the INSERT. 3. Extend the INSERT statement to include the `id` column (`INSERT INTO checkbook_line_items (id, name, balance, account_id) VALUES ($1, $2, $3, $4) RETURNING id`). 4. Pass the generated UUID as the first argument to `QueryRow`. 5. Remove reliance on the DB to generate the ID, guaranteeing a non‑NULL value. | The DB schema does not auto‑populate `id`; inserting a generated UUID prevents the NULL scan error.

### 3.2 Files to Create
_None_. No new files are required; the fix is confined to the existing repository implementation.

## 4. Implementation Plan
1. **Import UUID package**: Add `"github.com/google/uuid"` to the import block.
2. **Generate UUID**: Inside `Insert`, before constructing the query, create `newID := uuid.New().String()`.
3. **Update query**: Change the SQL to include the `id` column as the first placeholder.
4. **Execute query**: Call `r.Pool.QueryRow(ctx, query, newID, li.Name, bal, li.AccountID).Scan(&id)`.
5. **Return the generated ID** (which will be identical to `newID`).
6. **Run gofmt** on the file after modification.
7. **Run verification steps**:
   - `go vet ./...`
   - `go test ./...` (ensure all existing tests still pass).
   - Manually run the server (if feasible) and perform a POST request to create a line item to confirm the 500 error is gone.
8. **Update any documentation/comments** if they reference the old INSERT semantics.

## 5. Code Samples and Technical Details
```go
// internal/db/line_item_repository.go (excerpt after change)
import (
    "context"
    "database/sql"
    "fmt"
    "github.com/google/uuid"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

func (r *LineItemRepository) Insert(ctx context.Context, li domain.LineItem) (string, error) {
    const query = `INSERT INTO checkbook_line_items (id, name, balance, account_id) VALUES ($1, $2, $3, $4) RETURNING id`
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
- **Imports**: `github.com/google/uuid` is a lightweight dependency already used elsewhere in the repo (e.g., transaction repo). No version conflict.
- **Error handling**: Propagate any DB error unchanged.
- **Return value**: The DB returns the same `id` we inserted; returning it keeps the existing contract unchanged.

## 6. Error Handling and Edge Cases
- If the UUID generation fails (unlikely), the function will still attempt the insert with an empty string, which will cause a DB error; the error will be propagated to the handler, resulting in a 500 – acceptable for this low‑probability case.
- `bal` handling remains unchanged; `NULL` is passed when the balance is omitted, matching current behavior.
- No changes to the handler logic; the redirect path remains the same.

## 7. Testing Requirements
1. **Unit test**: Add a test case in `cmd/handlers/line_items_test.go` (or a new test file) that uses a mock repository where `InsertFn` returns a non‑empty ID and ensures the handler returns a 303 redirect (or 303/SeeOther) on success.
2. **Integration test**: Run the existing end‑to‑end test suite (`go test ./...`) after the change; all tests should still pass.
3. **Manual verification** (optional but recommended): Start the server, POST to `/accounts/<id>/line-items` with valid form data, and verify a 303 redirect and that the line item appears when subsequently viewing the account page.

## 8. Acceptance Criteria
- [ ] POST `/accounts/{account_id}/line-items` returns HTTP 303 (SeeOther) on valid input.
- [ ] No server logs contain `line‑item insert error` for successful inserts.
- [ ] The line item is persisted with a non‑NULL `id` (visible via subsequent GET requests).
- [ ] `go vet ./...` passes with no issues.
- [ ] `go test ./...` passes with all existing tests.
- [ ] The modified file is formatted with `gofmt`.

## 9. Outstanding Questions and Assumptions
- **Database schema**: We assume the `checkbook_line_items` table has an `id` column of type `text`/`uuid` that accepts the generated UUID. If the column type is different, the insert will fail; the assumption is validated by the existing `TransactionRepository` which stores UUID strings.
- **UUID package**: The project already depends on `github.com/google/uuid` (used in `transaction_repo.go`), so adding it here does not introduce a new dependency.
- **Tests for Insert**: No current test exercises the Insert path; adding one is optional but recommended for future regression detection.