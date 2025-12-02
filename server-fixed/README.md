# Bank Bug Server (Fixed Version)

This is the corrected version of the server without the security vulnerability.

## What Was Fixed

In the original version, when transferring to a blocked account:
1. Funds were correctly returned to the source account
2. **BUG**: Funds were also incorrectly credited to the blocked destination account

In this fixed version:
1. Funds are correctly returned to the source account
2. **FIXED**: The blocked destination account is NOT credited
3. Transaction is properly recorded as "failed"

## Installation

```bash
go mod download
```

## Docker Deployment

### Build Docker Image

```bash
docker build -f Dockerfile.full -t bank-bug-server-full .
```

### Run Docker Container

```bash
docker run --rm --name bank-bug-server -p 3000:3000 bank-bug-server-full
```

Контейнер автоматически запустит PostgreSQL и сервер внутри себя.

### Stop Docker Container

```bash
docker stop bank-bug-server
```

## Local Development

### Starting the Server

```bash
# Start the server normally
go run ./cmd/server/main.go

# Build and run
go build -o server ./cmd/server/main.go
./server
```

### Environment Variables

```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=bank_bug
export DB_SSLMODE=disable
export PORT=:3000
go run ./cmd/server/main.go
```

### Testing Routes with curl

```bash
# Health check
curl http://localhost:3000/api/health

# Generate test data
curl -X POST http://localhost:3000/api/generate-test-data \
  -H "Content-Type: application/json" \
  -d '{
    "number_of_users": 5,
    "accounts_per_user": 2,
    "balance_min": 1000.0,
    "balance_max": 10000.0
  }'

# Get all users
curl http://localhost:3000/api/users

# Create user
curl -X POST http://localhost:3000/api/users \
  -H "Content-Type: application/json" \
  -d '{"username": "test_user"}'

# Get user by ID
curl http://localhost:3000/api/users/1
```

## API Endpoints

- `GET /api/health` - Health check
- `POST /api/users` - Create a new user
- `GET /api/users` - Get all users
- `GET /api/users/:userId` - Get user by ID with accounts and cards
- `POST /api/accounts` - Create account and card
- `GET /api/accounts/:accountId` - Get account by ID
- `GET /api/accounts/card/:cardNumber` - Get account by card number
- `POST /api/transactions/transfer` - Transfer funds (fixed version)
- `POST /api/generate-test-data` - Generate test data

## Comparison with Buggy Version

The key difference is in `handlers/transactions.go`:
- **Buggy version**: Credits blocked destination account after returning funds
- **Fixed version**: Only returns funds to source, does NOT credit blocked destination

_**Disclaimer:** This is a simplified model for educational purposes only. Do not use this code in a production environment._

