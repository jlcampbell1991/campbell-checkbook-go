# Implementation Specification: Transactions Still Broken

## 1. Objective
Identify why the **/transactions** endpoint returns an empty list (or no visible rows) and provide a concrete implementation plan to fix the issue so that transactions are correctly displayed in the UI.

## 2. Existing Architecture and Relevant Code
| Component | Path | Role |
|-----------|------|------|
| HTTP handler | `cmd/handlers/transactions.go` | Parses `page` query param, calls `transactionRepo.Index`, renders `views/transactions/index.tmpl` via `tmpl.ExecuteTemplate` |
| Repository interface | `cmd/handlers/transactions.go` (package‑level var) | `Index(page int) ([]domain.Transaction, error)` |
| DB implementation | `internal/db/transaction_repo.go` | Uses a pgx pool to query `checkbook_transactions` table (fixed page size 100) |
| Domain model | `internal/domain/transaction.go` | `Transaction` struct with JSON tags matching DB columns |
| Templates | `views/transactions/index.tmpl` (includes `{{template "transactionsTable" .}}`) and `views/layouts/transactions_table.tmpl` (defines `transactionsTable`) |
| Main bootstrap | `cmd/main.go` | Loads DB config, creates pgx pool, runs migrations (`db.RunMigrations`), parses all `views/**/*.tmpl`, registers `handlers.InitTransactions(db.NewTransactionRepository(pool), tmpl)` and mounts `GET /transactions` |
| Migrations runner | `internal/db/migrate.go` | Executes all SQL files in `internal/db/migrations` |
| Existing migrations | `internal/db/migrations/000001_list_tables.up.sql` | **Only lists tables; does NOT create any schema** |
| Tests | `cmd/handlers/transactions_test.go` | Uses a mock repository – does **not** hit the real DB |

### Observations
* The only migration present does **not** create the `checkbook_transactions` table (or any other tables). Consequently the production DB started by the application contains no schema, and the SQL in `TransactionRepository.Index` will error with *relation "checkbook_transactions" does not exist*.
* The handler treats any error from `transactionRepo.Index` as an internal‑server error (HTTP 500). In practice the UI may swallow the error and render an empty page, which matches the symptom "still showing no transactions".
* No seed data is present in the repository; even with a proper schema the table would be empty until populated.
* The rest of the application (accounts, line items) likely suffers from the same missing‑schema problem, but the bug report focuses on the transactions page.

## 3. Required Changes

### 3.1 Files to Modify
1. **`internal/db/migrate.go`** – No functional change required, but add a comment reminding maintainers that migrations must create tables before the application starts.
2. **`cmd/main.go`** – No code change needed; it already runs `db.RunMigrations`.
3. **`cmd/handlers/transactions.go`** – Enhance error handling to surface DB‑schema errors in logs for easier debugging (optional, but recommended).

### 3.2 Files to Create
| Path | Responsibility |
|------|----------------|
| `internal/db/migrations/000002_create_transactions.up.sql` | `CREATE TABLE checkbook_transactions ( id TEXT PRIMARY KEY, date DATE NOT NULL, memo TEXT, amount NUMERIC NOT NULL, category TEXT, line_item_id TEXT, line_item TEXT, line_item_balance NUMERIC, reconciled BOOLEAN NOT NULL DEFAULT FALSE, account_id TEXT, location_id TEXT );` |
| `internal/db/migrations/000002_create_transactions.down.sql` | `DROP TABLE IF EXISTS checkbook_transactions;` |
| `internal/db/migrations/000003_seed_transactions.up.sql` | Insert a few realistic rows (use ISO‑8601 dates) so that the UI has data to display during development and testing. |
| `internal/db/migrations/000003_seed_transactions.down.sql` | Delete the seeded rows (`DELETE FROM checkbook_transactions;`). |

*The migration filenames follow the existing numeric prefix pattern.*

## 4. Implementation Plan
1. **Create migration files** (as listed above). Ensure they are placed under `internal/db/migrations/` and that the numeric prefixes are sequential (002, 003).
2. **Run migrations locally** to verify that the `checkbook_transactions` table is created and that the seed rows are inserted without errors.
3. **Start the server** (`make run` or `go run ./cmd`) and navigate to `/transactions`. Confirm that the table now renders rows and that the "Next" pagination link works.
4. **Improve logging** in `cmd/handlers/transactions.go` – when `transactionRepo.Index` returns an error, log the error with context (`log.Printf("transaction repo error: %v", err)`). This assists future debugging without changing the user‑visible response.
5. **Add a unit test** for the real repository (optional but valuable):
   * Use a temporary PostgreSQL instance (or the CI test DB) with the new migrations applied.
   * Call `NewTransactionRepository(pool).Index(0)` and verify that it returns at least the seeded rows.
6. **Update documentation** (README or comment in `internal/db/migrate.go`) to note that migrations now create the required schema.

## 5. Code Samples and Technical Details
### 5.1 Migration – `000002_create_transactions.up.sql`
```sql
CREATE TABLE checkbook_transactions (
    id               TEXT PRIMARY KEY,
    date             DATE NOT NULL,
    memo             TEXT,
    amount           NUMERIC NOT NULL,
    category         TEXT,
    line_item_id     TEXT,
    line_item        TEXT,
    line_item_balance NUMERIC,
    reconciled       BOOLEAN NOT NULL DEFAULT FALSE,
    account_id       TEXT,
    location_id      TEXT
);
```
### 5.2 Migration – `000003_seed_transactions.up.sql`
```sql
INSERT INTO checkbook_transactions (id, date, memo, amount, category, line_item_id, line_item, line_item_balance, reconciled, account_id, location_id)
VALUES
    ('tx1', '2023-01-02', 'Coffee', -3.50, 'Food', 'li1', 'Coffee', -3.50, FALSE, 'acc1', 'loc1'),
    ('tx2', '2023-01-03', 'Salary', 2500.00, 'Income', 'li2', 'Salary', 2500.00, TRUE, 'acc1', 'loc1');
```
### 5.3 Logging enhancement in `transactions.go`
```go
transactions, err := transactionRepo.Index(page)
if err != nil {
    log.Printf("transaction repository error (page=%d): %v", page, err)
    http.Error(w, "internal server error", http.StatusInternalServerError)
    return
}
```
### 5.4 Optional repository test (pseudo‑code)
```go
func TestTransactionRepositoryIndex(t *testing.T) {
    // set up temporary DB, run migrations, obtain pool
    repo := db.NewTransactionRepository(pool)
    txs, err := repo.Index(0)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(txs) == 0 {
        t.Fatalf("expected seeded transactions, got none")
    }
}
```
## 6. Error Handling and Edge Cases
* **Missing table** – after adding the migration, the error will disappear. The additional log line makes the failure mode obvious if the migration is not applied.
* **Empty result set** – the UI already handles an empty slice (renders just the table header). No code change needed.
* **Pagination overflow** – if `page` exceeds the number of rows, the repository returns an empty slice; the "Next" link will still point to the next page, which is acceptable UI behaviour.
* **Database connection failures** – unchanged; `main.go` already aborts on connection errors.

## 7. Testing Requirements
1. **Existing unit test** (`transactions_test.go`) continues to pass – it uses a mock repository and does not depend on DB schema.
2. **Add integration test** (`internal/db/transaction_repo_test.go`) that:
   * Spins up a PostgreSQL container (or uses the test DB configured via env).
   * Runs `db.RunMigrations`.
   * Calls `NewTransactionRepository(pool).Index(0)` and asserts at least one transaction is returned (the seeded rows).
3. **Run `go test ./...`** and ensure all tests pass.
4. **Manual verification** – after `make run`, visit `/transactions` and confirm rows appear.

## 8. Acceptance Criteria
- [ ] The `checkbook_transactions` table exists in the database with the correct columns.
- [ ] At least two transaction rows are present after migrations run (seed data).
- [ ] Visiting `http://localhost:<PORT>/transactions` displays a populated HTML table with the seeded transactions and a functional "Next" pagination link.
- [ ] No runtime panic or 500 error occurs when the page is loaded.
- [ ] Logs contain a clear message if the repository encounters an error (e.g., missing table).
- [ ] All existing tests continue to pass, and the new integration test passes.
- [ ] Documentation/comments are updated to reflect the new migration responsibilities.

## 9. Outstanding Questions and Assumptions
| Question | Assumption |
|----------|------------|
| Are there other tables (accounts, line_items) that also need creation? | The current bug report only mentions transactions, but similar missing‑schema issues likely exist for the other entities. They can be addressed in separate tickets. |
| Should the seed data be environment‑specific (development only) or always present? | For the purpose of fixing the visible‑empty UI, we assume the seed data is acceptable in all environments. It can be removed later if not desired. |
| Is the pagination page size (100) appropriate for the seeded data? | Yes; the seed inserts only a couple of rows, well within the limit. |

---
*This specification is ready to be handed to the implementation agent.*