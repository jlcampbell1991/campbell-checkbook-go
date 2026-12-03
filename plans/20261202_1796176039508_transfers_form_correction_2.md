# Implementation Specification: Transfers Form Correction 2

## 1. Objective

Fix the visual layout of the **New Transfer** form:
1. Ensure the **From:** and **To:** fields appear on separate lines (a line break between them).
2. Style the **Create Transfer** button so that it spans the full width of the form and is twice the height of the standard input controls.

## 2. Existing Architecture and Relevant Code

- **Template**: `views/transfers/add.tmpl` renders the new‑transfer form. It currently places the two `<select>` elements back‑to‑back, resulting in the *From* and *To* labels sharing a line.
- **CSS**: Global styles live in `static/stylesheets/application.css`. Input and select elements are styled with a fixed `height: 3em;` and `float: right;`. No explicit button styling exists, so the button uses the browser default size.
- **Handlers**: `cmd/handlers/transfers.go` and its tests (`cmd/handlers/transfers_test.go`) render the template and do not depend on layout details.
- **Tests**: Existing tests verify form rendering (selected option) and form submission logic. They do **not** assert layout or button size, so the changes will not break them.

## 3. Required Changes

### 3.1 Files to Modify

| File | Change | Reason |
|------|--------|--------|
| `views/transfers/add.tmpl` | Insert a `<br/>` (or a clear‑float container) after the closing `</select>` of the *From* field so that the *To* field starts on a new line. | Breaks the two fields onto separate lines as required. |
| `static/stylesheets/application.css` | Add a rule for `form button` (or a more specific selector) to set `width: 100%; height: 6em;` (twice the existing input height of 3em) and optionally `font-size: inherit;`. | Makes the *Create Transfer* button full‑width and double height. |

### 3.2 Files to Create

None. All required functionality can be achieved by editing the two existing files.

## 4. Implementation Plan

1. **Template Update**
   - Locate the line ending the first `<select>` (currently line 11 in the file).
   - After that line, add a `<br/>` (or `<div style="clear: both;"></div>` if clearing the float is needed) before the `<label for="dest_line_item_id">` line.
   - Ensure the added markup does not interfere with existing Go template logic.
2. **CSS Update**
   - Append a new block at the end of `application.css`:
     ```css
     form button {
         width: 100%;
         height: 6em; /* double the 3em input height */
         font-size: inherit;
     }
     ```
   - This rule will apply to the *Create Transfer* button without affecting other buttons (the only button in the form).
3. **Run `gofmt`** on the modified files (the harness will enforce this automatically).
4. **Verification**
   - Run `go test ./...` – existing tests should still pass.
   - Manually start the server (`make run` or `go run ./cmd`) and navigate to `/transfers/new?...` to confirm visual changes:
     * *From* and *To* fields appear on separate lines.
     * The *Create Transfer* button stretches the full form width and is visibly taller (approximately double the height of the input fields).
   - No functional regression should be introduced.

## 5. Code Samples and Technical Details

### Template snippet (after change)
```gohtml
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
    ...
    <button type="submit">Create Transfer</button>
</form>
{{end}}
```

### CSS addition (at end of `application.css`)
```css
form button {
    width: 100%;
    height: 6em; /* double the 3em height used for inputs/selects */
    font-size: inherit;
}
```

## 6. Error Handling and Edge Cases

- Adding a `<br/>` does not affect form submission; no server‑side logic changes are required.
- The new CSS rule targets only `<button>` elements inside a `<form>`; it will not unintentionally style unrelated buttons elsewhere.
- If the float layout of inputs still causes the *To* label to sit beside the *From* select, the `<br/>` combined with `clear: both;` (e.g., `<div style="clear: both;"></div>`) can be used instead. The implementer should test both options and choose the simplest that works across browsers.

## 7. Testing Requirements

1. **Unit / Integration Tests** – No changes required; existing tests must continue to pass.
2. **Manual UI Test** – After implementing, start the application and verify:
   - The *From* and *To* fields are on separate lines.
   - The *Create Transfer* button occupies the full width of the form and is approximately twice as tall as the input fields.
3. **Regression Check** – Run `go test ./...` to ensure no test failures.

## 8. Acceptance Criteria

- [ ] The *From* and *To* fields are visually separated by a line break in the rendered HTML.
- [ ] The *Create Transfer* button spans the full width of the form container.
- [ ] The button height is roughly double the height of the `<input>` and `<select>` elements (i.e., ~6 em).
- [ ] All existing unit and integration tests pass (`go test ./...`).
- [ ] `gofmt` runs cleanly on modified files.

## 9. Outstanding Questions and Assumptions

- **Clearing the float**: The current global CSS floats inputs/selects to the right. If a simple `<br/>` does not fully separate the *To* field, the implementer may need to insert a clearing element (`<div style="clear: both;"></div>`). This is noted in the error‑handling section.
- **Button specificity**: The spec assumes there are no other form buttons that require different styling. If additional buttons exist elsewhere, the selector may need to be refined (e.g., `.transfers-form button`).
- No functional impact on the server‑side code is expected.

---
*Generated by the grooming assistant.*