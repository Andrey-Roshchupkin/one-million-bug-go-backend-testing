FROM golang:1.25-alpine

# Install Docker CLI for testcontainers (Docker-in-Docker)
RUN apk add --no-cache \
    postgresql-client \
    docker-cli

WORKDIR /app

# Build server-fixed
COPY ../server-fixed/go.mod ../server-fixed/go.sum ./server-fixed/
WORKDIR /app/server-fixed
RUN go mod download
COPY ../server-fixed/ .
RUN go build -o server ./cmd/server/main.go

# Build server-with-bug
WORKDIR /app
COPY ../server-with-bug/go.mod ../server-with-bug/go.sum ./server-with-bug/
WORKDIR /app/server-with-bug
RUN go mod download
COPY ../server-with-bug/ .
RUN go build -o server ./cmd/server/main.go

# Setup tests
WORKDIR /app/tests

# Copy go mod files
COPY tests/go.mod tests/go.sum ./
COPY tests/client/go.mod ./client/

# Download dependencies
RUN go mod download
RUN cd client && go mod download

# Copy source code
COPY tests/ .

# Set default ALLURE_RESULTS_PATH
ENV ALLURE_RESULTS_PATH=/app

# Build test runner
WORKDIR /app/tests
RUN go build -o /usr/local/bin/testrunner ./cmd/testrunner/main.go

# Default command runs tests with summary
WORKDIR /app/tests
CMD ["/usr/local/bin/testrunner"]

