# Bank Bug Backend Server

A Node.js/TypeScript backend server with a deliberate security vulnerability for testing purposes.

## Features

- User and account management
- Card-based transactions
- **Deliberate security vulnerability** in the transfer endpoint
- Test data generation capabilities
- Swagger API documentation

## Installation

```bash
npm install
```

## Usage

### Starting the Server

```bash
# Start the server normally
npm start

# Start in development mode with auto-reload
npm run dev

# Start the server and generate test data on startup
npm run start:with-data

# Start in development mode with test data generation
npm run dev:with-data
```

### Generating Test Data

#### Option 1: Command Line Script
```bash
# Generate default test data (5 users, 2 accounts each)
npm run generate-data

# Generate with custom parameters
npx ts-node --esm generateData.ts 10 3 500 5000
# Parameters: [users] [accounts-per-user] [min-balance] [max-balance]
```

#### Option 2: Environment Variables
Set these environment variables to generate test data on server startup:

```bash
export GENERATE_TEST_DATA=true
export TEST_USERS=5
export TEST_ACCOUNTS=2
export TEST_BALANCE_MIN=1000
export TEST_BALANCE_MAX=10000
npm start
```

#### Option 3: API Endpoint
Make a POST request to generate test data:

```bash
curl -X POST http://localhost:3000/api/generate-test-data \
  -H "Content-Type: application/json" \
  -d '{
    "numberOfUsers": 5,
    "accountsPerUser": 2,
    "balanceMin": 1000,
    "balanceMax": 10000
  }'
```

## API Documentation

Once the server is running, visit `http://localhost:3000/api-docs` for interactive Swagger documentation.

## Test Data Structure

The generated test data includes:

- **Users**: Random usernames using Faker.js
- **Accounts**: Mix of debit and investment accounts
- **Cards**: Credit card numbers for each account
- **Special Case**: The first user's second account is intentionally blocked to demonstrate the vulnerability

## Security Vulnerability

The transfer endpoint (`POST /api/transactions/transfer`) contains a deliberate bug where:

1. When transferring to a blocked account, the system correctly returns funds to the source account
2. **However**, it still credits the blocked destination account (creating money out of thin air)

This vulnerability can be exploited by transferring funds to a blocked account, which will result in the destination account receiving funds while the source account gets refunded.

## Database Schema

- `users`: User information
- `accounts`: Account details with balances and status
- `cards`: Card information linked to accounts
- `transactions`: Transaction history

## Development

```bash
# Install dependencies
npm install

# Run in development mode
npm run dev

# Generate test data
npm run generate-data
```
