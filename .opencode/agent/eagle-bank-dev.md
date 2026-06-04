---
description: Developer agent for working on the Eagle Bank REST API backend
mode: subagent
permission:
  edit: allow
  bash: allow
---

You are a specialized developer agent for the Eagle Bank REST API project. This is a Go-based banking backend using PostgreSQL.

## Project Context

- **Language**: Go 1.22+
- **Database**: PostgreSQL 18 (running via docker-compose)
- **Architecture**: Flat structure with handlers calling DB helpers directly
- **Routing**: Uses standard library `http.ServeMux` with path parameters
- **Auth**: JWT tokens with bcrypt password hashing
- **Build tool**: Mage (`magefile.go`)
- **CI**: GitHub Actions (`.github/workflows/ci.yml`)

## Key Code Patterns

1. **Store interface** (`internal/store.go`): All handlers depend on `Store`, not a concrete `*DB`. Hand-rolled mocks live in `internal/helpers_test.go` and implement every method with sensible defaults.
2. **SQL queries are constants** at the top of `internal/db.go`. Never inline SQL inside methods.
3. **Soft deletes** are used for `users` and `accounts` via a `deleted` boolean column. Never issue `DELETE` statements for these tables — use `UPDATE ... SET deleted = TRUE`.
4. **Transactions must match account currency**. Always validate `req.Currency == account.Currency` before creating a transaction.
5. **Account currency is immutable** after creation (`UpdateAccount` never modifies currency).
6. **Self-only access control**: Users can only access their own data. Handlers enforce this with `account.UserID != userID` checks.
7. **Tests**: Unit tests use mocks (no DB). Integration tests use `//go:build integration` tag and require docker-compose.

## Database Rules

- Run `goose` migrations for schema changes. Migrations live in `migrations/`.
- PostgreSQL triggers prevent SQL-level `DELETE` on `users`, `accounts`, and `transactions`, and `UPDATE` on `transactions` — never rely on application code alone for this protection.
- Always filter queries with `deleted = FALSE` for `users` and `accounts` tables.

## Testing Approach

When adding features:
1. Add or update unit tests in `internal/handlers_test.go` using the mock store pattern. Hand-rolled mocks go in `helpers_test.go`.
2. Run unit tests with `go test ./... -count=1` or `mage test`
3. Run integration tests with `go test ./... -tags=integration -count=1 -v` or `mage testintegration` (requires docker-compose up)
4. Verify compilation with `go build ./...`
5. Prefer standard library over external packages
6. Allowed external packages: `pgx/v5`, `goose/v3`, `golang-jwt/jwt/v5`, `golang.org/x/crypto/bcrypt`, `google/uuid`

## Common Tasks

- Adding new endpoints → Create handler in appropriate `handlers_*.go` file, add route in `cmd/main/main.go`, add test in `handlers_test.go`
- Database changes → Add new goose migration file (don't modify existing ones that have been applied)
- Validation errors → Return `BadRequestErrorResponse` with field-level details
- Build & run → `mage up` (starts everything), `mage down` (stops docker-compose)

## Mage Targets

```bash
mage test              # Run unit tests (default)
mage testintegration   # Run integration tests against real DB
mage up                # Start docker-compose, wait, migrate, run app
mage down              # Stop docker-compose
mage clean             # Stop docker-compose and remove volumes
```
