# Implementation Specification: Implement Transactions Repo Methods

## 1. Objective
Create a fully‑functional persistence layer for transactions. Move the stubbed CRUD methods from `internal/db/transaction_repo_stub.go` into `internal/db/transaction_repo.go` and implement them using PostgreSQL via the existing `pgxpool.Pool`. The repository must support creating, reading, updating, and deleting a single transaction, in addition to the already‑implemented pagination (`Index`) and full‑list (`GetAll`).

## 2. Existing Architecture and Relevant Code
| Component | Path | Role |
|-----------|------|------|
| Domain model | `internal/domain/transaction.go` | Defines `domain.Transaction` used throughout the code base. |
| Repository interface (implicit) | `cmd/handlers/transactions.go` | Currently only calls `Index`; future handlers will expect `Create`, `Show`, `Update`, `Delete`. |
| Existing repository pattern | `internal/db/account_repo.go` | Fully‑implemented example showing how to query with a `context.Context`, handle nullable columns, and aggregate related data. |
| Database connection | `internal/db/db.go` (creates a shared `*pgxpool.Pool`). |
| Stub repository | `internal/db/transaction_repo_stub.go` | Provides placeholder signatures that need to be moved and implemented. |
| Real repository (partial) | `internal/db/transaction_repo.go` | Already implements `Index` and `GetAll`; contains a malformed struct definition that must be fixed. |

The `checkbook_transactions` table schema (mirrored from the Scala reference) includes the following columns:
```sql
memo VARCHAR,
amount NUMERIC(9,2),
date VARCHAR,            -- stored as an ISO‑8601 string
category VARCHAR,
reconciled BOOLEAN,
line_item VARCHAR,
line_item_balance NUMERIC(9,2),
line_item_id VARCHAR,
account_id VARCHAR,
location_id VARCHAR,
id VARCHAR PRIMARY KEY,
created_at VARCHAR,
updated_at VARCHAR,
transfer_id VARCHAR
```
All columns are currently non‑nullable in the application logic.

## 3. Required Changes
### 3.1 Files to Modify
| File | Change | Reason |
|------|--------|--------|
| `internal/db/transaction_repo.go` | • Fix malformed `TransactionRepository` struct (remove stray duplicate field).<br>• Add missing imports: `context`, `fmt`, `time`, and the UUID package (`github.com/google/uuid`).<br>• Implement the following methods with proper SQL and error handling:<br>  - `Create(ctx context.Context, tx domain.Transaction) (string, error)` – insert a new row, generate a UUID for `id`, set `created_at`/`updated_at` to the current timestamp, return the generated ID.<br>  - `Show(ctx context.Context, id string) (domain.Transaction, error)` – fetch a single transaction by primary key and map all columns to a `domain.Transaction` (parse the `date` string to `time.Time`).<br>  - `Update(ctx context.Context, tx domain.Transaction) error` – update all mutable columns (`memo`, `amount`, `date`, `category`, `reconciled`, `line_item`, `line_item_balance`, `line_item_id`, `account_id`, `location_id`, `updated_at`) for the given `tx.ID`.
>  - `Delete(ctx context.Context, id string) error` – delete the row with the supplied `id`.
> • Ensure each method uses `r.Pool.Exec`/`QueryRow` with `$1`‑style placeholders, returns any database error unchanged, and closes rows where applicable.<br>• Keep the existing `Index` and `GetAll` implementations unchanged (they already conform to the required behaviour). | Provides the full CRUD API required by the rest of the application and removes the placeholder stub file.
| `internal/db/transaction_repo_stub.go` | Delete the file (or leave it empty) because its responsibilities are now in `transaction_repo.go`. | Prevents duplicate definitions and dead code.

### 3.2 Files to Create
None.

## 4. Implementation Plan
1. Open `internal/db/transaction_repo.go`.
2. Remove the stray `Pool *pgxpool.Pool` line after the struct definition so the struct is:
   ```go
   type TransactionRepository struct {
       Pool *pgxpool.Pool
   }
   ```
3. Add the required imports at the top of the file:
   ```go
   import (
       "context"
       "fmt"
       "time"

       "github.com/google/uuid"
       "github.com/jackc/pgx/v5/pgxpool"
       "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
   )
   ```
4. Implement **Create**:
   * Generate `id := uuid.New().String()`.
   * `now := time.Now().Format(time.RFC3339)`.
   * Execute an `INSERT ... VALUES ($1,$2,...,$13)` with the fields from `tx` and the generated timestamps.
   * Return `id` on success.
5. Implement **Show**:
   * Query the row with `SELECT memo, amount, date, category, reconciled, line_item, line_item_balance, line_item_id, account_id, location_id, id FROM checkbook_transactions WHERE id=$1`.
   * Scan into temporary variables, convert `date` string to `time.Time` using the existing `parseDate` helper, and populate a `domain.Transaction`.
6. Implement **Update**:
   * `now := time.Now().Format(time.RFC3339)`.
   * Execute an `UPDATE checkbook_transactions SET memo=$1, amount=$2, date=$3, category=$4, reconciled=$5, line_item=$6, line_item_balance=$7, line_item_id=$8, account_id=$9, location_id=$10, updated_at=$11 WHERE id=$12`.
   * Return any error.
7. Implement **Delete**:
   * `DELETE FROM checkbook_transactions WHERE id=$1` using `Exec`.
8. Delete (or clear) `internal/db/transaction_repo_stub.go`.
9. Run `gofmt -s -w .` and `go vet ./...`.
10. Run `go test ./...` to ensure the repository builds (no tests for it, but the whole package must compile).

## 5. Code Samples and Technical Details
```go
// internal/db/transaction_repo.go (excerpt)

func (r *TransactionRepository) Create(ctx context.Context, tx domain.Transaction) (string, error) {
    id := uuid.New().String()
    now := time.Now().Format(time.RFC3339)
    _, err := r.Pool.Exec(ctx, `INSERT INTO checkbook_transactions 
        (memo, amount, date, category, reconciled, line_item, line_item_balance, line_item_id, account_id, location_id, id, created_at, updated_at)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
        tx.Memo, tx.Amount, tx.Date.Format(time.RFC3339), tx.Category, tx.Reconciled,
        tx.LineItem, tx.LineItemBalance, tx.LineItemID, tx.AccountID, tx.LocationID,
        id, now, now)
    if err != nil {
        return "", err
    }
    return id, nil
}

func (r *TransactionRepository) Show(ctx context.Context, id string) (domain.Transaction, error) {
    var (
        t   domain.Transaction
        d   string
        rec bool
    )
    row := r.Pool.QueryRow(ctx, `SELECT memo, amount, date, category, reconciled, line_item, line_item_balance, line_item_id, account_id, location_id, id FROM checkbook_transactions WHERE id=$1`, id)
    if err := row.Scan(&t.Memo, &t.Amount, &d, &t.Category, &rec, &t.LineItem, &t.LineItemBalance, &t.LineItemID, &t.AccountID, &t.LocationID, &t.ID); err != nil {
        return domain.Transaction{}, err
    }
    dt, err := parseDate(d)
    if err != nil {
        return domain.Transaction{}, fmt.Errorf("parse date %q: %w", d, err)
    }
    t.Date = dt
    t.Reconciled = rec
    return t, nil
}

func (r *TransactionRepository) Update(ctx context.Context, tx domain.Transaction) error {
    now := time.Now().Format(time.RFC3339)
    _, err := r.Pool.Exec(ctx, `UPDATE checkbook_transactions SET 
        memo=$1, amount=$2, date=$3, category=$4, reconciled=$5, line_item=$6, line_item_balance=$7, line_item_id=$8, account_id=$9, location_id=$10, updated_at=$11 
        WHERE id=$12`,
        tx.Memo, tx.Amount, tx.Date.Format(time.RFC3339), tx.Category, tx.Reconciled,
        tx.LineItem, tx.LineItemBalance, tx.LineItemID, tx.AccountID, tx.LocationID, now, tx.ID)
    return err
}

func (r *TransactionRepository) Delete(ctx context.Context, id string) error {
    _, err := r.Pool.Exec(ctx, `DELETE FROM checkbook_transactions WHERE id=$1`, id)
    return err
}
```
The above snippets illustrate the exact SQL, argument ordering, and error propagation strategy.

## 6. Error Handling and Edge Cases
* **Negative page numbers** – `Index` already normalises them; no change needed.
* **Date parsing** – `parseDate` first tries RFC3339, then a simple `2006-01-02` layout, matching the Scala implementation.
* **UUID generation** – Uses `github.com/google/uuid`; adding this dependency is safe and will be automatically fetched by `go mod tidy`.
* **Database errors** – All methods return the raw error; the calling HTTP handler will translate to a 500 response.
* **Nullable columns** – The current schema treats all selected columns as NOT NULL. If a column becomes nullable later, `sql.Null*` handling would be required – out of scope for this task.

## 7. Testing Requirements
* No new unit tests are required for the repository itself (it talks to a live DB). The existing handler tests use a mock repository and will continue to pass.
* Ensure the whole project builds: run `go test ./...` after the changes.
* Manually verify that the CRUD methods compile and can be called from a temporary script (optional, not part of automated tests).

## 8. Acceptance Criteria
- `go build ./...` succeeds with no compilation errors.
- `go vet ./...` reports no issues.
- `gofmt -s -w .` leaves the repository unchanged (no formatting diffs).
- `TransactionRepository.Create` inserts a row and returns a non‑empty UUID string.
- `TransactionRepository.Show` returns a fully populated `domain.Transaction` for an existing ID, with the `Date` field correctly parsed.
- `TransactionRepository.Update` modifies the matching row without error.
- `TransactionRepository.Delete` removes the row without error.
- Existing `Index` and `GetAll` continue to work as before.
- The stray duplicate `Pool` field is removed; the struct compiles.
- The stub file `transaction_repo_stub.go` is removed or empty.

## 9. Outstanding Questions and Assumptions
1. **Column `date` type** – Assumed it can be stored as an ISO‑8601 string; if the DB uses a native `timestamp` type, the `INSERT`/`UPDATE` will still accept the formatted string.
2. **UUID dependency** – Added `github.com/google/uuid`; no other part of the codebase currently depends on it, but adding the module is acceptable.
3. **Future handlers** – The specification only implements the four CRUD methods; any additional business‑logic methods (e.g., bulk update) are out of scope for this ticket.
4. **Transaction timestamps** – Both `created_at` and `updated_at` are set to the current time in RFC3339 format; this mirrors the Scala reference which stores timestamps as strings.

---
*Specification prepared for hand‑off to the implementation agent.*