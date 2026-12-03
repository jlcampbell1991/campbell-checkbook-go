# Implementation Specification: Submitting Transfer Does Nothing

## 1. Objective

Implement the missing business logic for creating a **Transfer**. Submitting the transfer form should:

1. Persist the `Transfer` record.
2. Create **two** corresponding `Transaction` records – a withdrawal from the source line‑item and a deposit to the destination line‑item.
3. Store a shared `transfer_id` on both transactions so they can be identified as a pair.
4. Update the balances of both line‑items accordingly.
5. Redirect the user back to the source line‑item view (as the existing UI expects).

The current implementation only inserts the `Transfer` and performs the redirect, leaving the financial side untouched. This specification details the required code changes, new interfaces, and test updates.

## 2. Existing Architecture and Relevant Code

| Component | Path | Role |
|-----------|------|------|
| Domain models | `internal/domain/transfer.go`, `internal/domain/transaction.go`, `internal/domain/lineitem.go` | Plain‑old‑structs with JSON tags used throughout the handlers.
| Transfer repository (stub) | `internal/db/transfer_repository.go` | Provides `Insert` and `Show` for a `Transfer`. Currently a stub that only generates a UUID.
| Transaction repository (real) | `internal/db/transaction_repo.go` | Full CRUD for `Transaction`, including `Create`, `GetLineItem`, `UpdateLineItemBalance` used by the transaction handlers.
| Transfer HTTP routes | `cmd/handlers/transfers.go` | Registers `GET /new` (form) and `POST /` (create). Only inserts the `Transfer`.
| Main server bootstrap | `cmd/main.go` | Mounts the routes. Currently calls `handlers.TransferRoutes(tmpl, db.NewTransferRepository(pool), lineItemRepo)`.
| Transaction HTTP routes | `cmd/handlers/transactions_routes.go` | Defines the `TransactionRepo` interface used by transaction handlers. It includes the methods we need for the transfer logic.
| Tests for transfers | `cmd/handlers/transfers_test.go` | Verify form rendering and basic transfer insertion. They will need to be extended to cover transaction creation.

### Important Conventions
- All Go files must be `gofmt`‑ed and pass `go vet ./...` before committing.
- Errors are logged with the standard library `log` package and returned to the client with appropriate HTTP status codes.
- Templates are rendered via `html/template` with the helper functions defined in `internal/domain`.

## 3. Required Changes

### 3.1 Files to Modify

| File | Change | Reason |
|------|--------|--------|
| `cmd/handlers/transfers.go` | - Extend the `TransferRoutes` signature to accept a `TransactionRepo`.
- Add a new dependency `txRepo TransactionRepo` to the handler struct.
- In `createTransfer`, after inserting the `Transfer`, fetch source and destination line‑items via `txRepo.GetLineItem`.
- Compute new balances (source = old − amount, destination = old + amount). Use the same balance‑update logic as in `transactions_routes.go`.
- Create two `domain.Transaction` structs with `Category` set to `"withdrawal"` and `"deposit"`, `TransferID` set to the newly generated transfer ID, and appropriate `LineItem`, `LineItemID`, `LineItemBalance`, `AccountID` fields.
- Call `txRepo.Create` for each transaction and `txRepo.UpdateLineItemBalance` for each line‑item.
- Propagate any errors as `500 Internal Server Error` and log them.
| Required to implement the full financial effect of a transfer.
| `cmd/main.go` | Update the call to `handlers.TransferRoutes` to pass the new `TransactionRepo` (`db.NewTransactionRepository(pool)`). Adjust import ordering if needed. | Wire the new dependency into the server.
| `cmd/handlers/transfers_test.go` | - Introduce a mock `TransactionRepo` that records calls to `Create`, `GetLineItem`, and `UpdateLineItemBalance`.
- Extend `TestTransferCreateSuccess` to assert that:
  * Two transaction `Create` calls were made.
  * `UpdateLineItemBalance` was called for both source and destination.
  * The `Transfer` repo `Insert` is still called.
- Adjust test setup to pass the mock transaction repo into `TransferRoutes`. | Ensure the new behavior is exercised and verified.

### 3.2 Files to Create

No new source files are required. All changes are confined to the existing files listed above. However, a **new mock implementation** for `TransactionRepo` will be added inside the test file (`cmd/handlers/transfers_test.go`). This is a test‑only addition and does not affect production code.

## 4. Implementation Plan

1. **Define the dependency**
   - In `cmd/handlers/transfers.go`, import the `TransactionRepo` interface from `transactions_routes.go` (same package, so just refer to `TransactionRepo`).
   - Update the `TransferRoutes` function signature:
   ```go
   func TransferRoutes(t *template.Template, tr TransferRepo, liRepo LineItemLister, txRepo TransactionRepo) chi.Router
   ```
   - Inside the function, create a handler struct (if preferred) or pass `txRepo` to the `createTransfer` closure.

2. **Implement transaction creation**
   - After `repo.Insert` returns the new transfer ID, retrieve source and destination line‑items:
   ```go
   srcItem, err := txRepo.GetLineItem(r.Context(), src)
   dstItem, err := txRepo.GetLineItem(r.Context(), dst)
   ```
   - Compute new balances (handle nil balances by treating them as `0`).
   - Build two `domain.Transaction` values:
   ```go
   withdrawal := domain.Transaction{Date: dt, Memo: memo, Amount: amt, Category: "withdrawal", LineItemID: src, LineItem: srcItem.Name, LineItemBalance: newSrcBal, AccountID: srcItem.AccountID, TransferID: transferID}
   deposit := domain.Transaction{Date: dt, Memo: memo, Amount: amt, Category: "deposit", LineItemID: dst, LineItem: dstItem.Name, LineItemBalance: newDstBal, AccountID: dstItem.AccountID, TransferID: transferID}
   ```
   - Persist both:
   ```go
   if _, err := txRepo.Create(r.Context(), withdrawal); err != nil { … }
   if _, err := txRepo.Create(r.Context(), deposit); err != nil { … }
   ```
   - Update balances via `txRepo.UpdateLineItemBalance` for both line‑items.
   - If any step fails, log and return a `500` error; the previously inserted `Transfer` can remain (the DB is stubbed, so rollback is not required for now).

3. **Wire the new repo**
   - In `cmd/main.go`, modify the mount line to:
   ```go
   r.Mount("/transfers", handlers.TransferRoutes(tmpl, db.NewTransferRepository(pool), lineItemRepo, db.NewTransactionRepository(pool)))
   ```

4. **Update tests**
   - Add a `mockTransactionRepo` struct inside `transfers_test.go` with fields:
     ```go
     CreateFn func(context.Context, domain.Transaction) (string, error)
     GetLineItemFn func(context.Context, string) (domain.LineItem, error)
     UpdateLineItemBalanceFn func(context.Context, string, float64) error
     ```
   - Implement the interface methods to delegate to those functions.
   - In `TestTransferCreateSuccess`, provide implementations that record call counts and return deterministic values (e.g., IDs "tx1" and "tx2").
   - After the request, assert that `CreateFn` was called twice and `UpdateLineItemBalanceFn` twice, and that the `Transfer` repo `Insert` was called once.
   - Adjust the route construction:
     ```go
     r := TransferRoutes(tmpl, mockRepo, mockLineItemRepo, mockTxRepo)
     ```

5. **Run verification**
   - Execute `go fmt -s -w .`.
   - Run `go vet ./...`.
   - Run `go test ./...` – all existing tests plus the updated transfer tests must pass.
   - Ensure no other packages are broken by the signature change.

## 5. Code Samples and Technical Details

### 5.1 Updated `TransferRoutes` signature (excerpt)
```go
func TransferRoutes(t *template.Template, tr TransferRepo, liRepo LineItemLister, txRepo TransactionRepo) chi.Router {
    r := chi.NewRouter()
    r.Get("/new", func(w http.ResponseWriter, r *http.Request) { newTransferForm(w, r, t, liRepo) })
    r.Post("/", func(w http.ResponseWriter, r *http.Request) { createTransfer(w, r, t, tr, txRepo) })
    return r
}
```

### 5.2 `createTransfer` extended logic (excerpt)
```go
func createTransfer(w http.ResponseWriter, r *http.Request, tmpl *template.Template, repo TransferRepo, txRepo TransactionRepo) {
    // … existing validation omitted for brevity …
    tr := domain.Transfer{Date: dt, Memo: memo, Amount: amt, SourceLineItemID: src, DestLineItemID: dst}
    transferID, err := repo.Insert(r.Context(), tr)
    if err != nil {
        log.Printf("transfer insert error: %v", err)
        http.Error(w, "failed to create transfer", http.StatusInternalServerError)
        return
    }

    // Load line‑items so we can adjust balances.
    srcItem, err := txRepo.GetLineItem(r.Context(), src)
    if err != nil {
        log.Printf("source line‑item lookup error: %v", err)
        http.Error(w, "invalid source line item", http.StatusBadRequest)
        return
    }
    dstItem, err := txRepo.GetLineItem(r.Context(), dst)
    if err != nil {
        log.Printf("dest line‑item lookup error: %v", err)
        http.Error(w, "invalid destination line item", http.StatusBadRequest)
        return
    }

    // Compute new balances.
    srcBal := balanceValue(srcItem.Balance)
    dstBal := balanceValue(dstItem.Balance)
    newSrcBal := srcBal - amt
    newDstBal := dstBal + amt

    // Create withdrawal transaction.
    withdraw := domain.Transaction{Date: dt, Memo: memo, Amount: amt, Category: "withdrawal", LineItemID: src, LineItem: srcItem.Name, LineItemBalance: newSrcBal, AccountID: srcItem.AccountID, TransferID: transferID}
    if _, err := txRepo.Create(r.Context(), withdraw); err != nil {
        log.Printf("withdrawal transaction error: %v", err)
        http.Error(w, "failed to create withdrawal", http.StatusInternalServerError)
        return
    }
    // Create deposit transaction.
    deposit := domain.Transaction{Date: dt, Memo: memo, Amount: amt, Category: "deposit", LineItemID: dst, LineItem: dstItem.Name, LineItemBalance: newDstBal, AccountID: dstItem.AccountID, TransferID: transferID}
    if _, err := txRepo.Create(r.Context(), deposit); err != nil {
        log.Printf("deposit transaction error: %v", err)
        http.Error(w, "failed to create deposit", http.StatusInternalServerError)
        return
    }

    // Persist the new balances.
    if err := txRepo.UpdateLineItemBalance(r.Context(), src, newSrcBal); err != nil { … }
    if err := txRepo.UpdateLineItemBalance(r.Context(), dst, newDstBal); err != nil { … }

    // Redirect as before.
    redirect := fmt.Sprintf("/line-items/%s", src)
    http.Redirect(w, r, redirect, http.StatusSeeOther)
}

// helper to treat a nil *float64 as 0.
func balanceValue(b *float64) float64 {
    if b == nil {
        return 0
    }
    return *b
}
```

### 5.3 Mock `TransactionRepo` for tests (excerpt)
```go
type mockTransactionRepo struct {
    CreateFn                func(context.Context, domain.Transaction) (string, error)
    GetLineItemFn           func(context.Context, string) (domain.LineItem, error)
    UpdateLineItemBalanceFn func(context.Context, string, float64) error
}

func (m *mockTransactionRepo) Create(ctx context.Context, tx domain.Transaction) (string, error) {
    if m.CreateFn != nil {
        return m.CreateFn(ctx, tx)
    }
    return "", nil
}
func (m *mockTransactionRepo) GetLineItem(ctx context.Context, id string) (domain.LineItem, error) {
    return m.GetLineItemFn(ctx, id)
}
func (m *mockTransactionRepo) UpdateLineItemBalance(ctx context.Context, id string, bal float64) error {
    return m.UpdateLineItemBalanceFn(ctx, id, bal)
}
```

## 6. Error Handling and Edge Cases

| Situation | Handling |
|-----------|----------|
| Missing or malformed form fields | Return `400 Bad Request` (already implemented).
| Source or destination line‑item lookup fails | Return `400 Bad Request` with a clear message; log the error.
| Transaction creation fails after the `Transfer` has been inserted | Log the error and return `500 Internal Server Error`. The stubbed `TransferRepository` does not support roll‑back; in a real DB this would be wrapped in a transaction.
| Balance underflow (negative balance) | No explicit guard – the same behaviour as the existing transaction handler (it allows negative balances). If business rules change, add validation before creating the withdrawal transaction.
| Duplicate `transfer_id` on existing rows | The `transfer_id` column is a plain string; we simply store the generated transfer UUID. Uniqueness is ensured by the UUID generation.

## 7. Testing Requirements

1. **Update `cmd/handlers/transfers_test.go`**
   - Add a mock `TransactionRepo` as described.
   - Extend `TestTransferCreateSuccess` to verify:
     * `Insert` on the `TransferRepo` is called once.
     * `Create` on the `TransactionRepo` is called twice.
     * `UpdateLineItemBalance` is called twice with the correct new balances.
   - Add a new test case for a failure in creating the withdrawal transaction (mock `CreateFn` to return an error) and assert that the response is `500` and that the redirect does **not** happen.
2. **Run all existing tests** to ensure no regressions.
3. **Static analysis** – `go vet ./...` and `gofmt -s -w .` must pass.

## 8. Acceptance Criteria

- **Functional**: Submitting the transfer form creates a `Transfer` record **and** two `Transaction` records with matching `transfer_id` values.
- **Balance updates**: The source line‑item balance is decreased by the transfer amount; the destination line‑item balance is increased.
- **Redirect**: After successful creation, the user is redirected to `/line-items/<source-id>` (unchanged).
- **Error handling**: All validation errors return `400`; any repository error returns `500` with a logged message.
- **Compilation**: `go build ./...` succeeds.
- **Static checks**: `go vet ./...` reports no issues; `gofmt -s -w .` results in no diffs.
- **Tests**: Updated transfer tests pass, and the full test suite (`go test ./...`) passes.
- **No side effects**: No other files are modified beyond those listed; no new production files are introduced.

## 9. Outstanding Questions and Assumptions

1. **`TransferID` field on `Transaction`** – The `domain.Transaction` struct does not currently contain a `TransferID` field. The specification assumes we can add it safely. If adding a field is prohibited, we could store the ID in the `Category` or `Memo` as a workaround, but the clean solution is to extend the struct and DB schema.
2. **Database schema migration** – Adding a `transfer_id` column to `checkbook_transactions` may require a migration. The current repository already references that column in its SQL (see `transaction_repo.go`), so we assume the column exists.
3. **Atomicity** – The stub repositories do not support transactions. In production we would wrap the whole operation in a DB transaction; for now we accept the best‑effort approach.
4. **Balance nil handling** – If a line‑item has a `nil` balance, we treat it as `0`. This mirrors the existing transaction creation logic.
5. **Testing of DB side effects** – The spec does not require integration tests against a real DB; unit tests with mocks are sufficient.

---
*Specification prepared for hand‑off to the implementation agent.*