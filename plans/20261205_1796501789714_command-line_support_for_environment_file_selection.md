# Implementation Specification: command-line support for environment file selection

## 1. Objective
Add support for selecting a custom `.env` file via a positional command‑line argument when launching the Checkbook Go application. The application must load the specified environment file **before** any configuration-dependent components (DB config, migrations, router, etc.) are initialised. If no argument is supplied the default `.env` file is used. Errors loading the file must cause the program to exit with a clear message. Startup scripts (`start.sh` and the Makefile) must be updated to forward any argument to the Go binary.

## 2. Existing Architecture and Relevant Code
- **`cmd/main.go`** – Entry point. Currently calls `db.Load()` which internally calls `config.Load()` (which loads the default `.env` via `godotenv.Load()`). Later it also calls `config.Load()` again (line 125) which is now redundant.
- **`internal/config/config.go`** – Provides `Load()` that loads the default `.env` file using `github.com/joho/godotenv`.
- **`internal/db/config.go`** – Calls `config.Load()` before reading DB‑related env vars.
- **`start.sh`** – Simple wrapper that runs `make run`.
- **`Makefile`** – `run` target executes `go run ./cmd/main.go` with no arguments.
- The project already depends on `github.com/joho/godotenv` (see `go.mod`).

## 3. Required Changes
### 3.1 Files to Modify
| File | Change | Reason |
|------|--------|--------|
| `cmd/main.go` | 1. Parse `os.Args` for an optional env‑file path. 2. Load the env file *before* `db.Load()` using `godotenv.Load(path)`. 3. Replace the existing `config.Load()` call at line 125 with a no‑op comment or remove it. 4. Add import for `github.com/joho/godotenv`. | Enables custom env‑file selection and ensures loading occurs early. |
| `internal/config/config.go` | No functional change required, but add a comment noting that `Load()` loads the default `.env` only. | Documentation only. |
| `start.sh` | Change the script to forward any arguments to the Makefile target, e.g., `exec make run ARGS="${@}"` or invoke `go run` directly with `"$@"`. | Allows `./start.sh .env.test` to work. |
| `Makefile` | Modify `run` target to accept an optional `ARGS` variable and forward it to `go run`, e.g., `go run ./cmd/main.go $(ARGS)`. | Enables `make run ARGS=.env.test` and supports the updated `start.sh`. |

### 3.2 Files to Create
None. All required functionality can be added by modifying existing files.

## 4. Implementation Plan
1. **Update `cmd/main.go`**
   - At the very start of `main()`, insert:
     ```go
     envPath := ".env"
     if len(os.Args) > 1 {
         envPath = os.Args[1]
     }
     if err := godotenv.Load(envPath); err != nil {
         log.Fatalf("failed to load env file %s: %v", envPath, err)
     }
     ```
   - Ensure this block executes **before** `cfg := db.Load()`.
   - Add `"github.com/joho/godotenv"` to the import list.
   - Remove or comment out the second call `config.Load()` (line 125) because the env file is already loaded.
2. **Adjust `start.sh`**
   - Replace the static `make run` invocation with a forwarding call:
     ```bash
     exec make run ARGS="${@}"
     ```
   - This passes any arguments given to the script into the Makefile.
3. **Modify `Makefile`**
   - Change the `run` recipe to:
     ```make
     .PHONY: run
     run:
      	go run ./cmd/main.go $(ARGS)
     ```
   - `$(ARGS)` will be empty when no argument is supplied, preserving existing behaviour.
4. **Add documentation comment** in `internal/config/config.go` noting the default‑only behaviour of `Load()`.
5. **Run `go fmt`** on the modified files to satisfy formatting conventions.

## 5. Code Samples and Technical Details
### `cmd/main.go` (excerpt after changes)
```go
package main

import (
    "bytes"
    "context"
    "database/sql"
    "fmt"
    "html/template"
    "log"
    "net/http"
    "os"
    "path/filepath"
    "strconv"
    "time"

    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/jlcampbell1991/campbell-checkbook-go/cmd/handlers"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/config"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/db"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
    "github.com/joho/godotenv"
)

func main() {
    // ---------------------------------------------------------------------
    // 1. Load environment file (custom or default) before any other init.
    // ---------------------------------------------------------------------
    envPath := ".env"
    if len(os.Args) > 1 {
        envPath = os.Args[1]
    }
    if err := godotenv.Load(envPath); err != nil {
        log.Fatalf("failed to load env file %s: %v", envPath, err)
    }

    // Load DB configuration from environment (already loaded above).
    cfg := db.Load()
    // ... rest of existing main unchanged ...

    // NOTE: The original call to config.Load() (line 125) has been removed because
    // the environment is already loaded.
}
```
### `Makefile`
```make
.PHONY: run
run:
	go run ./cmd/main.go $(ARGS)
```
### `start.sh`
```bash
#!/usr/bin/env bash
source ${HOME}/.bashrc

cd /home/jcampbell/go/campbell-checkbook-go
exec make run ARGS="${@}"
```

## 6. Error Handling and Edge Cases
- **Missing file**: `godotenv.Load` returns an error; we `log.Fatalf` with a message that includes the path and the underlying error, causing a non‑zero exit.
- **Empty argument**: If the user passes an empty string (`""`), it will be treated as a path; the load will fail and the program will exit – this is acceptable because the user explicitly requested it.
- **No argument**: Defaults to `.env`; behaviour identical to current implementation.
- **Subsequent `config.Load()` call**: Removed to avoid a second load that could silently ignore the custom file.
- **Start script / Makefile**: Forwarding arguments ensures the same behaviour when the app is launched via scripts.

## 7. Testing Requirements
1. **Unit test for env loading** (optional): Add a test that invokes a helper function (if created) to load a temporary env file and asserts that required variables are set. Not mandatory for the grooming spec.
2. **Integration test** (existing test suite) should run unchanged; ensure that running `go test ./...` still passes.
3. **Manual verification steps** (to be performed by the implementing agent or developer):
   - Run `go run ./cmd/main.go` with no args – application starts using `.env` (existing behaviour).
   - Create a temporary file `test.env` with a distinct `PORT` value, run `go run ./cmd/main.go test.env` – verify server starts on the specified port.
   - Run `./start.sh test.env` – ensure the same behaviour.
   - Run `make run ARGS=test.env` – ensure the same behaviour.
   - Attempt to run with a non‑existent file (`go run ./cmd/main.go missing.env`) – program should exit with a clear error message and non‑zero status.
4. Ensure `go vet ./...`, `go test ./...`, and `gofmt -s -w .` all succeed after changes.

## 8. Acceptance Criteria
- [ ] Application accepts an optional positional argument for the env file.
- [ ] When argument is omitted, default `.env` is loaded (existing behaviour unchanged).
- [ ] When a valid file path is provided, that file is loaded **before** any DB or router initialisation.
- [ ] Loading a non‑existent or unreadable file causes the program to exit with a clear `log.Fatalf` message and non‑zero status.
- [ ] `start.sh` forwards arguments to the Go binary.
- [ ] `make run` target accepts an `ARGS` variable and forwards it to `go run`.
- [ ] All existing tests pass (`go test ./...`).
- [ ] Code passes `go vet` and `gofmt` (no lint errors).
- [ ] No other functionality is altered.

## 9. Outstanding Questions and Assumptions
- **Assumption**: The project does not already have a custom CLI parsing library; adding a simple `os.Args` check is sufficient.
- **Assumption**: No other part of the code calls `config.Load()` after `main()` starts (the only calls are in `db.Load()` and the removed line 125). If additional calls exist, they will harmlessly attempt to load the default `.env` again, which is fine because the required variables are already set.
- **Question**: Should the script also propagate arguments when using `go run ./cmd/main.go` directly (i.e., via `make run`)? The proposed Makefile change handles this.
- **Question**: Do we need to update any documentation (README) to reflect the new CLI usage? Not required for the specification but can be done later.