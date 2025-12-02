# Bank Bug Server (With Vulnerability)

This is the version of the server that contains a deliberate security vulnerability for educational purposes.

## The Vulnerability

The transfer endpoint (`POST /api/transactions/transfer`) contains a bug where:

1. When transferring to a blocked account, the system correctly returns funds to the source account
2. **However**, it still credits the blocked destination account (creating money out of thin air)

This vulnerability can be exploited by transferring funds to a blocked account, which will result in the destination account receiving funds while the source account gets refunded.

## Installation

```bash
go mod download
```

## Docker Deployment

### Build Docker Image

```bash
docker build -f Dockerfile.full -t bank-bug-server-with-bug .
```

### Run Docker Container

```bash
docker run --rm --name bank-bug-server -p 3000:3000 bank-bug-server-with-bug
```

Контейнер автоматически запустит PostgreSQL и сервер внутри себя.

### Stop Docker Container

```bash
docker stop bank-bug-server
```

## Usage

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
- `POST /api/transactions/transfer` - Transfer funds (contains vulnerability)
- `POST /api/generate-test-data` - Generate test data

## Test Data Structure

The generated test data includes:
- **Users**: Random usernames
- **Accounts**: Mix of debit and investment accounts
- **Cards**: Card numbers for each account
- **Special Case**: The first user's second account is intentionally blocked to demonstrate the vulnerability

## Security Vulnerability Location

The bug is located in `handlers/transactions.go` in the `Transfer` function. Look for the comment `// --- THE VULNERABILITY IS HERE ---`.

_**Disclaimer:** This is a simplified model for educational purposes only. Do not use this code in a production environment._

