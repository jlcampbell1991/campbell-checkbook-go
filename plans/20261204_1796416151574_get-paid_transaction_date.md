# Implementation Specification: Get-Paid Transaction Date

## 1. Objective
Modify the **Get Paid** endpoint so that each generated transaction uses the **current server date** (the time when the request is processed) instead of the stored Pay Day deposit date.

## 2. Existing Architecture and Relevant Code
- **Handler registration** lives in `cmd/handlers/payday.go`. The route `/{id}/get-paid` calls `getPaidHandler`.
- `getPaidHandler` iterates over the Pay Day deposits, looks up the related line item, computes a new balance and creates a `domain.Transaction` (see `internal/domain/transaction.go`).
- The current implementation sets the transaction's `Date` field to `d.Date`, where `d` is the `PayDayDeposit` record retrieved from the repository.
- `domain.Transaction` expects a `time.Time` value.
- No other part of the codebase uses the deposit date for transaction creation, so changing this field does not affect other logic.

## 3. Required Changes
### 3.1 Files to Modify
| File | Change | Reason |
|------|--------|--------|
| `cmd/handlers/payday.go` | 1. Add `"time"` to the import block.<br>2. In `getPaidHandler`, replace the line assigning `Date: d.Date` with `Date: time.Now()` (or `time.Now().UTC()` if UTC consistency is desired). | The endpoint must record the transaction date as the moment the user triggers the *Get Paid* action, not the historical Pay Day date. Adding the import is required for the new `time.Now()` call.

### 3.2 Files to Create
None. The change is confined to the existing handler.

## 4. Implementation Plan
1. Open `cmd/handlers/payday.go`.
2. Insert `"time"` into the import list, preserving alphabetical order and existing formatting.
3. Locate the transaction construction block (lines around 142‑154). Change the `Date` field assignment from `d.Date` to `time.Now()`.
4. Run `go vet ./...` and `go test ./...` to ensure no compile‑time errors.
5. Run `gofmt -s -w .` to keep formatting consistent with project conventions.

## 5. Code Samples and Technical Details
```go
// At top of cmd/handlers/payday.go import block
import (
    "bytes"
    "context"
    "fmt"
    "html/template"
    "log"
    "net/http"
    "time" // added

    "github.com/go-chi/chi/v5"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/db"
)
```

Transaction construction snippet after modification:
```go
tx := domain.Transaction{
    Date:            time.Now(), // use current date/time
    Memo:            fmt.Sprintf("Pay Day %s", payDay.Name),
    Amount:          d.Amount,
    Category:        "deposit",
    LineItemID:      d.LineItemID,
    AccountID:       "",
    Reconciled:      false,
    LineItem:        li.Name,
    LineItemBalance: newBal,
}
```
If the project prefers UTC timestamps, replace `time.Now()` with `time.Now().UTC()`.

## 6. Error Handling and Edge Cases
- The handler already returns `500` for repository errors; the date change does not introduce new error paths.
- No additional validation is required because `time.Now()` always returns a valid `time.Time`.
- Ensure the import of `time` does not remain unused; the new usage satisfies the compiler.

## 7. Testing Requirements
- Existing unit tests (`payday_test.go`) continue to pass because they do not inspect the transaction date.
- Add a new unit test (optional for future work) that verifies the `Date` field of created transactions is within a small delta of `time.Now()` when deposits exist. This is **not required** for the current grooming deliverable but is recommended for regression safety.
- Run the full test suite: `go test ./...`.

## 8. Acceptance Criteria
- [ ] `cmd/handlers/payday.go` compiles without errors.
- [ ] The file includes the `time` import and uses `time.Now()` for the transaction `Date`.
- [ ] `go vet ./...` reports no issues.
- [ ] All existing tests pass (`go test ./...`).
- [ ] `gofmt -s -w .` has been run and no formatting warnings remain.

## 9. Outstanding Questions and Assumptions
- **Timezone**: The specification assumes the server’s local time is acceptable. If the application requires UTC, replace `time.Now()` with `time.Now().UTC()`.
- No other code paths rely on the deposit date for transaction creation, so the change is isolated.
- No additional tests are required for this change at present.