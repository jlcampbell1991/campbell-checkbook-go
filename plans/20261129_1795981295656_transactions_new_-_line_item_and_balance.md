# Implementation Specification: Transactions New - Line Item and Balance

## 1. Objective
Create the missing functionality for the **new transaction** endpoint (`POST /transactions`) so that:
1. The line‑item name associated with the supplied `line_item_id` is looked up and stored in the `line_item` column of `checkbook_transactions`.
2. The `line_item_balance` column reflects the line‑item’s balance **after** applying the transaction amount. The balance is updated by **adding** the amount for a deposit (`Category == "deposit"`) or **subtracting** for a withdrawal (`Category == "withdrawal"`).
3. All existing behaviour (validation, redirection) remains unchanged.
4. Unit tests are updated/added to verify the new logic.

## 2. Existing Architecture and Relevant Code
| Component | Path | Role |
|-----------|------|------|
| Transaction domain model | `internal/domain/transaction.go` | Holds fields `LineItem`, `LineItemID`, `LineItemBalance` among others. |
| Line‑item domain model | `internal/domain/lineitem.go` | Contains `ID`, `Name`, `Balance *float64`. |
| Transaction repository (DB) | `internal/db/transaction_repo.go` | Implements `Index`, `GetAll`, `Create`, `Show`, `Update`, `Delete`. |
| Transaction HTTP handlers | `cmd/handlers/transactions_routes.go` | Provides `new` (form) and `create` (POST) handlers. |
| Tests for transaction creation | `cmd/handlers/transactions_new_test.go` | Uses a mock repo that only implements `Create`. |
| Main router wiring | `cmd/main.go` | Mounts `TransactionRoutes` under `/transactions` and nested under accounts/line‑items. |

The repository uses **Chi** for routing, **pgxpool** for DB access, and **html/template** for rendering.

## 3. Required Changes
### 3.1 Files to Modify
1. **`cmd/handlers/transactions_routes.go`**
   - Extend the `TransactionRepo` interface with a new method:
     ```go
     GetLineItem(ctx context.Context, id string) (domain.LineItem, error)
     ```
   - In the `create` handler, after parsing the form values, fetch the line‑item via the new repo method.
   - Compute the new balance:
     ```go
     var current float64
     if li.Balance != nil { current = *li.Balance }
     var newBal float64
     if strings.EqualFold(tx.Category, "deposit") {
         newBal = current + tx.Amount
     } else {
         // treat any non‑deposit as withdrawal
         newBal = current - tx.Amount
     }
     tx.LineItem = li.Name
     tx.LineItemBalance = newBal
     ```
   - Pass the enriched `tx` to `repo.Create`.
   - Adjust imports to include `context`, `strings`, and the `domain` package if not already present.
2. **`internal/db/transaction_repo.go`**
   - Implement `GetLineItem` on `TransactionRepository`:
     ```go
     func (r *TransactionRepository) GetLineItem(ctx context.Context, id string) (domain.LineItem, error) {
         var li domain.LineItem
         var bal sql.NullFloat64
         row := r.Pool.QueryRow(ctx, "SELECT name, balance FROM checkbook_line_items WHERE id=$1 AND active=true", id)
         if err := row.Scan(&li.Name, &bal); err != nil {
             return domain.LineItem{}, err
         }
         if bal.Valid { li.Balance = &bal.Float64 }
         li.ID = id
         return li, nil
     }
     ```
   - Add the required imports: `database/sql`, `strings` (if needed), and `context`.
3. **`cmd/handlers/transactions_new_test.go`**
   - Extend the mock repository (`mockCreateRepo`) to implement `GetLineItem`. Return a `domain.LineItem` with a deterministic `Name` and optional `Balance` (e.g., `Balance: ptr(10.0)`).
   - Update the test that posts a new transaction to assert that the created transaction now has `LineItem` set to the mock name and that `LineItemBalance` reflects the correct calculation (e.g., starting balance 10.00, amount 12.34, category "deposit" → expected balance 22.34).
   - Add a second sub‑test for a withdrawal scenario to verify subtraction.
4. **Any other test files that construct a `mockCreateRepo`** (search for `mockCreateRepo` or `mockTransactionRepo`) must be updated similarly.
   - Update imports in those files to include `strings` if needed.
5. **`cmd/main.go`** (no code change required, but the compiled binary will now need the extended interface; the existing call `handlers.TransactionRoutes(..., db.NewTransactionRepository(pool))` will still satisfy it because the concrete repository now implements the new method.

### 3.2 Files to Create
None. All required functionality can be added to existing files.

## 4. Implementation Plan
1. **Define new interface method** in `transactions_routes.go`.
2. **Implement DB lookup** in `transaction_repo.go`.
3. **Update `create` handler** to:
   - Retrieve line‑item.
   - Compute new balance based on `Category`.
   - Populate `LineItem` and `LineItemBalance` on the `domain.Transaction` before persisting.
4. **Adjust imports** where needed.
5. **Update mock repository** in test files to provide deterministic line‑item data.
6. **Extend unit tests**:
   - Verify that the handler calls `GetLineItem` (implicitly by checking the values passed to `Create`).
   - Assert correct `LineItem` name and `LineItemBalance` for both deposit and withdrawal cases.
   - Keep existing redirection test unchanged.
7. **Run `go test ./...`** to ensure all tests compile and pass.
8. **Run `gofmt -s -w .`**, `go vet ./...`, and any project‑specific lint steps.
9. Verify that the application still builds and runs (`make run`).

## 5. Code Samples and Technical Details
### Interface Extension (transactions_routes.go)
```go
type TransactionRepo interface {
    Index(page int) ([]domain.Transaction, error)
    Create(context.Context, domain.Transaction) (string, error)
    // New method
    GetLineItem(context.Context, string) (domain.LineItem, error)
}
```
### DB Method (transaction_repo.go)
```go
import (
    "context"
    "database/sql"
    "strings"
    // existing imports …
)

func (r *TransactionRepository) GetLineItem(ctx context.Context, id string) (domain.LineItem, error) {
    var li domain.LineItem
    var bal sql.NullFloat64
    row := r.Pool.QueryRow(ctx, "SELECT name, balance FROM checkbook_line_items WHERE id=$1 AND active=true", id)
    if err := row.Scan(&li.Name, &bal); err != nil {
        return domain.LineItem{}, err
    }
    if bal.Valid {
        li.Balance = &bal.Float64
    }
    li.ID = id
    return li, nil
}
```
### Handler Logic (create method)
```go
// after parsing form values and building a base transaction 'tx'
li, err := s.repo.GetLineItem(r.Context(), lineItemID)
if err != nil {
    log.Printf("line‑item lookup error: %v", err)
    http.Error(w, "invalid line item", http.StatusBadRequest)
    return
}
// compute new balance
var cur float64
if li.Balance != nil {
    cur = *li.Balance
}
var newBal float64
if strings.EqualFold(tx.Category, "deposit") {
    newBal = cur + tx.Amount
} else {
    newBal = cur - tx.Amount
}
// enrich transaction
tx.LineItem = li.Name
tx.LineItemBalance = newBal
```
### Mock Repository Update (transactions_new_test.go)
```go
type mockCreateRepo struct {
    createdTx    *domain.Transaction
    createCalled bool
}

func (m *mockCreateRepo) Index(page int) ([]domain.Transaction, error) { return nil, nil }
func (m *mockCreateRepo) Create(ctx context.Context, tx domain.Transaction) (string, error) {
    m.createdTx = &tx
    m.createCalled = true
    return "new-id", nil
}
func (m *mockCreateRepo) GetLineItem(ctx context.Context, id string) (domain.LineItem, error) {
    bal := 10.0
    return domain.LineItem{ID: id, Name: "TestItem", Balance: &bal}, nil
}
```
### Test Assertions (deposit case)
```go
if repo.createdTx.LineItem != "TestItem" {
    t.Fatalf("expected line item name, got %s", repo.createdTx.LineItem)
}
if repo.createdTx.LineItemBalance != 22.34 { // 10.00 + 12.34
    t.Fatalf("unexpected line item balance: %v", repo.createdTx.LineItemBalance)
}
```
### Withdrawal test (similar, category set to "withdrawal" and expected balance  -2.34).

## 6. Error Handling and Edge Cases
- **Missing or inactive line‑item**: `GetLineItem` returns an error; handler should respond with `400 Bad Request` and log the issue.
- **Null balance**: Treat `nil` as `0.0` when computing the new balance.
- **Unexpected category**: If the category is neither `deposit` nor `withdrawal`, default to subtraction (withdrawal) to avoid inflating balances.
- **Database errors**: Propagate as `500 Internal Server Error` after logging.
- **Amount parsing errors** are already handled earlier.

## 7. Testing Requirements
1. **Update existing `transactions_new_test.go`** to use the enhanced mock and verify enriched fields.
2. **Add a withdrawal sub‑test** to confirm subtraction logic.
3. Ensure all other transaction‑related tests compile with the new interface (add stub `GetLineItem` returning zero values where they don’t care about it).
4. Run the full suite: `go test ./...`.

## 8. Acceptance Criteria
- [ ] `TransactionRepo` interface includes `GetLineItem` and the concrete `TransactionRepository` implements it.
- [ ] `create` handler stores the line‑item name and correctly calculated `LineItemBalance` in the DB insertion.
- [ ] Unit tests verify both deposit and withdrawal calculations and that the mock repo receives the enriched transaction.
- [ ] All existing tests still pass.
- [ ] `go vet ./...` and `gofmt -s -w .` report no issues.
- [ ] The application builds and runs without runtime panics for the new endpoint.

## 9. Outstanding Questions and Assumptions
- **Category values**: We assume the API will send either `"deposit"` or `"withdrawal"`. Any other value is treated as a withdrawal.
- **Line‑item activity**: The SQL query filters `active=true`; we rely on the DB schema to enforce this.
- **Balance precision**: Using `float64` as in the existing model; rounding is handled elsewhere (templates). 
- **Tests that use other mock repos**: Need to add a no‑op `GetLineItem` implementation returning an empty `LineItem` to satisfy the compiler.