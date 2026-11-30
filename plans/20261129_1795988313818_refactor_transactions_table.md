# Implementation Specification: Refactor Transactions Table

## 1. Objective
Refactor the HTML table used to display transactions on the **/transactions** page so that the table markup lives in a dedicated, reusable layout template. The new layout must be usable by other pages (e.g., the line‑item show page) without duplication of markup.

## 2. Existing Architecture and Relevant Code
| Component | Path | Role |
|-----------|------|------|
| Transaction handler | `cmd/handlers/transactions.go` | Retrieves a slice of `domain.Transaction` and renders the `content` template which includes the transaction table via `{{template "transactionsLayout" .}}`. |
| Transaction table layout | `views/transactions/layout.tmpl` | Defines `{{define "transactionsLayout"}}` and contains the full `<table>` markup plus a *Next* link. |
| Line‑item show page | `views/line_items/show.tmpl` | Embeds the same table with `{{template "transactionsLayout" .}}`. |
| Transactions index page | `views/transactions/index.tmpl` | Calls `{{template "transactionsLayout" .}}` to render the table. |
| Template rendering pipeline | `cmd/main.go` (router bootstrap) – loads all `*.tmpl` files into a single `*template.Template` instance. |

The project uses Go’s `html/template` package; all templates are parsed together, and each template is identified by its `{{define "name"}}` block.

## 3. Required Changes
### 3.1 Files to Modify
1. **`views/transactions/layout.tmpl`**
   - Replace the current definition of `transactionsLayout` with a thin wrapper that delegates to the new reusable layout.
   - New content:
   ```gotemplate
   {{define "transactionsLayout"}}
   {{template "transactionsTable" .}}
   {{end}}
   ```
   - Rationale: preserves existing handler calls while centralising the table markup.

2. **`views/transactions/index.tmpl`**
   - Update the template to call the new layout directly (optional but recommended for clarity). Change the line `{{template "transactionsLayout" .}}` to `{{template "transactionsTable" .}}`.
   - Rationale: demonstrates reuse of the dedicated layout.

3. **`views/line_items/show.tmpl`**
   - Replace `{{template "transactionsLayout" .}}` with `{{template "transactionsTable" .}}`.
   - Rationale: other modules should reference the reusable layout rather than the page‑specific wrapper.

### 3.2 Files to Create
1. **`views/layouts/transactions_table.tmpl`** (new file)
   - Responsibility: contain the full HTML table markup that was previously in `views/transactions/layout.tmpl`.
   - Content (identical to the original `transactionsLayout` definition, but the template name is `transactionsTable`):
   ```gotemplate
   {{define "transactionsTable"}}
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
           <td class="{{.Category}}">{{printf "%.2f" .Amount}}</td>
           <td><a href="/line-items/{{.LineItemID}}">{{.LineItem}}</a></td>
           <td class="{{if lt .LineItemBalance 0.0}}withdrawal{{end}}">{{printf "%.2f" .LineItemBalance}}</td>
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
   - Integration: because all templates are parsed together, the new file will be automatically available to the existing `*template.Template` instance.

## 4. Implementation Plan
1. **Create the reusable layout** – add `views/layouts/transactions_table.tmpl` with the exact markup from the current `transactionsLayout`.
2. **Adjust the original layout** – edit `views/transactions/layout.tmpl` to become a wrapper that simply includes `transactionsTable`.
3. **Update callers** – modify `views/transactions/index.tmpl` and `views/line_items/show.tmpl` to reference `transactionsTable` directly (optional but aligns with the goal of re‑use).
4. **Run the template parser** – the application loads all `*.tmpl` files; the new file will be picked up automatically.
5. **Verify rendering** – start the server (`make run`), navigate to `/transactions` and a line‑item show page, confirm that the table appears unchanged.
6. **Run project checks** – `go test ./...`, `go vet ./...`, and `gofmt -s -w .` as required by the global Go conventions.

## 5. Code Samples and Technical Details
*See the *Files to Modify* and *Files to Create* sections for the exact template snippets.*

### Template Naming Conventions
- The reusable table is named `transactionsTable` to indicate that it only renders the `<table>` and pagination link.
- The wrapper `transactionsLayout` remains for backward‑compatibility; it simply forwards to `transactionsTable`.

### Import / Build Impact
No Go source files need to be changed; only template files are touched, so the build process is unaffected.

## 6. Error Handling and Edge Cases
- **Missing data**: The template already assumes `.Transactions` and `.NextURL` exist. No code changes are required; existing handlers already provide those fields.
- **Template parsing errors**: Adding a new template file could introduce duplicate definitions. Ensure the new template uses a *new* name (`transactionsTable`) that does not clash with any existing definition.
- **Future callers**: Any new page that wants to render the transaction table should use `{{template "transactionsTable" .}}`.

## 7. Testing Requirements
1. **Template rendering test** (optional but recommended):
   - Add a unit test under `cmd/handlers/transactions_test.go` that parses all templates and executes `transactionsTable` with a mock data struct to ensure no panic and that the generated HTML contains a `<table id="transactions">` element.
2. **Existing tests**: No current tests cover templates; the new test should not break existing ones.
3. **Integration test**: Run the application manually and verify that both the `/transactions` page and the line‑item show page render the table identically to the pre‑refactor state.

## 8. Acceptance Criteria
- [ ] `views/layouts/transactions_table.tmpl` exists and contains the full table markup under the name `transactionsTable`.
- [ ] `views/transactions/layout.tmpl` is reduced to a wrapper that forwards to `transactionsTable`.
- [ ] All references to the old `transactionsLayout` in `views/transactions/index.tmpl` and `views/line_items/show.tmpl` are updated to `transactionsTable` (or deliberately left as wrapper, but the new reusable layout must be demonstrably used by at least one other template).
- [ ] The application builds without compilation errors.
- [ ] `go vet ./...` and `go test ./...` pass.
- [ ] `gofmt -s -w .` reports no changes (i.e., files are formatted).
- [ ] Manual verification shows the transaction table renders correctly on both the `/transactions` page and the line‑item show page.

## 9. Outstanding Questions and Assumptions
- **Assumption**: No other template currently defines a `transactionsTable` name; a search confirms this.
- **Question**: Should the wrapper `transactionsLayout` be kept indefinitely for backward compatibility, or can it be removed after all callers are updated? The specification keeps it for safety, but the team may decide to delete it later.
- **Assumption**: The existing template parsing logic loads all `*.tmpl` files recursively, so placing the new file under `views/layouts/` will be automatically included.
- **Question**: Do we need to update any documentation (README) that mentions the old template name? Not required for the implementation spec.