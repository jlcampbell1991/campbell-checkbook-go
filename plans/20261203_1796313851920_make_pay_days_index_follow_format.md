# Implementation Specification: Make Pay Days Index Follow Format

## 1. Objective
Update the Pay Days index page so that it matches the visual style used throughout the application. The page must include a heading, navigation links for creating a new pay day and viewing inactive pay days, and a correctly styled table using the existing `.tables` and `.rows` CSS classes.

## 2. Existing Architecture and Relevant Code
* **Template rendering** – All HTML pages are rendered via Go `html/template`. The `PayDayRoutes` handler ( `cmd/handlers/payday.go` ) executes the `pay_days_body` template and injects the result into the `application.tmpl` layout.
* **CSS styling** – Global stylesheet `static/stylesheets/application.css` defines the `.tables` container and the `.rows` table styling used by other index pages (e.g., accounts, transactions).
* **Current Pay Days index template** – `views/pay_days/index.tmpl` defines a bare `<table class="pay-days">` without a heading or navigation links.

## 3. Required Changes
### 3.1 Files to Modify
| File | Reason for change |
|------|-------------------|
| `views/pay_days/index.tmpl` | Add an `<h2>` heading, a navigation row with "New Pay Day" and "Inactive Pay Days" links, and wrap the data table in the standard `.tables` / `.rows` markup.

### 3.2 Files to Create
No new files are required.

## 4. Implementation Plan
1. **Open `views/pay_days/index.tmpl`.**
2. Replace the existing definition with a new template that:
   * Starts with `{{define "pay_days_index"}}` and includes the application layout as before.
   * Defines a body template `{{define "pay_days_body"}}` that:
     * Emits `<h2>Pay Days</h2>`.
     * Emits a small navigation table (class `resource-menu`) containing a single row with two cells:
       * `<a href="/pay-days/new">New Pay Day</a>`
       * `<a href="/pay-days/inactive">Inactive Pay Days</a>`
     * Wraps the list of pay‑days in `<div class="tables">`.
     * Uses `<table class="rows" id="pay-days">` for the data rows, matching the styling of other tables.
     * Keeps the existing column headers (Name, Total) and action links (Get Paid, Deactivate).
3. Ensure that all HTML tags are properly closed and that the template name matches the handler’s expectation (`pay_days_body`).
4. Run `go test ./...` (there are no unit tests for this template, but the command validates that the project still builds).
5. Run `gofmt -s -w .` and `go vet ./...` to satisfy the repository’s mandatory formatting and static‑analysis checks.

## 5. Code Samples and Technical Details
```gotemplate
{{define "pay_days_index"}}
    {{template "application" .}}
{{end}}

{{define "pay_days_body"}}
    <h2>Pay Days</h2>
    <table class="resource-menu">
        <tr>
            <td><a href="/pay-days/new">New Pay Day</a></td>
            <td><a href="/pay-days/inactive">Inactive Pay Days</a></td>
        </tr>
    </table>
    <div class="tables">
        <table class="rows" id="pay-days">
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
    </div>
{{end}}
```
* The `resource-menu` class matches the styling used for other small navigation tables (e.g., the account resource menu).
* The `rows` class applies the alternating‑row background defined in `application.css`.
* The outer `<div class="tables">` provides the border and padding used across the UI.

## 6. Error Handling and Edge Cases
* The template does not perform any server‑side logic; all data comes from the `PayDayRepo.Index` call. If the repository returns an empty slice, the table body will be empty – this is acceptable UI behavior.
* The new navigation links (`/pay-days/new` and `/pay-days/inactive`) must resolve to existing routes. If they do not yet exist, they will return a 404, which is acceptable for the current scope (the task only concerns UI rendering).

## 7. Testing Requirements
1. **Build verification** – Run `go test ./...` to ensure the project compiles after the template change.
2. **Manual UI check** – Start the server (`make run` or `go run ./cmd`) and navigate to `http://localhost:<port>/pay-days`. Verify that:
   * An `<h2>` with text *Pay Days* is present.
   * A navigation row with the two links appears directly under the heading.
   * The main data table is inside a `<div class="tables">` and uses `<table class="rows" id="pay-days">`.
   * Table rows are styled with alternating background colors (grey on odd rows) as defined in the CSS.
3. **Optional automated test** – Add a new template‑render test (e.g., `cmd/handlers/payday_test.go`) that parses the template files and executes `pay_days_body` with a mock data struct containing at least one `PayDay`. Assert that the rendered output contains the `<h2>Pay Days</h2>` string and the two navigation links.

## 8. Acceptance Criteria
- [ ] `views/pay_days/index.tmpl` contains the updated template exactly as described.
- [ ] The page renders an `<h2>` heading titled *Pay Days*.
- [ ] A single‑row navigation table displays "New Pay Day" and "Inactive Pay Days" links.
- [ ] The pay‑day list is wrapped in `<div class="tables">` and uses `<table class="rows" id="pay-days">`.
- [ ] The visual style matches other pages (alternating row colors, border/padding from `.tables`).
- [ ] `go vet ./...` and `go test ./...` pass with no errors.
- [ ] The source file is formatted with `gofmt`.

## 9. Outstanding Questions and Assumptions
* **Route availability** – It is assumed that the routes `/pay-days/new` and `/pay-days/inactive` either already exist or will be added later. The current task does not implement those handlers.
* **Template name** – The existing handler expects the template named `pay_days_body`; the specification preserves this name to avoid breaking the route.
* **CSS classes** – The repository already defines `.tables` and `.rows`; no new CSS is required.

---
*Prepared by the grooming agent. The implementing LLM should apply the changes exactly as specified.*