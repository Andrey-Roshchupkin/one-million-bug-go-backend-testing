FROM golang:1.25-alpine

RUN apk add --no-cache wget

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

EXPOSE 3000

CMD ["go", "run", "./cmd/server/main.go"]

