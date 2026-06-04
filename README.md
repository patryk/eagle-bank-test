# Eagle Bank REST API

A Go-based REST API for Eagle Bank, following the provided OpenAPI specification. This project implements user management, bank account operations, and transaction recording with strict security controls, soft deletes, and currency validation.

## Tech Stack

- **Go 1.22+** — Standard library HTTP routing (`http.ServeMux` with path parameters)
- **PostgreSQL 18** — Relational database via Docker Compose
- **pgx/v5** — PostgreSQL driver with connection pooling
- **goose** — Database migrations
- **golang-jwt/jwt/v5** — JWT authentication
- **golang.org/x/crypto/bcrypt** — Password hashing

### Notable Architecture Choices

- **Flat internal structure**: Handlers directly call DB query helpers, avoiding heavy service/repository layers for a focused test exercise.
- **Store interface**: `internal/store.go` defines a `Store` interface for all database operations, making handlers fully testable via hand-rolled mocks.
- **SQL query constants**: All SQL is extracted into `const` blocks in `internal/db.go` rather than being intermixed with application logic.
- **Standard library routing**: Uses Go 1.22's native `http.ServeMux` with path values — no external router dependency.
- **Soft deletes**: Users and accounts use a `deleted` boolean column. `DELETE` endpoints perform `UPDATE ... SET deleted = TRUE`. All `SELECT` queries filter by `deleted = FALSE`.
- **Transaction protection**: PostgreSQL triggers prevent `DELETE` operations on `users`, `accounts`, and `transactions`, and `UPDATE` on `transactions` at the database level.
- **Currency enforcement**: Account currency is immutable after creation. All transactions must match the account's currency.

## Prerequisites

- Go 1.22 or later
- Docker & Docker Compose

## Running the Application

### 1. Start PostgreSQL

```bash
docker-compose up -d
```

This spins up PostgreSQL 18 with:
- Database: `eaglebank`
- User: `eagle`
- Password: `bank123`
- Port: `5432`

### 2. Run the API

```bash
go run cmd/main/main.go
```

The server will:
1. Wait for PostgreSQL to be ready
2. Run pending goose migrations automatically
3. Start the HTTP server on `http://localhost:8080`

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `DATABASE_URL` | `postgres://eagle:bank123@localhost:5432/eaglebank?sslmode=disable` | PostgreSQL connection string |
| `PORT` | `8080` | HTTP server port |
| `JWT_SECRET` | `your-secret-key-change-in-production` | JWT signing secret |

## Development & Testing

### Unit Tests

Unit tests use a hand-rolled `mockStore` implementing the `Store` interface. All HTTP handlers are tested without touching a real database:

```bash
go test ./internal/... -count=1
```

### Integration Tests

Integration tests spin up a real PostgreSQL-backed server to verify the full end-to-end flow (user creation, login, accounts, transactions, soft deletes):

```bash
docker-compose up -d
go test ./internal/... -tags=integration -count=1 -v
```

These require `docker-compose` running with PostgreSQL ready.

### Mage Targets

A `magefile.go` provides convenient build targets:

| Target | Description |
|--------|-------------|
| `mage test` | Run unit tests (default target) |
| `mage testintegration` | Run integration tests against real DB |
| `mage up` | Start docker-compose, wait for Postgres, run migrations, start API |
| `mage down` | Stop docker-compose services |
| `mage clean` | Stop docker-compose and remove volumes |

### GitHub Actions CI

The `.github/workflows/ci.yml` runs both unit tests and integration tests against a Postgres service container on every push and PR to `main`.

### Authentication
- `POST /v1/auth/login` — Authenticate and receive JWT

### Users
- `POST /v1/users` — Create a new user (public)
- `GET /v1/users/{userId}` — Get user details (self only)
- `PATCH /v1/users/{userId}` — Update user (self only)
- `DELETE /v1/users/{userId}` — Soft delete user (self only, fails if active accounts exist)

### Accounts
- `POST /v1/accounts` — Create a bank account
- `GET /v1/accounts` — List user's accounts
- `GET /v1/accounts/{accountNumber}` — Get account details
- `PATCH /v1/accounts/{accountNumber}` — Update account name/type
- `DELETE /v1/accounts/{accountNumber}` — Soft delete an account

### Transactions
- `POST /v1/accounts/{accountNumber}/transactions` — Deposit or withdraw
- `GET /v1/accounts/{accountNumber}/transactions` — List transactions
- `GET /v1/accounts/{accountNumber}/transactions/{transactionId}` — Get transaction details

## Example API Usage

### Sign Up
```bash
curl -X POST http://localhost:8080/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Jane Doe",
    "address": {
      "line1": "123 High St",
      "town": "London",
      "county": "Greater London",
      "postcode": "EC1A 1BB"
    },
    "phoneNumber": "+447123456789",
    "email": "jane.doe@example.com",
    "password": "SecurePassword123"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "jane.doe@example.com", "password": "SecurePassword123"}'
```

### Create Account
```bash
curl -X POST http://localhost:8080/v1/accounts \
  -H "Authorization: Bearer <YOUR_JWT>" \
  -H "Content-Type: application/json" \
  -d '{"name": "Primary Account", "accountType": "personal"}'
```

### Deposit
```bash
curl -X POST http://localhost:8080/v1/accounts/01XXXXXX/transactions \
  -H "Authorization: Bearer <YOUR_JWT>" \
  -H "Content-Type: application/json" \
  -d '{"amount": 500, "currency": "GBP", "type": "deposit", "reference": "Initial deposit"}'
```

### Withdraw
```bash
curl -X POST http://localhost:8080/v1/accounts/01XXXXXX/transactions \
  -H "Authorization: Bearer <YOUR_JWT>" \
  -H "Content-Type: application/json" \
  -d '{"amount": 100, "currency": "GBP", "type": "withdrawal", "reference": "ATM withdrawal"}'
```

## Error Responses

The API returns structured error responses matching the OpenAPI specification:

- `400 Bad Request` — Validation failures with detailed field-level errors (`BadRequestErrorResponse`)
- `401 Unauthorized` — Missing or invalid JWT
- `403 Forbidden` — Accessing another user's resources
- `404 Not Found` — User, account, or transaction doesn't exist
- `409 Conflict` — Cannot delete user with active bank accounts
- `422 Unprocessable Entity` — Insufficient funds for withdrawal
- `500 Internal Server Error` — Unexpected server errors

## Database Migrations

Migrations are managed by `goose` and located in `migrations/`. They run automatically when the application starts.

To run migrations manually:
```bash
cd migrations
go up
```

The initial migration creates:
- `users` table with soft delete support and partial unique index on email for active users
- `accounts` table with soft delete support
- `transactions` table with a trigger preventing SQL-level deletion

## Project Structure

```
eagle-bank-test/
├── cmd/main/main.go              # Entry point
├── docker-compose.yml            # PostgreSQL container
├── magefile.go                   # Mage build targets (test, up, down)
├── go.mod                        # Go module definition
├── .github/workflows/
│   └── ci.yml                    # GitHub Actions CI
├── internal/
│   ├── auth.go                   # JWT & bcrypt helpers
│   ├── auth_test.go              # Auth unit tests
│   ├── config.go                 # Environment configuration
│   ├── db.go                     # pgx DB helpers & SQL constants
│   ├── handlers_auth.go          # Login handler
│   ├── handlers_users.go         # User CRUD handlers
│   ├── handlers_accounts.go      # Account CRUD handlers
│   ├── handlers_transactions.go  # Transaction handlers
│   ├── handlers_test.go          # HTTP handler unit tests
│   ├── helpers_test.go           # Mock store & test fixtures
│   ├── integration_test.go       # Integration tests (build tag: integration)
│   ├── models.go                 # Structs & validation helpers
│   ├── models_test.go            # Model validation tests
│   └── store.go                  # Store interface for testable handlers
├── migrations/
│   └── 001_initial_schema.sql    # Database schema
└── openapi.yaml                  # Updated API specification
```
