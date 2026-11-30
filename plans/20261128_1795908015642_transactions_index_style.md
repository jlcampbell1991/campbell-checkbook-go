# Implementation Specification: Transactions Index Style

## 1. Objective
Implement the visual styling and formatting requirements for the Transactions index page:
- Use the existing `domain.Format` utility to render currency values (Amount and Balance) with a leading `$` and two decimal places.
- Apply CSS classes `withdrawal` or `deposit` to the **Amount** column based on the sign of the amount using the existing `domain.IsWithdrawal` helper.
- Apply the same `withdrawal`/`deposit` class to the **Balance** column.
- Ensure reconciled rows already have the class `reconciled-true` (the current template already does this).
- No functional changes to the API or data layer are required.

## 2. Existing Architecture and Relevant Code
- **Template Rendering** is performed in `cmd/main.go` where a `template.FuncMap` registers three helpers:
  ```go
  template.New("").Funcs(template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value})
  ```
- The **Transactions index page** is composed of two templates:
  - `views/transactions/index.tmpl` – includes the page header and mounts the layout template.
  - `views/transactions/layout.tmpl` – renders the table of transactions.
- The **Domain utilities** are defined in `internal/domain/currency.go`:
  - `func Format(v float64) string` – formats a float as `$12.34` (negative values are displayed without a minus sign).
  - `func IsWithdrawal(v float64) string` – returns `"withdrawal"` if `v < 0` else `"deposit"`.
- The **Transaction data model** (`internal/domain/transaction.go`) supplies the fields used by the template (`Amount`, `LineItemBalance`, `Reconciled`).

## 3. Required Changes
### 3.1 Files to Modify
| File | Modification | Reason |
|------|--------------|--------|
| `views/transactions/layout.tmpl` | Replace the current Amount and Balance cell rendering with calls to the `Format` and `IsWithdrawal` helpers. | Implements the required currency formatting and CSS class logic. |

### 3.2 Files to Create
*None.* No new source files are needed; the existing template helpers already provide the required functionality.

## 4. Implementation Plan
1. **Open `views/transactions/layout.tmpl`.**
2. Locate the `<td>` elements for the Amount (line 16) and Balance (line 18).
3. Update the Amount cell:
   - Change `class="{{.Category}}"` to `class="{{IsWithdrawal .Amount}}"`.
   - Change the inner value from `{{printf "%.2f" .Amount}}` to `{{Format .Amount}}`.
4. Update the Balance cell:
   - Replace the conditional class `{{if lt .LineItemBalance 0.0}}withdrawal{{end}}` with `class="{{IsWithdrawal .LineItemBalance}}"`.
   - Replace the inner value from `{{printf "%.2f" .LineItemBalance}}` to `{{Format .LineItemBalance}}`.
5. Verify that the reconciled row class (`class="reconciled-{{.Reconciled}}"`) already matches the requirement; no change needed.
6. Save the template.
7. Run the existing unit test `cmd/handlers/transactions_test.go` to ensure the template still parses and the handler returns HTTP 200.
8. Manually run the application (`make run` or `go run ./cmd`) and navigate to `/transactions` to visually confirm:
   - Amount and Balance values are displayed with a leading `$` and two decimals.
   - Positive amounts/balances have the CSS class `deposit`; negatives have `withdrawal`.
   - Reconciled rows have the class `reconciled-true` (or `reconciled-false` for non‑reconciled rows, which is unchanged).

## 5. Code Samples and Technical Details
```gotemplate
{{/* Amount column – use Format and IsWithdrawal */}}
<td class="{{IsWithdrawal .Amount}}">{{Format .Amount}}</td>

{{/* Balance column – use Format and IsWithdrawal */}}
<td class="{{IsWithdrawal .LineItemBalance}}">{{Format .LineItemBalance}}</td>
```
- The `Format` helper ensures a leading `$` and two decimal places.
- The `IsWithdrawal` helper determines the appropriate CSS class based on sign.
- No additional imports are required; the helpers are already registered in `main.go`.

## 6. Error Handling and Edge Cases
- **Nil or zero values:** `Format` safely handles `0` and negative numbers by converting negatives to positive and adding `$`. The CSS class will be `deposit` for `0` (as `IsWithdrawal` returns `deposit`). This matches existing UI expectations.
- **Missing template functions:** The functions are already part of the global template FuncMap; if future changes remove them, the template will fail to parse. The implementation assumes they remain available.
- **HTML escaping:** `Format` returns a plain string; the template engine will HTML‑escape it automatically, which is safe for currency values.

## 7. Testing Requirements
- **Unit Tests:** No changes required to existing tests; they already verify the handler renders without error.
- **Integration/Manual Test:** Run the server and confirm the visual output matches the specification (currency format, CSS classes). Optionally add a new test that parses the rendered HTML and checks for `$` and the expected class names.

## 8. Acceptance Criteria
- [ ] The Amount column displays values as `$12.34` (or `$0.00`) using `domain.Format`.
- [ ] The Balance column displays values as `$12.34` (or `$0.00`) using `domain.Format`.
- [ ] The `<td>` for Amount has class `withdrawal` when the amount is negative, otherwise `deposit`.
- [ ] The `<td>` for Balance has class `withdrawal` when the balance is negative, otherwise `deposit`.
- [ ] Reconciled rows retain the class `reconciled-true` (already present).
- [ ] All existing unit tests pass (`go test ./...`).
- [ ] Manual verification shows the page renders as described.

## 9. Outstanding Questions and Assumptions
- **Assumption:** The existing `domain.IsWithdrawal` and `domain.Format` functions are sufficient for the required display format (they already strip the minus sign for negative values). No further currency localization is needed.
- **Question:** None identified; the task is fully scoped to template changes.