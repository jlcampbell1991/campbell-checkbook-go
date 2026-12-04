# Implementation Specification: Line Items Show Pay Day Deposits

## 1. Objective
Implement a full‑featured Pay Day Deposits table on the **Line Item Show** page (`GET /line-items/{id}`) that matches the required HTML layout. The table must display the Pay Day name, the associated Line Item name, the amount (formatted as currency), and Edit/Delete links for each deposit.

## 2. Existing Architecture and Relevant Code
| Component | File | Purpose |
|-----------|------|---------|
| HTTP router for line items | `cmd/handlers/line_items.go` | Registers `/line-items/{id}` and calls `showLineItem`.
| Show handler | `cmd/handlers/line_items.go` (function `showLineItem`) | Retrieves a `domain.LineItem`, its transactions, and its Pay Day deposits via `LineItemRepo.GetPayDayDeposits` and renders the `line_items_show` template.
| Repository interface | `cmd/handlers/line_items.go` (type `LineItemRepo`) | Provides `Show`, `GetTransactions`, `GetPayDayDeposits`, `DeleteTransaction`.
| DB implementation | `internal/db/line_item_repository.go` | Implements `GetPayDayDeposits` with a SQL query that currently returns only `id`, `line_item_id`, `amount`, `created_at`.
| Domain model | `internal/domain/pay_day_deposit.go` | Defines `PayDayDeposit` with fields `ID`, `LineItemID`, `Amount`, `Date`.
| Template fragment used by line‑item page | `views/pay_days/layout.tmpl` | Renders a simple table of deposits (Date, Amount, Edit, Delete). This fragment is included in `views/line_items/show.tmpl` via `{{template "pay_days_layout" .Deps}}`.
| Pay‑Day Deposit creation UI | `cmd/handlers/pay_day_deposits.go` & related templates | Allows users to add a deposit, but does not affect the display on the line‑item page.

## 3. Required Changes
### 3.1 Files to Modify
1. **`internal/domain/pay_day_deposit.go`**
   * Add optional fields needed for the UI:
   ```go
   type PayDayDeposit struct {
       ID           string    `json:"id"`
       LineItemID   string    `json:"lineItemId"`
+      PayDayID     string    `json:"payDayId,omitempty"`
+      PayDayName   string    `json:"payDayName,omitempty"`
+      LineItemName string    `json:"lineItemName,omitempty"`
       Amount       float64   `json:"amount"`
       Date         time.Time `json:"date"`
   }
   ```
   * The new fields are optional (`omitempty`) so existing code that only sets the core fields continues to compile.
2. **`internal/db/line_item_repository.go`** – Update `GetPayDayDeposits` query and scanning logic:
   * Replace the current query with a join that fetches the Pay Day ID, Pay Day name, and the Line Item name:
   ```go
   const query = `
+   SELECT deps.id, deps.pay_day_id, pd.name, deps.line_item_id, li.name, deps.amount, deps.created_at
+   FROM checkbook_pay_day_deposits deps
+   JOIN checkbook_pay_days pd   ON deps.pay_day_id = pd.id
+   JOIN checkbook_line_items li ON deps.line_item_id = li.id
+   WHERE deps.line_item_id = $1
+   ORDER BY deps.created_at DESC`
   ```
   * Scan into the enriched struct:
   ```go
   var d domain.PayDayDeposit
   var dateStr string
+  var payDayID, payDayName, lineItemName string
   if err := rows.Scan(&d.ID, &payDayID, &payDayName, &d.LineItemID, &lineItemName, &d.Amount, &dateStr); err != nil {
       return nil, err
   }
+  d.PayDayID = payDayID
+  d.PayDayName = payDayName
+  d.LineItemName = lineItemName
   // parse date (same helper as transaction repo)
   if dt, err := parseDate(dateStr); err != nil {
       return nil, err
   } else {
       d.Date = dt
   }
   deps = append(deps, d)
   ```
   * Keep the function signature unchanged (`[]domain.PayDayDeposit, error`). Existing callers will now receive the extra fields populated.
3. **`views/pay_days/layout.tmpl`** – Replace the current simple table with the exact markup required by the task:
   ```gotemplate
   {{define "pay_days_layout"}}
+  <div class='tables'>
+      <h3>Pay Day Deposits</h3>
+      <table class='rows'>
+          <tr>
+              <th>Pay Day</th>
+              <th>Line Item</th>
+              <th>Amount</th>
+              <th></th>
+              <th></th>
+          </tr>
+          {{range .}}
+          <tr>
+              <td><a href="/pay-days/{{.PayDayID}}">{{.PayDayName}}</a></td>
+              <td><a href="/line-items/{{.LineItemID}}">{{.LineItemName}}</a></td>
+              <td class="{{IsWithdrawal .Amount}}">{{Format .Amount}}</td>
+              <td><a href="/pay-day-deposits/{{.ID}}/edit">Edit</a></td>
+              <td><a href="/pay-day-deposits/{{.ID}}/delete" onclick="return confirm('Are you sure?')">Delete</a></td>
+          </tr>
+          {{end}}
+      </table>
+  </div>
   {{end}}
   ```
   * This template now produces the exact HTML snippet shown in the ticket.

### 3.2 Files to Create
No new files are required. All changes are confined to existing files.

## 4. Implementation Plan
1. **Update domain model** – add the three optional fields to `PayDayDeposit`.
2. **Modify repository** – adjust the SQL query, add extra scan variables, populate the new struct fields.
3. **Adjust template** – replace `pay_days/layout.tmpl` with the new markup.
4. **Run `go test ./...`** – ensure existing unit tests still compile (they use the struct but do not rely on the new fields).
5. **Run `gofmt -s -w .`** – format the modified files.
6. **Static analysis** – execute `go vet ./...` (and `golangci-lint` if present) to verify no new issues.
7. **Manual verification** – start the server (`make run`), navigate to a line‑item page that has Pay Day deposits, and confirm the table matches the required HTML.

## 5. Code Samples and Technical Details
*See the code snippets in Section 3.1.*

## 6. Error Handling and Edge Cases
- If the join query returns no rows, the handler will receive an empty slice and render nothing (the surrounding `{{if gt (len .Deps) 0}}` guard already exists in `line_items/show.tmpl`).
- The repository returns any DB error directly; `showLineItem` already logs the error and continues with an empty slice, which is acceptable UI‑wise.
- Adding the optional fields does not affect existing insert logic (`createPayDayDeposit`) because those fields are omitted when constructing a `PayDayDeposit` for insertion.

## 7. Testing Requirements
1. **Unit test for `GetPayDayDeposits`** – extend the existing mock repository test (if any) to verify that the additional fields are populated when the query returns rows.
2. **Template rendering test** – update `cmd/handlers/line_items_test.go` (or add a new test) to render the line‑item page with a populated `Deps` slice and assert that the generated HTML contains the `<div class='tables'>` block and the expected column headers.
3. **Integration test** – optionally spin up a test DB with fixture data containing a Pay Day, a Line Item, and a deposit; request `/line-items/{id}` and verify the response body includes the exact markup.
4. Ensure all existing tests continue to pass.

## 8. Acceptance Criteria
- [ ] The `PayDayDeposit` struct includes `PayDayID`, `PayDayName`, and `LineItemName` fields with JSON tags.
- [ ] `internal/db/line_item_repository.go`’s `GetPayDayDeposits` query returns those fields and populates the struct correctly.
- [ ] `views/pay_days/layout.tmpl` renders the exact HTML snippet shown in the ticket (wrapper `<div class='tables'>`, `<h3>Pay Day Deposits</h3>`, table with five columns, Edit/Delete links with confirm dialog).
- [ ] Running `go test ./...` passes without failures.
- [ ] `go vet ./...` reports no issues.
- [ ] Manual UI check shows the Pay Day Deposits table on a line‑item page, with functional Edit/Delete links.
- [ ] No other pages or tests break due to the changes.

## 9. Outstanding Questions and Assumptions
- The database schema is assumed to contain columns `pay_day_id` (FK to `checkbook_pay_days`) and `created_at` (timestamp) in `checkbook_pay_day_deposits`. The existing repository already selects `created_at`, so we rely on those columns being present.
- It is assumed that the Pay Day name is unique enough for the link text; if duplicate names exist, the link still points to the correct Pay Day ID.
- The existing `IsWithdrawal` and `Format` template functions are assumed to work with the `Amount` field as before.
- No changes are required to the Pay Day Deposit creation flow; the new fields are populated only for read‑only display.