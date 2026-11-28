# Implementation Specification: Transactions Style Error

## 1. Objective

Fix the rendering error on the **/transactions** page caused by malformed HTML in the Go template. The current error is:

```
html/template:content: "<" in attribute name: "\n        <td><a href=\"/line-item"
```

The issue originates from missing closing `>` characters on two `</td>` tags within `views/transactions/layout.tmpl`. The fix must allow the template to parse correctly and render the transactions list without HTML syntax errors.

## 2. Existing Architecture and Relevant Code

- **Handler**: `cmd/handlers/transactions.go` – retrieves transactions, executes the `content` template, then wraps it with the `application.tmpl` layout.
- **Templates**:
  - `views/transactions/index.tmpl` – defines the `content` block and includes `transactionsLayout`.
  - `views/transactions/layout.tmpl` – defines `transactionsLayout` which renders the table rows for each transaction.
- **Domain Model**: `internal/domain/transaction.go` defines the fields used in the template (e.g., `ID`, `Date`, `Memo`, `Amount`, `LineItemID`, `LineItem`, `Reconciled`, etc.).
- **Tests**: `cmd/handlers/transactions_test.go` parses all templates with `ParseGlob("../../views/**/*.tmpl")`. The malformed template currently causes the test suite to fail.
- **Styling**: CSS is in `static/stylesheets/application.css` – unrelated to the parsing error.

The project follows the global Go conventions (gofmt, go vet, go test). All template files are stored under `views/` and referenced via the `*template.Template` instance passed to the handler.

## 3. Required Changes

### 3.1 Files to Modify

| File | Change | Reason |
|------|--------|--------|
| `views/transactions/layout.tmpl` | Add the missing closing `>` on the `</td>` tags at lines that currently read:
```go
<td class="{{IsWithdrawal .Amount}}">{{Format .Amount}}</td
<td class="{{IsWithdrawal .LineItemBalance}}">{{Format .LineItemBalance}}</td
```
Replace them with:
```go
<td class="{{IsWithdrawal .Amount}}">{{Format .Amount}}</td>
<td class="{{IsWithdrawal .LineItemBalance}}">{{Format .LineItemBalance}}</td>
```
| The malformed tags cause `html/template` parsing failures, leading to runtime errors and failing tests.

No other files need modification for this task.

### 3.2 Files to Create

*None.* No new files are required.

## 4. Implementation Plan

1. Open `views/transactions/layout.tmpl`.
2. Locate the two lines with the incomplete `</td` tags (lines 16 and 18 in the current file).
3. Append the missing `>` character to each line so they become proper closing tags.
4. Save the file.
5. Run `gofmt -s -w .` (template files are not Go source, but the repository’s formatting step is still required for any Go files that might be touched – none in this change).
6. Execute the test suite:
   ```bash
   go test ./...
   ```
   - Ensure `cmd/handlers/transactions_test.go` now passes, confirming the template parses correctly.
7. Run `go vet ./...` to verify no new issues were introduced.
8. If any test fails, re‑inspect the template for additional syntax errors.

## 5. Code Samples and Technical Details

**Modified snippet (full context for clarity):**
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
        <td class="{{IsWithdrawal .Amount}}">{{Format .Amount}}</td>
        <td><a href="/line-items/{{.LineItemID}}">{{.LineItem}}</a></td>
        <td class="{{IsWithdrawal .LineItemBalance}}">{{Format .LineItemBalance}}</td>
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
The only changes are the added `>` characters after the two `</td>` tags.

## 6. Error Handling and Edge Cases

- No runtime code changes are needed; the fix is purely syntactic.
- Ensure that the template still compiles after the change; any stray whitespace or missing characters would cause a new parsing error.
- Verify that the `NextURL` link continues to render correctly (tests already check for `/transactions?page=3`).

## 7. Testing Requirements

1. **Unit Test**: `cmd/handlers/transactions_test.go` – already covers template parsing and rendering. After the fix, the test should pass.
2. **Manual Verification** (optional): Run the server (`make run` or `go run ./cmd`) and navigate to `http://localhost:8080/transactions` to confirm the page renders without template errors.

No new tests are required; the existing test validates the essential behavior.

## 8. Acceptance Criteria

- [ ] The template file `views/transactions/layout.tmpl` contains correctly closed `</td>` tags.
- [ ] `go test ./...` runs with **all tests passing**.
- [ ] `go vet ./...` reports **no issues**.
- [ ] The `/transactions` page renders in a browser without panicking or displaying HTML parsing errors.
- [ ] The `task-description.md` file is present at the repository root, non‑empty, and includes all required sections.

## 9. Outstanding Questions and Assumptions

- **Assumption**: No other hidden template syntax errors exist. The test suite will reveal any additional problems.
- **Question**: Should the HTML be further validated for accessibility or styling? This task is scoped strictly to fixing the malformed tags causing the rendering error.