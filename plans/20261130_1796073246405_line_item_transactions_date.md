# Implementation Specification: Line Item Transactions Date

## 1. Objective
Fix the runtime error that occurs when fetching line‑item transactions (and pay‑day deposits) because the database returns the `date` column as a VARCHAR. The code currently attempts to scan directly into a `time.Time` field, which fails with:

```
can't scan varchar (OID 1043) in text format into *time.Time
```
The fix must parse the string representation of the date using the existing `parseDate` helper (which handles RFC3339 and `2006-01-02` layouts) and assign the resulting `time.Time` to the domain structs.

## 2. Existing Architecture and Relevant Code
- **Domain structs** (`internal/domain/transaction.go`, `internal/domain/pay_day_deposit.go`) define `Date time.Time`.
- **Transaction repository** (`internal/db/transaction_repo.go`) already implements robust date parsing via the unexported `parseDate` function and uses it for all queries.
- **Line‑item repository** (`internal/db/line_item_repository.go`) contains two methods that directly scan the `date` column into a `time.Time` field:
  - `GetTransactions` (lines 73‑80 and 103‑108)
  - `GetPayDayDeposits` (lines 133‑136)
- The `parseDate` function is in the same `db` package, so it can be called directly from `line_item_repository.go`.
- Existing tests (`cmd/handlers/line_items_test.go`) mock the repository and do not depend on the date parsing implementation.

## 3. Required Changes
### 3.1 Files to Modify
| File | Reason | Change Summary |
|------|--------|----------------|
| `internal/db/line_item_repository.go` | Direct scan of VARCHAR date causes panic. | Replace direct `time.Time` scans with string variables, parse using `parseDate`, and assign to the struct fields. |

### 3.2 Files to Create
*None* – all required functionality exists; no new files are needed.

## 4. Implementation Plan
1. **Update imports** (if needed) – ensure `time` is imported for the `parseDate` return type (already imported via other files; the file currently imports `context`, `database/sql`, `github.com/jackc/pgx/v5/pgxpool`, and the domain package – no new imports required).
2. **Modify `GetTransactions`**:
   - Change the `rows.Scan` call to read the date column into a `string` variable `dateStr` instead of `&tx.Date`.
   - After scanning, call `dt, err := parseDate(dateStr)`. Propagate any error.
   - Assign `tx.Date = dt` before appending to the slice.
   - Apply the same change to the fallback query block (lines 104‑108).
3. **Modify `GetPayDayDeposits`**:
   - Change the `rows.Scan` to read the date column into a `string` variable `dateStr`.
   - Parse with `dt, err := parseDate(dateStr)` and assign `d.Date = dt`.
   - Propagate parsing errors similarly.
4. **Error handling**: If `parseDate` returns an error, wrap it with context (e.g., `fmt.Errorf("parse date %q: %w", dateStr, err)`) and return.
5. **Run `go vet` and `go test ./...`** to ensure no compilation errors.
6. **Run `gofmt -s -w .`** to keep formatting consistent.

## 5. Code Samples and Technical Details
```go
// Inside GetTransactions, replace the Scan call:
var tx domain.Transaction
var dateStr string
if err := rows.Scan(&tx.ID, &dateStr, &tx.Memo, &tx.Amount, &tx.Category,
    &tx.LineItemID, &tx.LineItem, &tx.LineItemBalance, &tx.Reconciled, &tx.AccountID, &tx.LocationID); err != nil {
    return nil, err
}
// Parse date string
dt, err := parseDate(dateStr)
if err != nil {
    return nil, fmt.Errorf("parse date %q: %w", dateStr, err)
}
tx.Date = dt
```
Apply the same pattern to the fallback query and to `GetPayDayDeposits` (where a `domain.PayDayDeposit` is built).

## 6. Error Handling and Edge Cases
- **Invalid date format**: Propagate the parsing error up the call stack; the HTTP handler will surface it as a 500 with a clear log message.
- **NULL dates**: If the column can be NULL, scan into `sql.NullString` first, check `Valid`, and only parse when present. (Current schema appears to require a date, but handling NULL adds robustness.)
- **Performance**: Parsing is cheap relative to DB I/O; no additional caching needed.

## 7. Testing Requirements
- **Unit tests**: No changes needed to existing mocks, but add a new test in `internal/db/line_item_repository_test.go` (or similar) that:
  1. Sets up an in‑memory PostgreSQL (or uses the existing test DB) with a `checkbook_transactions` row where `date` is stored as a VARCHAR (`'2023-01-15'`).
  2. Calls `GetTransactions` and asserts that the returned `Transaction.Date` equals the expected `time.Time` parsed value.
- **Integration tests**: Ensure existing handler tests (`cmd/handlers/line_items_test.go`) still pass – they use mocks, so unaffected.
- **Edge case test**: Verify that an unparsable date string results in an error returned from `GetTransactions`.
- Run `go test ./...` after implementation to confirm all tests pass.

## 8. Acceptance Criteria
- [ ] `GetTransactions` no longer panics when the `date` column is a VARCHAR; it returns correctly parsed `time.Time` values.
- [ ] `GetPayDayDeposits` similarly parses dates without error.
- [ ] All existing unit and handler tests pass.
- [ ] New tests for date parsing pass.
- [ ] `go vet ./...` reports no issues.
- [ ] Code is formatted with `gofmt`.

## 9. Outstanding Questions and Assumptions
- **NULL dates**: The current schema appears to always provide a date. If NULL dates are possible, the implementation will need to handle `sql.NullString`. This is noted as a possible enhancement but not required for the current bug.
- **Database migration**: No migration changes are required; the fix works with the existing column type.
- **Timezone handling**: `parseDate` treats RFC3339 timestamps with timezone and plain `YYYY‑MM‑DD` as local time. This matches existing transaction handling.

---
*Prepared for the implementing LLM coding agent.*