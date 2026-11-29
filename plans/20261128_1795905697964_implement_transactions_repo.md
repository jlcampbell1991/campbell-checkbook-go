# Implementation Specification: Implement Transactions Repo

## 1. Objective
Create a functional persistence layer for transactions. Implement the stubbed methods in `internal/db/transaction_repo.go` so that the application can retrieve transaction data from PostgreSQL, both paginated (for the UI) and as a full list (for CSV export).

## 2. Existing Architecture and Relevant Code
| Component | Path | Role |
|-----------|------|------|
| Domain model | `internal/domain/transaction.go` | Defines the `Transaction` struct used throughout the code base. |
| Repository interface (implicit) | `cmd/handlers/transactions.go` | Calls `transactionRepo.Index(page int)` to obtain a slice of `domain.Transaction`. |
| Existing repository pattern | `internal/db/account_repo.go` | Fully‑implemented example that uses `pgxpool.Pool`, a `context.Context` argument, and scans rows into domain structs. It demonstrates error handling, `defer rows.Close()`, and use of `sql.Null*` where appropriate. |
| Database connection | `internal/db/db.go` (creates a `*pgxpool.Pool` shared by repositories). |
| Test harness | `cmd/handlers/transactions_test.go` uses a mock repository; it does **not** depend on the real DB implementation, but the real repository must compile and work for production runs.

The `Transaction` struct fields (matching the Scala model) are:
```go
type Transaction struct {
    ID              string    `json:"id"`
    Date            time.Time `json:"date"`
    Memo            string    `json:"memo"`
    Amount          float64   `json:"amount"`
    Category        string    `json:"category"`
    LineItemID      string    `json:"line_item_id"`
    LineItem        string    `json:"line_item"`
    LineItemBalance float64   `json:"line_item_balance"`
    Reconciled      bool      `json:"reconciled"`
    AccountID       string    `json:"account_id"`
    LocationID      string    `json:"location_id"`
}
```
The database table `checkbook_transactions` (used by the Scala reference) contains matching columns. The Go implementation will query the same column set.

## 3. Required Changes
### 3.1 Files to Modify
| File | Change | Reason |
|------|--------|--------|
| `internal/db/transaction_repo.go` | Add necessary imports (`context`, `time`). Implement two methods:
- `Index(page int) ([]domain.Transaction, error)` – performs a paginated SELECT with `LIMIT 50 OFFSET page*50`, orders by `reconciled, date DESC`, scans rows into `domain.Transaction` values, returns the slice.
- `GetAll() ([]domain.Transaction, error)` – SELECT * (no LIMIT/OFFSET) ordered by `date DESC`, scans similarly.
Both methods must use `r.Pool.Query` (or `QueryContext` equivalent) with a background context, handle errors, close rows, and propagate any scanning errors.
| This brings the repository from a stub to a working data‑access layer consistent with the existing `AccountRepository` implementation. |

### 3.2 Files to Create
None. All required functionality lives in the existing file.

## 4. Implementation Plan
1. Open `internal/db/transaction_repo.go`.
2. Add imports:
   ```go
   import (
       "context"
       "time"
       "github.com/jackc/pgx/v5/pgxpool"
       "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
   )
   ```
3. Define a constant for page size (e.g., `const pageSize = 50`).
4. Implement `Index(page int)`:
   - Compute `offset := page * pageSize`.
   - Execute query with placeholders `$1, $2` for `LIMIT` and `OFFSET`.
   - Scan columns in the exact order they appear in the SELECT into temporary variables, then assign to a `domain.Transaction` struct (convert the date column to `time.Time`).
   - Append each transaction to a slice, return it.
5. Implement `GetAll()` similarly but without LIMIT/OFFSET.
6. Ensure both functions return errors from the query or scanning path unchanged.
7. Run `gofmt -s -w .` and `go vet ./...` to verify formatting and static analysis.

## 5. Code Samples and Technical Details
```go
const pageSize = 50

func (r *TransactionRepository) Index(page int) ([]domain.Transaction, error) {
    ctx := context.Background()
    offset := page * pageSize
    rows, err := r.Pool.Query(ctx, `SELECT memo, amount, date, category, reconciled, line_item, line_item_balance, line_item_id, account_id, location_id, id
        FROM checkbook_transactions
        ORDER BY reconciled, date DESC
        LIMIT $1 OFFSET $2`, pageSize, offset)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var txs []domain.Transaction
    for rows.Next() {
        var t domain.Transaction
        var dt time.Time
        var rec bool
        if err := rows.Scan(&t.Memo, &t.Amount, &dt, &t.Category, &rec, &t.LineItem, &t.LineItemBalance, &t.LineItemID, &t.AccountID, &t.LocationID, &t.ID); err != nil {
            return nil, err
        }
        t.Date = dt
        t.Reconciled = rec
        txs = append(txs, t)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }
    return txs, nil
}

func (r *TransactionRepository) GetAll() ([]domain.Transaction, error) {
    ctx := context.Background()
    rows, err := r.Pool.Query(ctx, `SELECT memo, amount, date, category, reconciled, line_item, line_item_balance, line_item_id, account_id, location_id, id
        FROM checkbook_transactions
        ORDER BY date DESC`)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var txs []domain.Transaction
    for rows.Next() {
        var t domain.Transaction
        var dt time.Time
        var rec bool
        if err := rows.Scan(&t.Memo, &t.Amount, &dt, &t.Category, &rec, &t.LineItem, &t.LineItemBalance, &t.LineItemID, &t.AccountID, &t.LocationID, &t.ID); err != nil {
            return nil, err
        }
        t.Date = dt
        t.Reconciled = rec
        txs = append(txs, t)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }
    return txs, nil
}
```
*The query column order matches the struct fields to avoid mismatches.*

## 6. Error Handling and Edge Cases
- If `page` is negative, treat it as `0` (the calculation `offset := page * pageSize` will still work, but we can guard: `if page < 0 { page = 0 }`).
- Database errors (connection loss, syntax errors) are returned unchanged; the caller (handler) will translate them to a 500 response.
- Scanning errors (e.g., unexpected NULL) will also be returned. All columns are non‑nullable in the current schema; if a column can be NULL in the future, consider using `sql.Null*` types, but that is out of scope for the stub implementation.

## 7. Testing Requirements
- **Unit tests** for the repository are not required now because the repository talks to a real DB. However, the existing handler test (`transactions_test.go`) already verifies the handler logic using a mock repo.
- Ensure compilation passes with `go test ./...` (no tests for the repository, but the package must build).
- Add a **build‑only** test that creates a temporary in‑memory PostgreSQL instance is optional and not required for this task.

## 8. Acceptance Criteria
- `go build ./...` succeeds with no compilation errors.
- `go vet ./...` reports no issues.
- `gofmt -s -w .` has been run; `git diff` shows no formatting changes.
- `Index(page int)` returns a slice of `domain.Transaction` ordered by `reconciled, date DESC` with a page size of 50 and correct offset.
- `GetAll()` returns all transactions ordered by `date DESC`.
- Both methods correctly map the DB columns to the struct fields, including converting the `date` column to `time.Time` and the `reconciled` column to `bool`.
- No runtime panics occur when the methods are invoked with a valid `*pgxpool.Pool`.

## 9. Outstanding Questions and Assumptions
1. **Column types** – The spec assumes the `date` column is a PostgreSQL `TIMESTAMP` (or a type that can be scanned directly into `time.Time`). If it is stored as a string, the scan will need conversion; the implementing agent should verify the actual schema at runtime.
2. **Pagination size** – The Scala reference uses a page size of 50; this is carried over here. If the application later requires a different size, the constant can be adjusted.
3. **Context handling** – The repository uses `context.Background()`. If the wider codebase later introduces request‑scoped contexts, the signature may be expanded, but that is outside the current task.
4. **Nullability** – All selected columns are treated as NOT NULL. If the database contains nullable fields, the implementation would need `sql.Null*` handling.
5. **Error messages** – The repository propagates raw errors; higher layers are responsible for user‑friendly messages.

---
*Specification prepared for hand‑off to the implementation agent.*