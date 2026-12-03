# Implementation Specification: Implement accounts Repo Show

## 1. Objective
Implement the `Show` method of `AccountRepository` in `internal/db/account_repo.go` so that the accounts handler can retrieve a single account (including its line items, balance, and budget) from the PostgreSQL database. The method must return a fully populated `domain.Account` or an appropriate error when the account does not exist.

## 2. Existing Architecture and Relevant Code
- **Handler**: `cmd/handlers/accounts.go` calls `repo.Show(ctx, id)` to obtain an `domain.Account` for the `/accounts/{id}` route.
- **Domain Model**: `internal/domain/account.go` defines `Account` with fields `ID`, `Name`, `Balance *float64`, `Budget *float64`, and `LineItems []LineItem`.
- **Repository Interface**: `cmd/handlers/accounts.go` declares `Show(ctx context.Context, id string) (domain.Account, error)`.
- **Current Stub**: `internal/db/account_repo.go` implements `Show` as a stub returning `fmt.Errorf("not implemented")`.
- **Index Implementation**: The `Index` method in the same file already contains the full query logic for retrieving all accounts together with their line items. This logic can be adapted for a single‑account lookup.
- **Database Helper**: `internal/db/db.go` provides the DB pool; the repository already has a `*pgxpool.Pool` field.
- **SQL Imports**: The file imports `database/sql` for `sql.NullFloat64` used elsewhere, so those imports are already present.

## 3. Required Changes
### 3.1 Files to Modify
| File | Change | Reason |
|------|--------|--------|
| `internal/db/account_repo.go` | Replace the stub implementation of `Show` with a concrete query that:
- Retrieves the account name, aggregated balance, aggregated budget, and ID for the given `id`.
- Retrieves the line items for that account (same query as in `Index`).
- Populates `domain.Account` fields (`ID`, `Name`, `Balance`, `Budget`, `LineItems`).
- Returns `fmt.Errorf("account not found")` (or a wrapped error) when the query yields no rows.
| | Add any necessary error handling, scanning of `sql.NullFloat64` values, and conversion of `NULL` to nil pointers. | Required for correct data mapping.

No other files need to be created or edited.

## 4. Implementation Plan
1. **Query Account Header**
   ```go
   row := r.Pool.QueryRow(ctx,
       "SELECT accounts.name, SUM(items.balance) AS balance, SUM(deps.amount) AS budget, accounts.id " +
           "FROM checkbook_accounts accounts " +
           "LEFT JOIN checkbook_line_items items ON (items.account_id = accounts.id AND items.active = true) " +
           "LEFT JOIN checkbook_pay_day_deposits deps ON (deps.line_item_id = items.id) " +
           "WHERE accounts.id = $1 GROUP BY accounts.name, accounts.id",
       id,
   )
   ```
   Scan into `name string`, `balance sql.NullFloat64`, `budget sql.NullFloat64`, `id string`.
2. **Handle Missing Row** – If `row.Scan` returns `pgx.ErrNoRows` (or `sql.ErrNoRows`), return an error like `fmt.Errorf("account %s not found", id)`.
3. **Query Line Items** – Re‑use the line‑item query from `Index` (lines 38‑62) with the same parameters, but keep the `id` variable from step 1.
4. **Populate `domain.Account`**
   ```go
   acct := domain.Account{ID: id, Name: name, LineItems: lineItems}
   if balance.Valid { acct.Balance = &balance.Float64 }
   if budget.Valid { acct.Budget = &budget.Float64 }
   ```
5. **Return** the populated `acct` and `nil` error.
6. **Import Check** – Ensure `database/sql` and `fmt` are already imported (they are). No new imports required.
7. **Testing** – The existing `TestAccountsShowHandler` uses a mock repository, so no changes to tests are required. However, the new implementation must compile and pass `go vet` and `go test ./...`.

## 5. Code Samples and Technical Details
```go
func (r *AccountRepository) Show(ctx context.Context, id string) (domain.Account, error) {
    // 1. Load the account aggregate data.
    var name string
    var bal, bud sql.NullFloat64
    var acctID string
    row := r.Pool.QueryRow(ctx,
        `SELECT accounts.name, SUM(items.balance) AS balance, SUM(deps.amount) AS budget, accounts.id
         FROM checkbook_accounts accounts
         LEFT JOIN checkbook_line_items items ON (items.account_id = accounts.id AND items.active = true)
         LEFT JOIN checkbook_pay_day_deposits deps ON (deps.line_item_id = items.id)
         WHERE accounts.id = $1
         GROUP BY accounts.name, accounts.id`, id)
    if err := row.Scan(&name, &bal, &bud, &acctID); err != nil {
        return domain.Account{}, fmt.Errorf("account %s not found: %w", id, err)
    }

    // 2. Load line items for this account.
    liRows, err := r.Pool.Query(ctx,
        `SELECT items.name, SUM(deps.amount) AS budget, items.balance, items.active, items.account_id, items.id
         FROM checkbook_line_items items
         LEFT JOIN checkbook_pay_day_deposits deps ON deps.line_item_id = items.id
         WHERE items.active = true AND items.account_id = $1
         GROUP BY items.name, items.balance, items.active, items.account_id, items.id
         ORDER BY items.name`, acctID)
    if err != nil {
        return domain.Account{}, err
    }
    defer liRows.Close()

    var lineItems []domain.LineItem
    for liRows.Next() {
        var li domain.LineItem
        var liBal sql.NullFloat64
        var liBud sql.NullFloat64
        var active bool
        if err := liRows.Scan(&li.Name, &liBud, &liBal, &active, &li.AccountID, &li.ID); err != nil {
            return domain.Account{}, err
        }
        if liBal.Valid {
            li.Balance = &liBal.Float64
        }
        if liBud.Valid {
            li.Budget = &liBud.Float64
        }
        li.Active = active
        lineItems = append(lineItems, li)
    }
    if err := liRows.Err(); err != nil {
        return domain.Account{}, err
    }

    // 3. Assemble the domain object.
    acct := domain.Account{ID: acctID, Name: name, LineItems: lineItems}
    if bal.Valid {
        acct.Balance = &bal.Float64
    }
    if bud.Valid {
        acct.Budget = &bud.Float64
    }
    return acct, nil
}
```
*The code follows the same style as the `Index` method, uses existing imports, and respects the project's gofmt conventions.*

## 6. Error Handling and Edge Cases
- **No account found** – Return a wrapped error (`fmt.Errorf`) so the handler can translate it to a 404 response (already done in the handler).
- **SQL NULL values** – Use `sql.NullFloat64` and only set pointer fields when `Valid`.
- **Database errors** – Propagate any query/scan errors unchanged; they will surface as 500 internal errors.
- **Empty line‑item list** – Return an empty slice; the template can handle it.

## 7. Testing Requirements
- No new unit tests are required because the existing `TestAccountsShowHandler` uses a mock repository.\n- Verify that the code compiles and `go vet ./...` passes.

## 8. Acceptance Criteria
- [ ] `internal/db/account_repo.go` compiles with the new `Show` implementation.
- [ ] `go vet ./...` reports no issues.
- [ ] Running `go test ./...` succeeds (all existing tests pass).
- [ ] When the real repository is used, a GET to `/accounts/{id}` returns a 200 response with the account name, line items, transaction memo, correct dlTotal, and a next‑page link (as exercised by the integration test suite).
- [ ] Errors from the database are correctly propagated and result in a 404 (account not found) or 500 (other failures) as per the handler logic.

## 9. Outstanding Questions and Assumptions
- **Assumption**: The database schema matches the queries used in `Index` (tables `checkbook_accounts`, `checkbook_line_items`, `checkbook_pay_day_deposits`). No schema changes are required.
- **Question**: None identified; the required data is already present in the existing `Index` implementation.