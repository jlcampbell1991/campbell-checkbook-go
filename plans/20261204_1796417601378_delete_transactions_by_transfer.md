# Implementation Specification: Delete Transactions By Transfer

## 1. Objective
Implement deletion of transactions such that when a transaction that is part of a transfer (i.e., its `TransferID` field is non‑empty) is deleted, **all** transactions sharing the same `TransferID` are removed. The associated line‑item balances must be adjusted inversely to the creation logic, and the repository and handler layers must support this operation.

## 2. Existing Architecture and Relevant Code
- **Domain model**: `internal/domain/transaction.go` defines `Transaction` with a `TransferID string` field.
- **Repository interface** (`cmd/handlers/transactions_routes.go`): `TransactionRepo` currently provides `Delete(context.Context, string) error`.
- **Repository implementation** (`internal/db/transaction_repo.go`): `Delete` executes a single `DELETE FROM checkbook_transactions WHERE id=$1`.
- **Delete handler** (`cmd/handlers/transactions_routes.go` – method `delete`) loads a transaction, updates the line‑item balance (inverse of creation), calls `UpdateLineItemBalance`, then calls `repo.Delete` for the single transaction.
- **Transfer creation** (`cmd/handlers/transfers.go`) creates two `Transaction` records with the same `TransferID` and updates both line‑item balances.
- **Tests**: `transactions_delete_test.go` verifies deletion of a single transaction.

## 3. Required Changes
### 3.1 Files to Modify
| File | Change | Reason |
|------|--------|--------|
| `cmd/handlers/transactions_routes.go` | Extend `TransactionRepo` interface with `FindByTransferID(context.Context, string) ([]domain.Transaction, error)` and rename existing `Delete` to `DeleteByID` (or keep but add new method). Update `delete` handler to: <br>1. Load the target transaction (`tx`). <br>2. If `tx.TransferID` is empty → existing single‑delete flow (use `DeleteByID`). <br>3. If non‑empty → call `repo.FindByTransferID` to retrieve all sibling transactions. <br>4. For each transaction in the slice: compute inverse balance adjustment based on its `Category` and `Amount`, update the associated line‑item via `UpdateLineItemBalance`, then delete the transaction via `DeleteByID`. <br>5. After processing all, redirect to the original transaction’s line‑item page. | Implements the required cascade delete while preserving balance correctness.
| `internal/db/transaction_repo.go` | Add method `FindByTransferID(ctx context.Context, transferID string) ([]domain.Transaction, error)` that runs `SELECT id, date, memo, amount, category, line_item_id FROM checkbook_transactions WHERE transfer_id=$1`. <br>Rename existing `Delete` to `DeleteByID` (or keep original and add new `DeleteByID` wrapper) to avoid name clash with the new interface method. Implement `DeleteByID` identical to current `Delete`. | Provides DB access for sibling lookup and explicit delete by ID.
| `cmd/handlers/transactions_routes.go` (interface definition) | Update interface to include the new methods (`FindByTransferID`, `DeleteByID`). Adjust any compile‑time references (e.g., tests, other code) to use `DeleteByID`.
| `cmd/handlers/transactions_delete_test.go` | Extend test suite: <br>1. Add a test `TestTransactionDeleteTransfer` that sets up a mock repo with two transactions sharing a `TransferID`. Verify that `UpdateLineItemBalance` is called for **both** line items with correct inverse balances and that `DeleteByID` is called for both IDs. <br>2. Keep existing single‑delete test (may need to rename mock method to `DeleteByID`). | Ensures correct behavior for transfer deletions and prevents regression.
| `cmd/handlers/transactions_routes.go` (mock in tests) | Adjust mock repository used in tests to implement the new `FindByTransferID` and `DeleteByID` methods, tracking calls for verification.

### 3.2 Files to Create
- No new files are required. All changes are confined to existing packages.

## 4. Implementation Plan
1. **Interface Update**: Modify `TransactionRepo` in `transactions_routes.go` to add `FindByTransferID` and rename existing `Delete` to `DeleteByID` (or add wrapper). Update all compile references.
2. **Repository Implementation**: In `internal/db/transaction_repo.go`:
   - Implement `FindByTransferID` with a SELECT query returning `domain.Transaction` structs (populate only fields needed for balance adjustment and deletion: `ID`, `Category`, `Amount`, `LineItemID`).
   - Rename existing `Delete` to `DeleteByID` and keep identical logic.
3. **Delete Handler Logic**:
   - Load target transaction via `Show`.
   - If `tx.TransferID == ""` → execute current single‑delete flow using `DeleteByID`.
   - Else retrieve siblings: `siblings, err := s.repo.FindByTransferID(r.Context(), tx.TransferID)`.
   - Loop over `siblings`:
     * Load line item via `GetLineItem`.
     * Compute `newBal` as inverse of creation (same logic as current but with opposite sign).
     * Call `UpdateLineItemBalance`.
     * Call `DeleteByID` with sibling.ID.
   - Redirect to the original transaction’s line‑item page (`/line-items/{tx.LineItemID}`).
4. **Testing**:
   - Update mock repository in `transactions_delete_test.go` to satisfy new interface.
   - Add a new test case for transfer deletion, asserting two balance updates and two delete calls with correct IDs and balances.
   - Run existing transaction delete test to ensure unchanged behavior.
5. **Run Verification**:
   - Execute `go test ./...`.
   - Run `gofmt -s -w .` and `go vet ./...`.
   - Ensure no lint failures.

## 5. Code Samples and Technical Details
### Interface Change (excerpt)
```go
type TransactionRepo interface {
    Index(page int) ([]domain.Transaction, error)
    Create(context.Context, domain.Transaction) (string, error)
    GetLineItem(context.Context, string) (domain.LineItem, error)
    Show(context.Context, string) (domain.Transaction, error)
    Update(context.Context, domain.Transaction) error
    UpdateLineItemBalance(context.Context, string, float64) error
    // New methods
    FindByTransferID(context.Context, string) ([]domain.Transaction, error)
    DeleteByID(context.Context, string) error
}
```
### Repository Method
```go
func (r *TransactionRepository) FindByTransferID(ctx context.Context, transferID string) ([]domain.Transaction, error) {
    rows, err := r.Pool.Query(ctx, `SELECT id, category, amount, line_item_id FROM checkbook_transactions WHERE transfer_id=$1`, transferID)
    if err != nil { return nil, err }
    defer rows.Close()
    var result []domain.Transaction
    for rows.Next() {
        var tx domain.Transaction
        if err := rows.Scan(&tx.ID, &tx.Category, &tx.Amount, &tx.LineItemID); err != nil { return nil, err }
        result = append(result, tx)
    }
    return result, rows.Err()
}

func (r *TransactionRepository) DeleteByID(ctx context.Context, id string) error {
    _, err := r.Pool.Exec(ctx, "DELETE FROM checkbook_transactions WHERE id=$1", id)
    return err
}
```
### Delete Handler Adjusted Logic (excerpt)
```go
func (s *transactionService) delete(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")
    tx, err := s.repo.Show(r.Context(), id)
    if err != nil { /* error handling */ }

    // Helper to compute inverse balance.
    computeNewBal := func(current, amt float64, category string) float64 {
        if strings.EqualFold(category, "deposit") {
            return current - amt
        }
        return current + amt
    }

    // If not part of a transfer, keep original behaviour.
    if tx.TransferID == "" {
        // existing single‑delete logic (use DeleteByID)
        // ... same as current implementation ...
        return
    }

    // Transfer case – delete all sibling transactions.
    siblings, err := s.repo.FindByTransferID(r.Context(), tx.TransferID)
    if err != nil { /* error handling */ }

    for _, t := range siblings {
        li, err := s.repo.GetLineItem(r.Context(), t.LineItemID)
        if err != nil { /* error handling */ }
        var cur float64
        if li.Balance != nil { cur = *li.Balance }
        newBal := computeNewBal(cur, t.Amount, t.Category)
        if err := s.repo.UpdateLineItemBalance(r.Context(), t.LineItemID, newBal); err != nil { /* error handling */ }
        if err := s.repo.DeleteByID(r.Context(), t.ID); err != nil { /* error handling */ }
    }
    // Redirect to the original line‑item view.
    redirect := fmt.Sprintf("/line-items/%s", tx.LineItemID)
    http.Redirect(w, r, redirect, http.StatusSeeOther)
}
```
### Mock Repository Adjustments (test snippet)
```go
type mockDeleteRepo struct {
    // existing fields ...
    findByTransferIDCalls []string
    deleteByIDCalls       []string
}

func (m *mockDeleteRepo) FindByTransferID(ctx context.Context, transferID string) ([]domain.Transaction, error) {
    m.findByTransferIDCalls = append(m.findByTransferIDCalls, transferID)
    // Return pre‑configured slice set in the test.
    return m.transferTxs, nil
}

func (m *mockDeleteRepo) DeleteByID(ctx context.Context, id string) error {
    m.deleteByIDCalls = append(m.deleteByIDCalls, id)
    return nil
}
```
## 6. Error Handling and Edge Cases
- **Missing TransferID**: treat as normal single delete.
- **No sibling transactions found**: proceed with single delete (should not happen if TransferID is set, but guard against empty slice).
- **Balance lookup failure**: return `500 Internal Server Error` as current logic does.
- **Partial failure**: If updating one line‑item succeeds but another fails, the handler returns an error after the failure; the already‑updated balance remains changed. This mirrors existing single‑delete semantics (no transaction rollback). Document this limitation; future improvement could wrap operations in a DB transaction.
- **Invalid TransferID (no rows)**: return `404 Not Found`.
- **Concurrent deletions**: rely on DB constraints; no additional handling required.

## 7. Testing Requirements
1. **Existing single‑delete test** (`TestTransactionDeleteHandler`) must be updated to use `DeleteByID` and still pass.
2. **New transfer delete test** (`TestTransactionDeleteTransferHandler`):
   - Mock repo returns a transaction with `TransferID="txfer123"` and a sibling transaction.
   - Verify that `UpdateLineItemBalance` is called twice with correct inverse balances for both line items.
   - Verify that `DeleteByID` is called for both transaction IDs.
   - Verify redirect location is `/line-items/<original_line_item_id>`.
3. Ensure `go test ./...` passes with no race warnings.

## 8. Acceptance Criteria
- [ ] `TransactionRepo` interface includes `FindByTransferID` and `DeleteByID`.
- [ ] `TransactionRepository` implements the new methods and the renamed `DeleteByID`.
- [ ] `delete` handler correctly distinguishes between regular and transfer deletions, updates balances for all affected line items, and deletes all related transactions.
- [ ] All existing tests continue to pass.
- [ ] New test covering transfer deletion passes, confirming two balance updates and two delete calls.
- [ ] Code is formatted with `gofmt -s -w` and passes `go vet ./...`.
- [ ] No compilation warnings or lint errors.

## 9. Outstanding Questions and Assumptions
- **Assumption**: The `checkbook_transactions` table has a `transfer_id` column (it is used in the Scala reference and in the Go `Transfer` creation). If the column does not exist, a migration would be required – out of scope for this task.
- **Assumption**: Updating line‑item balances and deleting transactions can be performed individually without a surrounding DB transaction. This matches existing behavior.
- **Question**: Should the redirect after a transfer delete point to the source line‑item, destination line‑item, or the original transaction’s line‑item? We choose the original transaction’s line‑item for consistency with the current single‑delete flow.
- **Question**: Do we need to expose the new repository methods to other parts of the codebase? Currently only the delete handler uses them, so no additional changes are required.