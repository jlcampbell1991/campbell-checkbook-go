# Implementation Specification: Failed To Load Transactions for Account

## 1. Objective
Implement the missing transaction lookup functionality for an account. The current `AccountRepository.GetTransactions` and `AccountRepository.GetDislocated` methods are stubs that return a "not implemented" error, causing the `GET /accounts/{id}` endpoint to fail with a 500 error. The implementation must query the PostgreSQL `checkbook_transactions` table, return paginated results, and provide a list of "dislocated" transactions (those not linked to a line item).

## 2. Existing Architecture and Relevant Code
- **Router**: `cmd/handlers/accounts.go` registers the `/accounts/{id}` route and calls `repo.GetTransactions` and `repo.GetDislocated`.
- **Domain model**: `internal/domain/transaction.go` defines the `Transaction` struct used by the handlers and templates.
- **Repository interface**: `cmd/handlers/accounts.go` expects an `AccountRepository` implementing:
  ```go
  GetTransactions(ctx context.Context, id string, page int) ([]domain.Transaction, error)
  GetDislocated(ctx context.Context, id string) ([]domain.Transaction, error)
  ```
- **Current stub**: `internal/db/account_repo.go` returns `fmt.Errorf("not implemented")` for both methods.
- **Similar implementation**: `internal/db/line_item_repository.go` already implements `GetTransactions` for a line‑item, including pagination, date parsing, and a fallback query when `line_item_id` is NULL.
- **Tests**: `cmd/handlers/accounts_test.go` uses a mock repository that returns sample transactions and dislocated transactions. The real implementation must satisfy the same expectations.

## 3. Required Changes
### 3.1 Files to Modify
- **`internal/db/account_repo.go`**
  - Replace the stub implementations of `GetTransactions` and `GetDislocated` with concrete PostgreSQL queries.
  - Add pagination (page size 100, offset = page * pageSize) and ensure negative page numbers are normalized to 0.
  - Parse the `date` column using RFC3339 first, falling back to `2006-01-02` layout, mirroring the logic in `TransactionRepository`.
  - Return a slice of `domain.Transaction` with all fields populated.
  - For `GetDislocated`, query transactions where `line_item_id IS NULL OR line_item IS NULL` for the given account.
  - Add the `time` import to the file.

### 3.2 Files to Create
*None.* All required functionality can be added to the existing `account_repo.go` file.

## 4. Implementation Plan
1. **Add import**: include `"time"` in the import block of `account_repo.go`.
2. **Implement `GetTransactions`**:
   - Validate/normalize `page`.
   - Define `const pageSize = 100` and compute `offset`.
   - Prepare SQL query selecting all transaction columns where `account_id = $1` ordered by `reconciled, date DESC` with `LIMIT $2 OFFSET $3`.
   - Execute the query via `r.Pool.Query`.
   - Iterate over rows, scanning into a temporary `domain.Transaction` and a `dateStr` string.
   - Parse the date string using `time.Parse(time.RFC3339, ...)` and fallback to `"2006-01-02"`. Return an error if parsing fails.
   - Append each transaction to a slice.
   - Return the slice or any query/scan errors.
3. **Implement `GetDislocated`**:
   - Use a similar query but add `AND (line_item_id IS NULL OR line_item IS NULL)` to filter unlinked transactions.
   - No pagination is required (return all dislocated rows).
   - Scan and parse rows exactly as in `GetTransactions`.
4. **Run `go vet` and `go test ./...`** to ensure no regressions.
5. **Run `gofmt -s -w .`** (automatically enforced by the repository's workflow).

## 5. Code Samples and Technical Details
```go
// GetTransactions returns a slice of transactions for the given account and page.
func (r *AccountRepository) GetTransactions(ctx context.Context, id string, page int) ([]domain.Transaction, error) {
    if page < 0 {
        page = 0
    }
    const pageSize = 100
    offset := page * pageSize
    query := `SELECT id, date, memo, amount, category, line_item_id, line_item,
        line_item_balance, reconciled, account_id, location_id
        FROM checkbook_transactions
        WHERE account_id = $1
        ORDER BY reconciled, date DESC
        LIMIT $2 OFFSET $3`
    rows, err := r.Pool.Query(ctx, query, id, pageSize, offset)
    if err != nil { return nil, err }
    defer rows.Close()

    var txs []domain.Transaction
    for rows.Next() {
        var tx domain.Transaction
        var dateStr string
        if err := rows.Scan(&tx.ID, &dateStr, &tx.Memo, &tx.Amount, &tx.Category,
            &tx.LineItemID, &tx.LineItem, &tx.LineItemBalance, &tx.Reconciled, &tx.AccountID, &tx.LocationID); err != nil {
            return nil, err
        }
        // Date parsing (RFC3339 → fallback "2006-01-02")
        if dt, err := time.Parse(time.RFC3339, dateStr); err == nil {
            tx.Date = dt
        } else if dt, err := time.Parse("2006-01-02", dateStr); err == nil {
            tx.Date = dt
        } else {
            return nil, fmt.Errorf("parse date %q: %w", dateStr, err)
        }
        txs = append(txs, tx)
    }
    if err := rows.Err(); err != nil { return nil, err }
    return txs, nil
}

// GetDislocated returns transactions for the account that are not linked to any line item.
func (r *AccountRepository) GetDislocated(ctx context.Context, id string) ([]domain.Transaction, error) {
    query := `SELECT id, date, memo, amount, category, line_item_id, line_item,
        line_item_balance, reconciled, account_id, location_id
        FROM checkbook_transactions
        WHERE account_id = $1 AND (line_item_id IS NULL OR line_item IS NULL)`
    rows, err := r.Pool.Query(ctx, query, id)
    if err != nil { return nil, err }
    defer rows.Close()

    var txs []domain.Transaction
    for rows.Next() {
        var tx domain.Transaction
        var dateStr string
        if err := rows.Scan(&tx.ID, &dateStr, &tx.Memo, &tx.Amount, &tx.Category,
            &tx.LineItemID, &tx.LineItem, &tx.LineItemBalance, &tx.Reconciled, &tx.AccountID, &tx.LocationID); err != nil {
            return nil, err
        }
        if dt, err := time.Parse(time.RFC3339, dateStr); err == nil {
            tx.Date = dt
        } else if dt, err := time.Parse("2006-01-02", dateStr); err == nil {
            tx.Date = dt
        } else {
            return nil, fmt.Errorf("parse date %q: %w", dateStr, err)
        }
        txs = append(txs, tx)
    }
    if err := rows.Err(); err != nil { return nil, err }
    return txs, nil
}
```

## 6. Error Handling and Edge Cases
- Negative `page` values are coerced to `0`.
- All SQL errors are propagated to the caller; the handler logs them and returns a 500 response.
- Date parsing failures return a wrapped error with context, causing the request to fail with a 500 (consistent with existing handlers).
- If no transactions exist for the account, an empty slice is returned – the UI will display an empty table but still render the page correctly.
- `GetDislocated` returns an empty slice when no dislocated rows exist.

## 7. Testing Requirements
- **Unit tests**: No new tests are required because the existing `accounts_test.go` uses a mock repository. However, adding integration tests against a real DB would be beneficial (out of scope for this grooming).
- Ensure that the new methods compile and that existing tests (`go test ./...`) continue to pass.
- Verify that the `accounts.show` handler now returns HTTP 200 and includes transaction data (covered by the existing test).

## 8. Acceptance Criteria
- [ ] `AccountRepository.GetTransactions` returns a slice of `domain.Transaction` for the specified account and page without error.
- [ ] Pagination works (page 0 returns the first 100 rows, page 1 the next 100, etc.).
- [ ] `AccountRepository.GetDislocated` returns all transactions for the account where `line_item_id` or `line_item` is NULL.
- [ ] The `/accounts/{id}` endpoint no longer logs "not implemented" and returns HTTP 200 with transaction data visible in the rendered HTML.
- [ ] All existing unit tests pass (`go test ./...`).
- [ ] `go vet ./...` reports no issues.
- [ ] Code is formatted with `gofmt` (project conventions).

## 9. Outstanding Questions and Assumptions
- **Page size**: Chosen as 100 to match the existing line‑item pagination; if a different size is required, adjust `pageSize` accordingly.
- **Dislocated definition**: Assumed to be transactions lacking a linked line item (`line_item_id IS NULL OR line_item IS NULL`). If the production definition differs, the query may need refinement.
- **Database schema**: Assumed column names and table `checkbook_transactions` match the queries used elsewhere in the codebase.
- **Error messages**: The handler currently returns a generic "Unable to load transactions" on error; this behavior is retained.

---
*This specification is ready to be handed to an implementation agent.*