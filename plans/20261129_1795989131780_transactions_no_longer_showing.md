# Implementation Specification: Transactions No Longer Showing

## 1. Objective

Fix the broken **/transactions** endpoint.  Currently the handler `TransactionsIndex` calls `transactionRepo.Index(page)` which always returns an empty slice, resulting in no transactions being displayed.  The goal is to implement a proper data‑access method that queries the PostgreSQL `checkbook_transactions` table, supports pagination, and returns the data needed by the view.

## 2. Existing Architecture and Relevant Code

| Component | Path | Summary |
|-----------|------|---------|
| HTTP handler | `cmd/handlers/transactions.go` | Parses `page` query param, calls `transactionRepo.Index(page)`, renders the `transactions` template. |
| Repository interface (used by handler) | `cmd/handlers/transactions.go` (line 15‑18) | `Index(page int) ([]domain.Transaction, error)` |
| Transaction domain model | `internal/domain/transaction.go` | Struct with fields `ID`, `Date`, `Memo`, `Amount`, `Category`, `LineItemID`, `LineItem`, `LineItemBalance`, `Reconciled`, `AccountID`, `LocationID`. |
| Transaction repository (stub) | `internal/db/transaction_repo.go` | Currently returns an empty slice and contains a TODO comment. |
| Line‑item repository – reference implementation | `internal/db/line_item_repository.go` | Provides a concrete example of querying `checkbook_transactions` for a single line‑item with pagination (`LIMIT 100 OFFSET $2`). |
| Main program wiring | `cmd/main.go` | Instantiates `db.NewTransactionRepository(pool)` and passes it to `handlers.InitTransactions`. |
| Tests for handler | `cmd/handlers/transactions_test.go` | Uses a mock repository; verifies that the handler renders a transaction and the correct next‑page link. |

The rest of the application (account handling, migrations, template rendering) follows the same pattern and already works.

## 3. Required Changes

### 3.1 Files to Modify

1. **`internal/db/transaction_repo.go`**
   - Add the missing imports (`context`).
   - Replace the stub implementation of `Index(page int)` with a real query:
     * Use `context.Background()` (or a passed‑in context if you prefer) for the query.
     * Compute `offset := page * 100`.
     * Query the table `checkbook_transactions` selecting all columns that map to `domain.Transaction`.
     * Order by `reconciled` (ascending) then `date DESC` – the same ordering used elsewhere.
     * Apply `LIMIT 100 OFFSET $1`.
   - Scan each row into a `domain.Transaction` value and append to a slice.
   - Return the slice and any error.
   - Update the comment above the method to reflect the new behaviour (pagination now works).

### 3.2 Files to Create

*None.* No new files are required; the existing repository stub is sufficient once correctly implemented.

## 4. Implementation Plan

1. **Open `internal/db/transaction_repo.go`.**
2. Add `import "context"` alongside the existing imports.
3. Rewrite the `Index` method:
   - Compute `offset := page * 100`.
   - Define the SQL query string (multi‑line constant) similar to the line‑item repo:
     ```go
     const query = `
     SELECT id, date, memo, amount, category, line_item_id, line_item,
            line_item_balance, reconciled, account_id, location_id
       FROM checkbook_transactions
      ORDER BY reconciled, date DESC
      LIMIT 100 OFFSET $1`
     ```
   - Execute with `r.Pool.Query(context.Background(), query, offset)`.
   - Iterate over rows, scanning into a `domain.Transaction` struct (fields match column order).
   - Append each transaction to a slice.
   - After the loop, check `rows.Err()` and return the slice.
4. Ensure the method returns `([]domain.Transaction, error)` as required.
5. Run `go vet ./...` and `go test ./...` to verify compilation (the existing tests use a mock repo, so they will still pass). No existing test touches this method, but compilation must succeed.
6. Run `gofmt -s -w .` to satisfy the repository’s formatting policy.

## 5. Code Samples and Technical Details

```go
package db

import (
    "context"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type TransactionRepository struct {
    Pool *pgxpool.Pool
}

func NewTransactionRepository(pool *pgxpool.Pool) *TransactionRepository {
    return &TransactionRepository{Pool: pool}
}

// Index returns a slice of transactions for the given page.
// Pagination uses a fixed page size of 100 rows. Page 0 returns the first 100 rows.
func (r *TransactionRepository) Index(page int) ([]domain.Transaction, error) {
    const query = `
    SELECT id, date, memo, amount, category, line_item_id, line_item,
           line_item_balance, reconciled, account_id, location_id
      FROM checkbook_transactions
     ORDER BY reconciled, date DESC
     LIMIT 100 OFFSET $1`

    offset := page * 100
    rows, err := r.Pool.Query(context.Background(), query, offset)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var txs []domain.Transaction
    for rows.Next() {
        var tx domain.Transaction
        if err := rows.Scan(&tx.ID, &tx.Date, &tx.Memo, &tx.Amount, &tx.Category,
            &tx.LineItemID, &tx.LineItem, &tx.LineItemBalance, &tx.Reconciled,
            &tx.AccountID, &tx.LocationID);
            err != nil {
            return nil, err
        }
        txs = append(txs, tx)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }
    return txs, nil
}
```

*Notes*
- The query mirrors the one used in `LineItemRepository.GetTransactions` but without the `WHERE line_item_id = $1` clause.
- Using `context.Background()` is acceptable because the repository method signature does not expose a context; all other repository methods follow the same pattern.
- The page size (100) matches the existing line‑item implementation, keeping UI pagination consistent.

## 6. Error Handling and Edge Cases

- **Database errors** – Propagate any error from `Query` or `Scan` directly; the handler will translate a non‑nil error into a 500 response.
- **Invalid page numbers** – The handler already defaults to page 0 for missing/invalid values, so the repository can safely assume `page >= 0`.
- **Empty result set** – Returning an empty slice is fine; the UI will render an empty list with a next link (the link still increments the page number, which is acceptable).
- **Future schema changes** – If column names/types diverge, the compile will fail, prompting a migration of the query.

## 7. Testing Requirements

1. **Unit test for the repository** (optional but recommended):
   - Use a test PostgreSQL instance (or a mock `pgxpool.Pool`) to verify that `Index` returns the expected number of rows and respects pagination.
   - Since the project currently has no DB‑integration tests, adding one is optional; the primary compile‑time check is sufficient.
2. **Existing handler test** (`transactions_test.go`) already validates that the handler correctly renders a transaction and the next‑page link. No changes needed.
3. **Run the full test suite** after implementation:
   ```bash
   go test ./...
   ```
   Ensure it passes with the new code.

## 8. Acceptance Criteria

- [ ] `internal/db/transaction_repo.go` compiles and the `Index` method contains a real SQL query with pagination.
- [ ] `go vet ./...` reports no issues.
- [ ] `gofmt -s -w .` has been run; the file is properly formatted.
- [ ] Running `go test ./...` passes all existing tests.
- [ ] When the application is started and a request is made to `/transactions?page=0`, the page displays transaction rows from the database (assuming the DB contains data). The “next” link points to `/transactions?page=1`.
- [ ] No other files are modified or added.

## 9. Outstanding Questions and Assumptions

- **Assumption:** The PostgreSQL schema contains a table `checkbook_transactions` with columns matching the `domain.Transaction` struct exactly (as used by the line‑item repository). If the schema differs, the query will need adjustments.
- **Assumption:** A page size of 100 is acceptable for the UI; this matches the existing line‑item pagination.
- **Question:** Should the repository expose a context parameter in the future? The current signature matches the handler’s expectations, so we keep it unchanged for now.
- **Question:** Are there any additional filters (e.g., by account) required for the `/transactions` endpoint? No such filters are present in the handler, so we implement a simple list.

---
*Prepared for the implementing LLM coding agent.*