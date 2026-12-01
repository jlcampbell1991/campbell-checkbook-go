# Implementation Specification: Transfers Form Correction

## 1. Objective

Revise the **New Transfer** UI so that it presents two dropdown selectors – **From** and **To** – containing all **active line items** (displaying each line‑item’s name and current balance). The default selection for **From** must be the line‑item identified by the `line-item-id` query parameter in the request URL. The form should continue to submit the selected `source_line_item_id`, `dest_line_item_id`, `date`, `memo`, and `amount` fields as before.

## 2. Existing Architecture and Relevant Code

| Component | File | Purpose |
|---|---|---|
| Transfer HTTP routes | `cmd/handlers/transfers.go` | Registers `/transfers/new` (GET) and `/transfers/` (POST). Uses a minimal `TransferRepo` interface (Insert, Show). |
| Transfer form template | `views/transfers/add.tmpl` | Renders the new‑transfer form; currently uses a hidden `source_line_item_id` and a text field for destination. |
| Line‑item repository (DB) | `internal/db/line_item_repository.go` | Provides `Show`, `GetTransactions`, `GetPayDayDeposits`, `Insert`, `DeleteTransaction`. No method for listing all active line items. |
| Line‑item domain model | `internal/domain/lineitem.go` | Struct with `ID`, `Name`, `Balance *float64`, `Active` etc. |
| Main server bootstrap | `cmd/main.go` | Instantiates repositories and mounts routes. Currently mounts `TransferRoutes(tmpl, db.NewTransferRepository(pool))`. |
| Mock line‑item repo (tests) | `internal/db/mock_line_item_repo.go` | Used by unit tests; implements the same methods as the real repo but lacks a list method. |
| Transfer tests | `cmd/handlers/transfers_test.go` | Verifies the form contains a hidden source id and that POST validation works. |

The application uses **chi** for routing and **html/template** for rendering. Template functions `Format`, `Value`, etc., are already registered (see `cmd/main.go`).

## 3. Required Changes

### 3.1 Files to Modify

1. **`cmd/handlers/transfers.go`**
   - Extend the `TransferRepo` interface to include a `LineItemRepo` dependency (or accept a separate argument).
   - Add a new `LineItemRepo` interface (or reuse the existing one) with a method `ListActive(ctx context.Context) ([]domain.LineItem, error)`.
   - Change `TransferRoutes` signature to `func TransferRoutes(t *template.Template, tr TransferRepo, liRepo LineItemRepo) chi.Router`.
   - Update route registration to pass both repos to the handler functions.
   - Refactor `newTransferForm` to:
     * Retrieve the `line-item-id` query param.
     * Call `liRepo.ListActive(r.Context())` to obtain all active line items.
     * Build a data struct containing `SourceLineItemID`, `Today`, and `LineItems []domain.LineItem`.
   - Adjust the template execution to use the new data struct.
   - Ensure imports include `github.com/jlcampbell1991/campbell-checkbook-go/internal/domain` and `context`.

2. **`cmd/main.go`**
   - Create a `lineItemRepo := db.NewLineItemRepository(pool)` (already exists for other routes).
   - Update the mounting of transfer routes to pass the line‑item repo:
     ```go
     r.Mount("/transfers", handlers.TransferRoutes(tmpl, db.NewTransferRepository(pool), lineItemRepo))
     ```
   - Adjust any imports if needed.

3. **`views/transfers/add.tmpl`**
   - Replace the hidden input with a **select** for the *From* field:
     ```html
     <label for="source_line_item_id">From:</label>
     <select name="source_line_item_id" id="source_line_item_id" required>
       {{range .LineItems}}
         <option value="{{.ID}}" {{if eq .ID $.SourceLineItemID}}selected{{end}}>
           {{.Name}} ({{if .Balance}}{{Format (Value .Balance)}}{{else}}$0.00{{end}})
         </option>
       {{end}}
     </select>
     ```
   - Add a similar **select** for the *To* field (no pre‑selection):
     ```html
     <label for="dest_line_item_id">To:</label>
     <select name="dest_line_item_id" id="dest_line_item_id" required>
       {{range .LineItems}}
         <option value="{{.ID}}">{{.Name}} ({{if .Balance}}{{Format (Value .Balance)}}{{else}}$0.00{{end}})</option>
       {{end}}
     </select>
     ```
   - Keep the remaining fields (date, memo, amount) unchanged.
   - Ensure the template still defines `{{define "transfers_add.tmpl"}}`.

4. **`internal/db/line_item_repository.go`**
   - Add a new method on `LineItemRepository`:
     ```go
     func (r *LineItemRepository) ListActive(ctx context.Context) ([]domain.LineItem, error) {
         const query = `SELECT id, name, balance FROM checkbook_line_items WHERE active = true ORDER BY name`
         rows, err := r.Pool.Query(ctx, query)
         if err != nil { return nil, err }
         defer rows.Close()
         var items []domain.LineItem
         for rows.Next() {
             var li domain.LineItem
             var bal sql.NullFloat64
             if err := rows.Scan(&li.ID, &li.Name, &bal); err != nil { return nil, err }
             if bal.Valid { li.Balance = &bal.Float64 }
             items = append(items, li)
         }
         return items, rows.Err()
     }
     ```
   - Add this method to the `LineItemRepo` interface used by the transfer handler (see below).

5. **`internal/db/mock_line_item_repo.go`**
   - Extend the mock struct with a `ListActiveFn` field and implement the method:
     ```go
     type MockLineItemRepo struct { ... ListActiveFn func(ctx context.Context) ([]domain.LineItem, error) }
     func (m *MockLineItemRepo) ListActive(ctx context.Context) ([]domain.LineItem, error) {
         if m.ListActiveFn == nil { return nil, nil }
         return m.ListActiveFn(ctx)
     }
     ```
   - This allows tests to inject a deterministic list of line items.

6. **`cmd/handlers/transfers_test.go`**
   - Update the test that checks the new‑transfer form:
     * Provide a mock `LineItemRepo` that returns a slice containing at least two line items (including the one identified by the query param).
     * Expect the rendered HTML to contain a `<select name="source_line_item_id"` with an `<option … selected>` matching the query‑param ID.
     * Also expect a `<select name="dest_line_item_id"` with options for the other line items.
   - Adjust the call to `TransferRoutes` to include the mock line‑item repo.
   - Ensure any imports are updated.

### 3.2 Files to Create

No new files are required; all changes can be made within the existing files listed above.

## 4. Implementation Plan

1. **Add ListActive to repository** – implement in `line_item_repository.go` and mock.
2. **Update interfaces** – extend `TransferRoutes` and related signatures.
3. **Modify main.go** – pass the line‑item repo when mounting transfer routes.
4. **Update transfer handler** – fetch active line items, build template data, and render the new selects.
5. **Revise template** – replace hidden input with two dropdowns, using the supplied data and template helpers (`Format`, `Value`).
6. **Adjust tests** – provide mock line‑item repo, validate presence of selects and selected option.
7. **Run `go test ./...`**, `go vet ./...`, and `gofmt -s -w .` to ensure compliance with global Go conventions.
8. **Verify** that the new form works manually (optional) and that all existing tests still pass.

## 5. Code Samples and Technical Details

### TransferRoutes signature change
```go
func TransferRoutes(t *template.Template, tr TransferRepo, liRepo LineItemRepo) chi.Router {
    r := chi.NewRouter()
    r.Get("/new", func(w http.ResponseWriter, r *http.Request) { newTransferForm(w, r, t, liRepo) })
    r.Post("/", func(w http.ResponseWriter, r *http.Request) { createTransfer(w, r, t, tr) })
    return r
}
```

### newTransferForm data struct
```go
type transferFormData struct {
    SourceLineItemID string
    Today            string
    LineItems        []domain.LineItem
}
```

### MockLineItemRepo addition (excerpt)
```go
type MockLineItemRepo struct {
    // existing fields …
    ListActiveFn func(ctx context.Context) ([]domain.LineItem, error)
}
func (m *MockLineItemRepo) ListActive(ctx context.Context) ([]domain.LineItem, error) {
    if m.ListActiveFn == nil { return nil, nil }
    return m.ListActiveFn(ctx)
}
```

### Template snippet for From select
```gotemplate
<label for="source_line_item_id">From:</label>
<select name="source_line_item_id" id="source_line_item_id" required>
  {{range .LineItems}}
    <option value="{{.ID}}" {{if eq .ID $.SourceLineItemID}}selected{{end}}>
      {{.Name}} ({{if .Balance}}{{Format (Value .Balance)}}{{else}}$0.00{{end}})
    </option>
  {{end}}
</select>
```

## 6. Error Handling and Edge Cases

- **Repository errors**: If `ListActive` returns an error, log it and return HTTP 500.
- **No active line items**: Render the form with an empty select; the POST validation will catch missing selection.
- **Missing or invalid `line-item-id` query param**: Treat as empty string; no option will be pre‑selected.
- **Template rendering failures**: Log and return 500 as current handlers do.
- **Balance nil**: Display `$0.00` using the template logic shown above.

## 7. Testing Requirements

1. **Transfer form rendering test** (`TestTransferNewForm`)
   - Provide a mock line‑item repo returning at least two line items, e.g., IDs `src123` and `dst456`.
   - Request `/new?line-item-id=src123`.
   - Assert the response contains a `<select name="source_line_item_id"` with an `<option value="src123" selected>`.
   - Assert the response contains a `<select name="dest_line_item_id"` with an `<option value="dst456">`.
2. **Transfer creation tests** – unchanged; they continue to work because the POST payload format is identical.
3. **Repository mock tests** – ensure `MockLineItemRepo` implements the new method.
4. Run the full test suite to confirm no regressions.

## 8. Acceptance Criteria

- [ ] The **New Transfer** page displays two dropdowns (From, To) populated with all active line items.
- [ ] The **From** dropdown defaults to the line‑item ID supplied via `?line-item-id=`.
- [ ] Selecting any line item for **To** works; the form submits the same fields as before.
- [ ] All existing transfer‑related tests pass, and the updated form test passes.
- [ ] `go vet ./...`, `go test ./...`, and `gofmt -s -w .` all succeed without errors.
- [ ] No other pages or functionality are altered unintentionally.

## 9. Outstanding Questions and Assumptions

- **Assumption**: “Active” line items are defined by the `active` column in `checkbook_line_items`. The repository query reflects this.
- **Assumption**: Displaying a balance of `$0.00` for nil balances is acceptable.
- **Question**: Should the **To** dropdown exclude the currently selected **From** item? The specification does not require this; both selectors will list all active items, and the POST validation already rejects identical IDs.
- **Question**: Do we need pagination for the list of line items? Current UI expects the full list; the dataset is expected to be reasonably small.

---

*This specification is ready for the implementation agent.*