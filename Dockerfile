FROM golang:1.22-alpine AS base
WORKDIR /app

RUN apk add --no-cache git build-base

COPY go.mod go.sum ./
RUN go mod download

COPY . .

FROM golangci/golangci-lint:v1.64-alpine AS lint
WORKDIR /app
COPY --from=base /app /app
RUN golangci-lint run --timeout=10m ./...

FROM base AS test
RUN go test -v -coverprofile=cover.out ./...
RUN go tool cover -func=cover.out

FROM scratch AS test-coverage
COPY --from=test /app/cover.out /cover.out

FROM base AS builder
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/01cloud-payments ./cmd/server/main.go

FROM alpine:3.20 AS final
WORKDIR /app

RUN addgroup -S app && adduser -S app -G app

COPY --from=builder /app/01cloud-payments ./01cloud-payments
COPY --from=builder /app/cmd/server/docs ./docs

USER app
EXPOSE 8080

CMD ["./01cloud-payments"]
