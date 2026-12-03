# Implementation Specification: Pay Days Index Should Be A Table

## 1. Objective
Create a server‑side rendered HTML view for the Pay‑Days index page that displays the list of pay‑days in a **table** rather than the current list of `<div>` elements. The table must include columns for the pay‑day name, total amount, a **Get Paid** action link and a **Deactivate** action link.

## 2. Existing Architecture and Relevant Code
- **Router registration** – `cmd/handlers/payday.go` registers the `/pay-days/` route and renders a body template named `pay_days_body`.
- **Template execution** – The handler builds a data struct `{ Title string; PayDays []domain.PayDay; Body template.HTML }` and renders `application.tmpl` with that data.
- **Domain model** – `internal/domain/payday.go` defines `type PayDay struct { ID, Name string; Total float64; AccountID string; CreatedAt, UpdatedAt time.Time; Active bool }`.
- **Current view** – `views/pay_days/index.tmpl` defines `pay_days_body` as a simple `{{range .PayDays}}<div class="payday">…{{end}}` list of `<div>` elements.
- **HTML helper functions** – The project provides template functions such as `Format` for numbers (used elsewhere). No custom helper is needed for the new table.
- **Styling** – Existing CSS (`static/css/application.css`) already styles tables via generic classes (`.rows`, `.resource-menu`). No new CSS is required for basic table layout.

## 3. Required Changes
### 3.1 Files to Modify
| File | Change | Reason |
|------|--------|--------|
| `views/pay_days/index.tmpl` | Replace the current `pay_days_body` definition with a `<table>`‑based layout that renders a header row and, for each pay‑day, a row containing: <br>• Name linked to `/pay-days/{{.ID}}` <br>• Formatted total (`{{Format .Total}}`) <br>• **Get Paid** link (`/pay-days/{{.ID}}/get-paid`) <br>• **Deactivate** link (`/pay-days/{{.ID}}/deactivate`). | Implements the required UI change. |

### 3.2 Files to Create
_None_ – the existing handler and layout infrastructure are sufficient. No new Go source files or templates are required.

## 4. Implementation Plan
1. **Open `views/pay_days/index.tmpl`.**
2. Locate the `{{define "pay_days_body"}}` block (lines 5‑11).
3. Replace the block with the following content:
```gotemplate
{{define "pay_days_body"}}
<table class="pay-days">
    <tr>
        <th>Name</th>
        <th>Total</th>
        <th></th>
        <th></th>
    </tr>
    {{range .PayDays}}
    <tr>
        <td><a href="/pay-days/{{.ID}}">{{.Name}}</a></td>
        <td>{{Format .Total}}</td>
        <td><a href="/pay-days/{{.ID}}/get-paid">Get Paid</a></td>
        <td><a href="/pay-days/{{.ID}}/deactivate">Deactivate</a></td>
    </tr>
    {{end}}
</table>
{{end}}
```
4. Save the file.
5. Run the project's test suite (`go test ./...`) to ensure no compilation errors were introduced (the change is purely template‑side, so tests should still pass).
6. Run `go vet ./...` and `gofmt -s -w .` to satisfy the project's Go conventions.
7. Manually start the server (`make run` or `go run ./cmd`) and browse to `http://localhost:8080/pay-days` to visually verify the table renders correctly.

## 5. Code Samples and Technical Details
- **Template definition** – The new block completely replaces the old `pay_days_body`. It uses the existing `Format` function for monetary formatting.
- **HTML structure** – A standard `<table>` with a header row. Two empty `<th>` cells are kept to align the action links under the appropriate columns.
- **Links** – Constructed using the PayDay `ID` field, matching the pattern used elsewhere in the codebase (e.g., accounts, transactions).
- **No Go code changes** – The handler already passes `[]domain.PayDay` as `PayDays` to the template, so the new template can access the same fields.

## 6. Error Handling and Edge Cases
- If the `PayDays` slice is empty, the table will render only the header row – this is acceptable UI behavior.
- The `Format` helper already handles zero and negative values; no additional error handling is required.
- Links for **Get Paid** and **Deactivate** point to routes that may not yet exist; they will return a 404 until backend handlers are added. This is intentional and out of scope for the UI change.

## 7. Testing Requirements
- **Unit tests** – No new Go unit tests are required because the change is confined to a template. Existing handler tests (`payday_test.go` if any) should still pass.
- **Template rendering test** – Optionally add a test that parses `index.tmpl` and executes it with a mock `PayDays` slice to assert that the generated HTML contains a `<table>` element and the expected columns. This can be added later if the project adopts template‑level tests.
- **Manual verification** – Run the server and ensure the table displays correctly, with functional links.

## 8. Acceptance Criteria
- [ ] The Pay‑Days index page (`/pay-days`) displays a `<table>` with a header row containing **Name**, **Total**, and two action columns.
- [ ] Each pay‑day appears as a row with:
    - Name linked to `/pay-days/<id>`
    - Formatted total amount
    - **Get Paid** link (`/pay-days/<id>/get-paid`)
    - **Deactivate** link (`/pay-days/<id>/deactivate`)
- [ ] The page renders without runtime template errors.
- [ ] All existing tests (`go test ./...`) pass.
- [ ] `go vet ./...` reports no issues.
- [ ] The source file is formatted with `gofmt`.

## 9. Outstanding Questions and Assumptions
- **Backend routes** – The specification assumes the existence (or future implementation) of `/pay-days/<id>/get-paid` and `/pay-days/<id>/deactivate`. If these routes are not present, the links will 404, which is acceptable for the UI‑only change.
- **Styling** – No custom CSS is required; the generic table styling in the existing stylesheet is assumed sufficient.
- **Internationalisation** – The task does not require localisation of column headers.
- **Empty state** – The UI will show an empty table (header only) when no pay‑days exist; this is considered acceptable.