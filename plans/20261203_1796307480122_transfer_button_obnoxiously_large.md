# Implementation Specification: Transfer Button Obnoxiously Large

## 1. Objective
Reduce the visual size of the **Create Transfer** button on the Transfer creation page and reorder the form fields so that **Amount** appears before **Memo**.

## 2. Existing Architecture and Relevant Code
| Component | Path | Role |
|-----------|------|------|
| Transfer creation HTML template | `views/transfers/add.tmpl` | Renders the **New Transfer** form. Contains the current field order (Date → Memo → Amount) and the submit button.
| Global form button CSS | `static/stylesheets/application.css` | Applies to all `<form> button` elements, setting `width: 100%` and `height: 6em`. This makes the **Create Transfer** button excessively tall.
| Transfer handler (backend) | `cmd/handlers/transfers.go` | Reads the posted form values (`memo`, `amount`, etc.). The handler already expects the fields; changing the UI order does **not** affect server logic.
| Tests | `cmd/handlers/transfers_test.go` and related handler tests | Verify that the handler correctly parses `memo` and `amount`. They do **not** depend on the visual order of fields.

No other files reference the specific ordering of the fields, so the UI change is isolated to the template.

## 3. Required Changes
### 3.1 Files to Modify
1. **`views/transfers/add.tmpl`**
   - Move the **Amount** input block (lines 28‑30) **above** the **Memo** input block (lines 25‑27).
   - Preserve existing IDs, names, and `required` attributes.
   - Update any surrounding `<br/>` markup so the visual flow remains correct.
   - Rationale: The task explicitly requires the amount field to precede the memo field.
2. **`static/stylesheets/application.css`**
   - Change the `height` value for `form button` from `6em` to a more reasonable size (e.g., `2em`).
   - Keep the `width: 100%` rule unchanged.
   - Rationale: Reducing the height to roughly one‑third of the current value satisfies the “about a third of the height it currently is” requirement.

### 3.2 Files to Create
*None.* All required changes are confined to existing files.

## 4. Implementation Plan
1. **Edit `views/transfers/add.tmpl`**
   - Locate the memo block (lines 25‑27) and amount block (lines 28‑30).
   - Cut the amount block and paste it **before** the memo block.
   - Ensure the surrounding `<br/>` tags remain in the same logical positions (i.e., after each input). The final order should be: Date → Amount → Memo.
2. **Edit `static/stylesheets/application.css`**
   - Find the rule `form button { ... height: 6em; ... }` (lines 112‑116).
   - Replace `6em` with `2em` (or another value that is roughly one‑third; `2em` is a clear choice).
3. **Run verification**
   - Execute `go vet ./...` and `go test ./...` to ensure the changes did not break compilation or tests (they should pass unchanged).
   - No Go source files are modified, so only the build step is needed to confirm the project still compiles.
4. **Formatting**
   - The modifications are in non‑Go files; no `gofmt` is required.

## 5. Code Samples and Technical Details
### 5.1 `views/transfers/add.tmpl` (excerpt after change)
```gotemplate
{{define "transfers_add.tmpl"}}
<h2>New Transfer</h2>
<form method="POST" action="/transfers">
    <label for="source_line_item_id">From:</label>
    <select name="source_line_item_id" id="source_line_item_id" required>
      {{range .LineItems}}
        <option value="{{.ID}}" {{if eq .ID $.SourceLineItemID}}selected{{end}}>
          {{.Name}} ({{if .Balance}}{{Format (Value .Balance)}}{{else}}$0.00{{end}})
        </option>
      {{end}}
    </select>
    <br/>
    <label for="dest_line_item_id">To:</label>
    <select name="dest_line_item_id" id="dest_line_item_id" required>
      {{range .LineItems}}
        <option value="{{.ID}}">
          {{.Name}} ({{if .Balance}}{{Format (Value .Balance)}}{{else}}$0.00{{end}})
        </option>
      {{end}}
    </select>
    <br/>
    <label for="date">Date:</label>
    <input type="date" id="date" name="date" value="{{.Today}}" required/>
    <br/>
    <!-- Amount now appears before Memo -->
    <label for="amount">Amount:</label>
    <input type="number" step="0.01" id="amount" name="amount" required/>
    <br/>
    <label for="memo">Memo:</label>
    <input type="text" id="memo" name="memo"/>
    <br/>
    <button type="submit">Create Transfer</button>
</form>
{{end}}
```
### 5.2 `static/stylesheets/application.css` (excerpt after change)
```css
/* Transfer form button styling */
form button {
    width: 100%;
    height: 2em; /* reduced from 6em to ~1/3 of original size */
    font-size: inherit;
}
```
## 6. Error Handling and Edge Cases
- No server‑side logic depends on the visual order of the fields, so changing the template does **not** affect request handling.
- The CSS change applies to *all* form buttons. If other pages rely on the larger button size, the new height may be noticeably smaller. This is acceptable per the task scope; if it becomes a problem, a more specific selector can be introduced later.
- Ensure the `<label for>` attributes continue to match the corresponding input `id` values after reordering (they remain unchanged).

## 7. Testing Requirements
1. **Manual UI verification**
   - Run the application (`make run` or equivalent) and navigate to `http://localhost:8082/transfers/new?line-item-id=…`.
   - Confirm that the **Create Transfer** button is approximately one‑third of its previous height.
   - Verify that the **Amount** field appears above the **Memo** field.
2. **Automated tests**
   - No existing Go tests cover the UI, but the existing handler tests (`cmd/handlers/transfers_test.go`) should still pass because the form field names are unchanged.
   - Run `go test ./...` after the changes to ensure the test suite remains green.

## 8. Acceptance Criteria
- [ ] The **Create Transfer** button’s visual height is reduced to roughly one‑third of its original size (implemented as `height: 2em`).
- [ ] In the transfer creation form, the **Amount** input appears before the **Memo** input.
- [ ] The application builds and all existing tests pass (`go test ./...`).
- [ ] Manual UI inspection confirms the button size and field order adjustments.

## 9. Outstanding Questions and Assumptions
- **Assumption**: No other part of the UI relies on the 6em button height. If a later visual regression is discovered, a more granular CSS selector can be introduced.
- **Question**: Is a specific pixel height preferred over a relative `em` value? The spec says “about a third,” and `2em` satisfies that proportion while remaining responsive.
- **Assumption**: Swapping the memo and amount fields does not require any backend changes because the handler reads the values by name, not by order.

---
*This specification was generated by an OpenCode grooming agent and is ready for implementation by a coding LLM.*