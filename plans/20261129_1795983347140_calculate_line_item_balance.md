# Implementation Specification: Calculate Line Item Balance

## 1. Objective
Create functionality so that when a new transaction is POSTed, the corresponding line‑item’s **balance column** in the `checkbook_line_items` table is updated to reflect the new calculated balance. The existing transaction creation already computes the new balance and stores it in the transaction record; we now need to persist that balance back to the line‑item row.

## 2. Existing Architecture and Relevant Code
| Component | Path | Role |
|-----------|------|------|
| Transaction service (handler) | `cmd/handlers/transactions_routes.go` | Parses the POST form, looks up the line item, calculates the new line‑item balance, stores the balance in the `Transaction` struct, and inserts the transaction via `repo.Create`.
| Transaction repository interface | Same file, lines 24‑32 | Declares `Index`, `Create`, `GetLineItem`, `Show`, `Update`.
| Transaction repository implementation | `internal/db/transaction_repo.go` | Implements the interface; `Create` writes the transaction row but does **not** touch the line‑item table.
| Line‑item domain model | `internal/domain/lineitem.go` | Contains `Balance *float64`.
| Tests exercising transaction creation | `cmd/handlers/transactions_new_test.go`, `cmd/handlers/transactions_nested_create_test.go` (and related nested/withdrawal tests) | Use a `mockCreateRepo` that implements the repository interface.

The handler currently computes `newBal` (lines 177‑182) and stores it in the transaction (`tx.LineItemBalance = newBal`). No DB update of the line‑item occurs.

## 3. Required Changes
### 3.1 Files to Modify
1. **`cmd/handlers/transactions_routes.go`**
   - After the balance is calculated (currently lines 177‑182) and before calling `repo.Create`, invoke a new repository method to persist the new balance: `s.repo.UpdateLineItemBalance(r.Context(), lineItemID, newBal)`.
   - Handle errors: log the error and return a 500 response, similar to other DB errors.
2. **`internal/db/transaction_repo.go`**
   - **Interface**: Extend `TransactionRepo` with a new method signature:
     ```go
     UpdateLineItemBalance(context.Context, string, float64) error
     ```
   - **Implementation**: Add a method on `TransactionRepository` that executes:
     ```go
     _, err := r.Pool.Exec(ctx, "UPDATE checkbook_line_items SET balance=$1 WHERE id=$2", newBal, id)
     return err
     ```
   - Ensure the method is exported on the struct and satisfies the interface.
3. **`cmd/handlers/transactions_new_test.go`** (and any other test files that use the mock repository, e.g., `transactions_nested_create_test.go`)
   - Extend `mockCreateRepo` with a field to record the call, e.g., `updateCalled bool` and `updatedID string` and `updatedBal float64`.
   - Implement the new method:
     ```go
     func (m *mockCreateRepo) UpdateLineItemBalance(ctx context.Context, id string, bal float64) error {
         m.updateCalled = true
         m.updatedID = id
         m.updatedBal = bal
         return nil
     }
     ```
   - In `TestTransactionCreate` and `TestTransactionCreateWithdrawal`, after the request, add assertions that `repo.updateCalled` is true, `repo.updatedID` matches the supplied line‑item ID, and `repo.updatedBal` equals the expected balance (22.34 for deposit, -2.34 for withdrawal).
   - In `TestNestedTransactionCreate`, also assert that the update method is called with the correct line‑item ID extracted from the URL.
   - Update the mock’s method list to satisfy the now‑expanded `TransactionRepo` interface.

### 3.2 Files to Create
None. All required functionality can be added to existing files.

## 4. Implementation Plan
1. **Update Interface** – Modify `TransactionRepo` in `transactions_routes.go` to include the new method.
2. **Add Method Implementation** – In `internal/db/transaction_repo.go` implement `UpdateLineItemBalance` using a simple `UPDATE` statement.
3. **Handler Change** – In the `create` handler, after calculating `newBal`, call the new repo method. If it fails, log and return `500`.
4. **Adjust Tests** – Extend the mock repository with the new method and add assertions verifying it is invoked with the correct parameters.
5. **Run `go test ./...`** – Ensure all tests compile and pass.
6. **Run `gofmt -s -w .`** – Format the modified files.
7. **Run `go vet ./...`** – Verify static analysis passes.

## 5. Code Samples and Technical Details
### Interface Extension (transactions_routes.go)
```go
type TransactionRepo interface {
    Index(page int) ([]domain.Transaction, error)
    Create(context.Context, domain.Transaction) (string, error)
    GetLineItem(context.Context, string) (domain.LineItem, error)
    Show(context.Context, string) (domain.Transaction, error)
    Update(context.Context, domain.Transaction) error
    // NEW METHOD
    UpdateLineItemBalance(context.Context, string, float64) error
}
```
### Repository Method (transaction_repo.go)
```go
func (r *TransactionRepository) UpdateLineItemBalance(ctx context.Context, id string, newBal float64) error {
    _, err := r.Pool.Exec(ctx, "UPDATE checkbook_line_items SET balance=$1 WHERE id=$2", newBal, id)
    return err
}
```
### Handler Modification (create function)
```go
    // after newBal is computed
    if err := s.repo.UpdateLineItemBalance(r.Context(), lineItemID, newBal); err != nil {
        log.Printf("update line item balance error: %v", err)
        http.Error(w, "internal server error", http.StatusInternalServerError)
        return
    }
```
Place this block **before** the call to `s.repo.Create` (or after – the order does not affect correctness, but doing it before ensures the line‑item is updated even if the transaction insert later fails; either order is acceptable as long as errors are handled).

### Mock Repository Extension (transactions_new_test.go)
```go
type mockCreateRepo struct {
    createdTx    *domain.Transaction
    createCalled bool
    // NEW FIELDS
    updateCalled bool
    updatedID    string
    updatedBal   float64
}

func (m *mockCreateRepo) UpdateLineItemBalance(ctx context.Context, id string, bal float64) error {
    m.updateCalled = true
    m.updatedID = id
    m.updatedBal = bal
    return nil
}
```
Add corresponding assertions after the request, e.g.:
```go
if !repo.updateCalled {
    t.Fatalf("repo UpdateLineItemBalance not called")
}
if repo.updatedID != "li1" {
    t.Fatalf("unexpected line‑item ID for balance update: %s", repo.updatedID)
}
if repo.updatedBal != expectedBal {
    t.Fatalf("expected balance %v, got %v", expectedBal, repo.updatedBal)
}
```
Similar checks are added to the withdrawal and nested tests.

## 6. Error Handling and Edge Cases
- **Missing line‑item**: The handler already returns 400 if `GetLineItem` fails. The new update call will only be reached if the line‑item was successfully retrieved.
- **Database failure on update**: Log the error, return HTTP 500, and **do not** attempt to create the transaction (to keep data consistent).
- **Concurrent updates**: The simple `UPDATE` may race with other updates; this mirrors existing behaviour (no explicit locking). If needed, database‑level row‑level locking could be added later, but out‑of‑scope for this task.
- **Null balance**: If the line‑item has no existing balance, `current` defaults to `0` (as already done). The update will set the new balance accordingly.

## 7. Testing Requirements
1. **Unit tests** for the handler (`transactions_new_test.go`, `transactions_nested_create_test.go`) must be updated as described to verify the new repo method is called with the correct parameters.
2. **Mock repository** must implement `UpdateLineItemBalance` and expose fields to assert calls.
3. All existing tests must continue to pass.
4. Run `go test ./...` after changes; there should be **no compilation errors** due to the interface change.

## 8. Acceptance Criteria
- [ ] `TransactionRepo` interface includes `UpdateLineItemBalance`.
- [ ] `TransactionRepository` implements the method and updates `checkbook_line_items.balance`.
- [ ] `transactionService.create` calls the new method with the calculated balance and handles errors correctly.
- [ ] All test suites compile and pass, with added assertions confirming the update call.
- [ ] `go vet ./...` and `gofmt -s -w .` report no issues.
- [ ] No other functionality is altered; existing routes and behaviours remain unchanged.

## 9. Outstanding Questions and Assumptions
- **Assumption**: The `checkbook_line_items` table has a `balance` column of type `numeric`/`float`. The existing `GetLineItem` query selects `balance`, so the column exists.
- **Question**: Should the balance update be part of the same transaction as the transaction insert? Current implementation performs two separate DB statements; this matches existing patterns and is acceptable for now.
- **Assumption**: No other code paths (e.g., reconciliation) rely on the line‑item balance being updated elsewhere.

---
*The specification is ready for the implementing LLM coding agent.*