# Bank Bug Server (With Bug)

Version with intentional vulnerability for educational testing.

## Structure

```
cmd/server/        # Main entry point
internal/
  ├── handler/     # HTTP handlers
  ├── service/     # Business logic (contains the bug)
  ├── repository/  # Data access
  └── model/       # Domain models
docs/              # Swagger documentation
```

## Quick Start

### Docker (Recommended)

The Docker image includes PostgreSQL and automatically sets up the database:

```bash
docker build -f Dockerfile.full -t bank-bug-server-full .
docker run --rm -p 3000:3000 bank-bug-server-full
```

Server runs on `http://localhost:3000`

### Local Development

Requires PostgreSQL running locally:

```bash
# Start PostgreSQL (if not running)
# macOS: brew services start postgresql
# Linux: sudo systemctl start postgresql

# Set environment variables
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=bank_bug
export DB_SSLMODE=disable
export PORT=:3000

# Run server
go mod download
go run ./cmd/server/main.go
```

### Generate Swagger Docs

```bash
swag init --generalInfo ./cmd/server/main.go --output ./docs --parseDependency --parseInternal
```

Docs available at `http://localhost:3000/swagger/index.html`

## The Bug

Located in `internal/service/transaction_service.go`:
- When transferring to a blocked account, funds are returned to source
- **BUG**: Funds are also incorrectly credited to the blocked destination account

## API Endpoints

- `GET /api/health` - Health check
- `POST /api/users` - Create user
- `GET /api/users` - List users
- `GET /api/users/:userId` - Get user with accounts
- `POST /api/accounts` - Create account
- `GET /api/accounts/:accountId` - Get account
- `GET /api/accounts/card/:cardNumber` - Get account by card
- `POST /api/transactions/transfer` - Transfer funds (buggy)
- `POST /api/generate-test-data` - Generate test data

## Environment Variables

For local development (when PostgreSQL is running separately):

```bash
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=bank_bug
DB_SSLMODE=disable
PORT=:3000
```

Note: Docker image sets these automatically.

---

_This is a simplified model for educational purposes only._
