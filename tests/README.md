# Test Suite

Go test suite for the bank bug server.

## Structure

```
tests/
  ├── tests/
  │   ├── integration/    # Integration tests
  │   ├── e2e/            # End-to-end tests
  │   ├── property/       # Property-based tests
  │   └── concurrent/     # Concurrency tests
  ├── testtools/          # Test helpers and utilities
  ├── testinfra/          # Test infrastructure (DB, containers)
  └── client/             # Generated API client
```

## Quick Start

### Build Test Container

From project root:

```bash
docker build -f tests/Dockerfile -t bank-bug-tests .
```

### Run Tests

Using `.env` file (recommended):

```bash
# Copy env.example to .env and set SERVER_TYPE
cp env.example .env

# Run tests (automatically loads .env)
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock bank-bug-tests
```

Or using environment variable directly:

```bash
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock \
  -e SERVER_TYPE=fixed bank-bug-tests
```

### Local Development

From `tests/` directory:

```bash
go mod download
go test ./tests/...
```

## Environment Variables

Copy `env.example` to `.env` and configure:

```bash
cp env.example .env
# Edit .env and set SERVER_TYPE=fixed or SERVER_TYPE=with-bug
```

The `.env` file is automatically loaded by the test infrastructure.

## Test Types

- **Integration**: Individual endpoint tests
- **E2E**: Full user lifecycle scenarios
- **Property**: Property-based testing with gopter
- **Concurrent**: Race condition and concurrency tests

## Generate API Client

From `tests/` directory:

```bash
cd client
SERVER_TYPE=fixed go run generate.go
```

---

_This is a simplified model for educational purposes only._
