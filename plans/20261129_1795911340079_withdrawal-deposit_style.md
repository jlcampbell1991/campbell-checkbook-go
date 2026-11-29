# Implementation Specification: Withdrawal-Deposit Style

## 1. Objective

Update the transaction list rendering so that the CSS class indicating a *withdrawal* or *deposit* is derived from the `Transaction.Category` field (which contains the literal strings `"withdrawal"` or `"deposit"`) instead of being inferred from the numeric sign of the amount or line‑item balance.

## 2. Existing Architecture and Relevant Code

- **Domain model** – `internal/domain/transaction.go` defines `Transaction` with a `Category string` field.
- **Currency helpers** – `internal/domain/currency.go` provides `IsWithdrawal(v float64) string` that returns a CSS class based on the sign of a float value. This function is used throughout the UI for amount‑based styling (e.g., accounts view).
- **Template function map** – In `cmd/main.go` the template function map registers `Format`, `IsWithdrawal`, and `Value` for use inside the HTML templates.
- **Transaction list template** – `views/transactions/layout.tmpl` renders each transaction row and currently sets the CSS class on the amount and balance cells via `{{IsWithdrawal .Amount}}` and `{{IsWithdrawal .LineItemBalance}}`.
- **Handler** – `cmd/handlers/transactions.go` supplies the slice of `domain.Transaction` objects to the template; no change to the handler is required for this task.
- **Tests** – `cmd/handlers/transactions_test.go` verifies that the handler renders the transaction list and pagination but does not assert CSS class values.

## 3. Required Changes

### 3.1 Files to Modify

| File | Change | Reason |
|------|--------|--------|
| `views/transactions/layout.tmpl` | Replace the `class` attribute expressions on the *Amount* and *Balance* columns from `{{IsWithdrawal .Amount}}` / `{{IsWithdrawal .LineItemBalance}}` to `{{.Category}}`. | The UI must now reflect the `Category` field (`"withdrawal"` or `"deposit"`) rather than the sign of the numeric value. |

### 3.2 Files to Create

No new files are required. The existing template function map already makes `Category` directly accessible in the template because the struct field is exported.

## 4. Implementation Plan

1. **Open `views/transactions/layout.tmpl`.**
2. Locate the two `<td>` elements on lines 16 and 18 that currently use `{{IsWithdrawal .Amount}}` and `{{IsWithdrawal .LineItemBalance}}`.
3. Replace the expression inside the `class` attribute with the transaction's `Category` field:
   ```go
   <td class="{{.Category}}">{{Format .Amount}}</td>
   ...
   <td class="{{.Category}}">{{Format .LineItemBalance}}</td>
   ```
4. Ensure the surrounding template syntax remains unchanged.
5. Run `go test ./...` to confirm that existing tests still pass (they do not depend on the CSS class).
6. Run the application locally (`make run`) and manually verify that the transaction list rows now carry `class="withdrawal"` or `class="deposit"` as appropriate.
7. Run `gofmt -s -w .` (the repository’s go‑conventions require formatting) and `go vet ./...` to satisfy linting requirements.

## 5. Code Samples and Technical Details

**Modified snippet from `views/transactions/layout.tmpl`:**
```gotemplate
{{define "transactionsLayout"}}
<table id="transactions" class="rows">
    <tr>
        <th>Date</th>
        <th>Memo</th>
        <th>Amount</th>
        <th>Line Item</th>
        <th>Balance</th>
        <th>Reconciled</th>
        <th></th>
    </tr>
    {{range .Transactions}}
    <tr class="reconciled-{{.Reconciled}}">
        <td>{{.Date.Format "01-02-2006"}}</td>
        <td><a href="/transactions/{{.ID}}/edit">{{.Memo}}</a></td>
        <td class="{{.Category}}">{{Format .Amount}}</td>
        <td><a href="/line-items/{{.LineItemID}}">{{.LineItem}}</a></td>
        <td class="{{.Category}}">{{Format .LineItemBalance}}</td>
        <td><a href="/transactions/{{.ID}}/toggle-reconciled?reconciled={{.Reconciled}}">{{.Reconciled}}</a></td>
        <td><a href="/line-items/{{.LineItemID}}/transactions/{{.ID}}/delete" onclick="return confirm('Are you sure?')">Delete</a></td>
        {{if ne .AccountID .LocationID}}
        <td><a href="/transactions/{{.ID}}/relocate">Relocate</a></td>
        {{end}}
    </tr>
    {{end}}
</table>
<span><a href="{{.NextURL}}">Next</a></span>
{{end}}
```

No changes to Go code or imports are necessary because the template already receives the full `Transaction` struct.

## 6. Error Handling and Edge Cases

- **Missing or unexpected `Category` value** – If a transaction’s `Category` is empty or contains an unexpected string, the generated HTML will have an empty or unknown class. This mirrors the existing behaviour of `IsWithdrawal` when the sign does not match expectations. No additional error handling is required in the template.
- **Backward compatibility** – Other templates (e.g., account views) continue to use `IsWithdrawal` based on amount sign, so those UI elements retain their current behaviour.

## 7. Testing Requirements

1. **Unit/Integration Tests** – Existing `transactions_test.go` does not assert CSS classes; it remains valid unchanged.
2. **Add a new test** (optional but recommended) that renders the `transactionsLayout` template with a transaction whose `Category` is set to `"withdrawal"` and verifies that the resulting HTML contains `class="withdrawal"` on the amount cell. This test would live alongside the existing handler tests.
3. **Run all tests** with `go test ./...` to ensure nothing breaks.
4. **Manual verification** – Run the server and check the rendered transaction list in a browser to confirm the correct classes appear.

## 8. Acceptance Criteria

- [ ] The `views/transactions/layout.tmpl` file is updated as described.
- [ ] The application builds without compilation errors.
- [ ] `go test ./...` passes all existing tests.
- [ ] Rendering the transaction list shows `<td class="withdrawal">` for transactions where `Category == "withdrawal"` and `<td class="deposit">` where `Category == "deposit"`.
- [ ] No regression in other pages that rely on `IsWithdrawal` (e.g., account view) – they continue to style based on amount sign.
- [ ] Code is formatted (`gofmt -s -w .`) and passes `go vet ./...`.

## 9. Outstanding Questions and Assumptions

- **Assumption:** The `Category` field will always contain one of the two expected literal values (`"withdrawal"` or `"deposit"`). If other values appear, the UI will simply render an unknown class, which is acceptable for now.
- **Question:** Do we need to update any documentation or README that mentions the amount‑based CSS logic? No explicit requirement, but the spec notes the change.