# Bank Vulnerability Model

Educational project demonstrating a logical vulnerability in a simplified bank transaction system.

## Project Structure

```
├── server-fixed/      # Server without the bug (corrected version)
├── server-with-bug/   # Server with intentional bug (for testing)
└── tests/             # Go test suite
```

## Quick Start

### Run Server (Fixed)

```bash
cd server-fixed
docker build -f Dockerfile.full -t bank-bug-server-full .
docker run --rm -p 3000:3000 bank-bug-server-full
```

### Run Server (With Bug)

```bash
cd server-with-bug
docker build -f Dockerfile.full -t bank-bug-server-full .
docker run --rm -p 3000:3000 bank-bug-server-full
```

### Run Tests

```bash
cd tests
docker build -f Dockerfile -t bank-bug-tests .
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock bank-bug-tests
```

## The Bug

When transferring funds to a blocked account:
- **Fixed version**: Returns funds to source, does NOT credit blocked destination
- **Buggy version**: Returns funds to source AND incorrectly credits blocked destination

See individual server READMEs for details.

---

_This is a simplified model for educational purposes only._
