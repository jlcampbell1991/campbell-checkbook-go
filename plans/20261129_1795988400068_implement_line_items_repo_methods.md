# Implementation Specification: Implement Line Items Repo Methods

## 1. Objective
Create a full, production‑ready implementation of the `LineItemRepository` methods in the Go codebase. The repository must query the PostgreSQL schema to return line‑item details, associated transactions, and pay‑day deposits, matching the behaviour of the reference Scala implementation.

## 2. Existing Architecture and Relevant Code
- **Repository root:** `/home/jcampbell/go/campbell-steward/repositories/campbell-checkbook-go`
- **Domain structs** (used by the repository):
  - `internal/domain/lineitem.go` – defines `LineItem` with fields `ID, Name, Balance *float64, Budget *float64, Active bool, AccountID string`.
  - `internal/domain/transaction.go` – defines `Transaction` with fields `ID, Date, Memo, Amount, Category, LineItemID, LineItem, LineItemBalance, Reconciled, AccountID, LocationID`.
  - `internal/domain/pay_day_deposit.go` – defines `PayDayDeposit` with fields `ID, LineItemID, Amount, Date`.
- **Database connection** is provided via a `*pgxpool.Pool` injected into repository structs.
- **Pattern for DB queries** can be seen in `internal/db/account_repo.go`: it uses `r.Pool.Query`/`QueryRow`, scans into `sql.NullFloat64` for nullable numeric columns, and builds domain objects manually.
- **Handlers** (`cmd/handlers/line_items.go`) call three repository methods:
  - `Show(ctx, id)`
  - `GetTransactions(ctx, id, page)`
  - `GetPayDayDeposits(ctx, id)`
- **Scala reference** (see task description) provides exact SQL used by the original implementation.

## 3. Required Changes
### 3.1 Files to Modify
| File | Change | Reason |
|------|--------|--------|
| `internal/db/line_item_repository.go` | Implement `Show`, `GetTransactions`, and `GetPayDayDeposits` with real SQL queries, proper scanning, and error handling. | Currently they are stubs returning empty data, preventing the UI from showing any line‑item information. |

### 3.2 Files to Create
*None.* All required functionality fits within the existing file.

## 4. Implementation Plan
1. **Add imports**: `database/sql` for `sql.NullFloat64` and `time` if needed for scanning timestamps.
2. **Implement `Show`**:
   - Use `QueryRow` with the Scala `show` query (select name, budget sub‑query, balance, active, account_id, id).
   - Scan into local variables (`string`, `sql.NullFloat64` for `budget` and `balance`, `bool`).
   - Populate a `domain.LineItem` instance, converting nullable values to pointers when `Valid`.
   - Return the populated struct or the error from `Scan`.
3. **Implement `GetTransactions`**:
   - Build the query: `SELECT id, date, memo, amount, category, line_item_id, line_item, line_item_balance, reconciled, account_id, location_id FROM checkbook_transactions WHERE line_item_id = $1 ORDER BY reconciled, date DESC LIMIT 100 OFFSET $2` where `$2` is `page*100`.
   - Execute with `r.Pool.Query`.
   - Iterate rows, scanning each column into a `domain.Transaction` (using appropriate Go types; `date` scans into `time.Time`).
   - Append each transaction to a slice and return the slice.
4. **Implement `GetPayDayDeposits`**:
   - Query: `SELECT id, line_item_id, amount, date FROM checkbook_pay_day_deposits WHERE line_item_id = $1 ORDER BY date DESC`.
   - Scan rows into `domain.PayDayDeposit` structs and return the slice.
5. **Error handling**:
   - Propagate any query or scanning errors directly to the caller.
   - Ensure `rows.Close()` is deferred after successful query execution.
6. **Formatting & linting**:
   - Run `gofmt -s -w .` after changes.
   - Run `go vet ./...` and `go test ./...` (no tests exist yet, but the command must succeed).

## 5. Code Samples and Technical Details
```go
// internal/db/line_item_repository.go (excerpt)
import (
    "context"
    "database/sql"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

func (r *LineItemRepository) Show(ctx context.Context, id string) (domain.LineItem, error) {
    const query = `
        SELECT items.name,
               (SELECT SUM(deps.amount)
                  FROM checkbook_pay_day_deposits deps
                  LEFT JOIN checkbook_pay_days pd ON deps.pay_day_id = pd.id
                 WHERE deps.line_item_id = items.id AND pd.active = true) AS budget,
               items.balance,
               items.active,
               items.account_id,
               items.id
          FROM checkbook_line_items items
         WHERE items.id = $1`
    row := r.Pool.QueryRow(ctx, query, id)
    var li domain.LineItem
    var bal sql.NullFloat64
    var bud sql.NullFloat64
    var name, acctID, itemID string
    var active bool
    if err := row.Scan(&name, &bud, &bal, &active, &acctID, &itemID); err != nil {
        return domain.LineItem{}, err
    }
    li.ID = itemID
    li.Name = name
    li.AccountID = acctID
    li.Active = active
    if bal.Valid {
        li.Balance = &bal.Float64
    }
    if bud.Valid {
        li.Budget = &bud.Float64
    }
    return li, nil
}

func (r *LineItemRepository) GetTransactions(ctx context.Context, lineItemID string, page int) ([]domain.Transaction, error) {
    const query = `
        SELECT id, date, memo, amount, category, line_item_id, line_item, line_item_balance, reconciled, account_id, location_id
          FROM checkbook_transactions
         WHERE line_item_id = $1
         ORDER BY reconciled, date DESC
         LIMIT 100 OFFSET $2`
    rows, err := r.Pool.Query(ctx, query, lineItemID, page*100)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var txs []domain.Transaction
    for rows.Next() {
        var tx domain.Transaction
        if err := rows.Scan(&tx.ID, &tx.Date, &tx.Memo, &tx.Amount, &tx.Category,
            &tx.LineItemID, &tx.LineItem, &tx.LineItemBalance, &tx.Reconciled, &tx.AccountID, &tx.LocationID); err != nil {
            return nil, err
        }
        txs = append(txs, tx)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }
    return txs, nil
}

func (r *LineItemRepository) GetPayDayDeposits(ctx context.Context, lineItemID string) ([]domain.PayDayDeposit, error) {
    const query = `
        SELECT id, line_item_id, amount, date
          FROM checkbook_pay_day_deposits
         WHERE line_item_id = $1
         ORDER BY date DESC`
    rows, err := r.Pool.Query(ctx, query, lineItemID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var deps []domain.PayDayDeposit
    for rows.Next() {
        var d domain.PayDayDeposit
        if err := rows.Scan(&d.ID, &d.LineItemID, &d.Amount, &d.Date); err != nil {
            return nil, err
        }
        deps = append(deps, d)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }
    return deps, nil
}
```

## 6. Error Handling and Edge Cases
- **No row found** in `Show` – the `QueryRow` will return `pgx.ErrNoRows`; propagate this error so the handler can return HTTP 404.
- **Empty result sets** for transactions or deposits – return an empty slice (`[]domain.Transaction{}`) without error.
- **Invalid page numbers** – the handler already defaults to `0`. The repository simply multiplies by `100`; negative pages will produce a negative offset, which PostgreSQL rejects. We rely on the handler to pass non‑negative values.
- **SQL errors** (e.g., malformed query, connection loss) are returned directly.

## 7. Testing Requirements
1. **Unit tests** for each method using a real or in‑memory PostgreSQL instance (e.g., `github.com/jackc/pgx/v5/stdlib` with `testcontainers`).
   - Insert a temporary line‑item, a few transactions, and a few pay‑day deposits.
   - Verify that `Show` returns the correct fields, including `Budget` (sum of related deposits where the pay‑day is active).
   - Verify pagination logic in `GetTransactions` (page 0 returns first 100, page 1 returns next 100, etc.).
   - Verify `GetPayDayDeposits` returns all deposits for the line‑item ordered by date.
2. **Integration test** that runs the full HTTP handler (`/line-items/{id}`) and checks the rendered HTML contains the line‑item name and a transaction list.
3. Ensure tests clean up any created rows to keep the database pristine.
4. Add the test files under `internal/db/line_item_repository_test.go`.

## 8. Acceptance Criteria
- [ ] `Show` returns a fully populated `domain.LineItem` (including optional `Balance` and `Budget`) when a matching record exists.
- [ ] `Show` returns `pgx.ErrNoRows` (or equivalent) when the ID does not exist.
- [ ] `GetTransactions` returns a slice of `domain.Transaction` ordered by `reconciled` then `date DESC`, limited to 100 per page.
- [ ] `GetPayDayDeposits` returns a slice of `domain.PayDayDeposit` ordered by `date DESC`.
- [ ] All three methods use proper context propagation and close rows/statement resources.
- [ ] Code passes `gofmt -s -w .`, `go vet ./...`, and `go test ./...` without failures.
- [ ] New unit/integration tests cover the happy path and at least one error scenario for each method.

## 9. Outstanding Questions and Assumptions
- **Assumption:** The database schema already contains the tables `checkbook_line_items`, `checkbook_transactions`, and `checkbook_pay_day_deposits` with column names matching the structs. If the schema differs, the queries will need adjustment.
- **Assumption:** `pay_day` activity (`pd.active`) is represented in a table `checkbook_pay_days` which is joined in the budget sub‑query; the repository does not need to query that table directly beyond the sub‑query.
- **Question:** Do we need to implement the “initialize” migration for line items? Currently the task only mentions repository methods, so migrations are out of scope.
- **Question:** Should `GetPayDayDeposits` filter by active pay‑days (as the budget sub‑query does)? The Scala code does not filter; we follow the same behaviour.

---
*Prepared for a downstream LLM coding agent.*