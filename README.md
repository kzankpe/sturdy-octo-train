# sturdy-octo-train

Money transfer application built with:

- Go
- Gin
- PostgreSQL
- Redis
- pgx
- sqlc
- JWT authentication
- PostgreSQL transactional ledger
- Redis rate limiting
- PostgreSQL outbox
- Background worker

## Architecture

Web Browser ───────┐
                   │
Mobile App ────────┤
                   ▼
              Load Balancer
                   │
                   ▼
                Go API
                /    \
               /      \
        PostgreSQL    Redis
             │
             ▼
        Outbox Worker

PostgreSQL is the source of truth for all financial state.

Redis is used for rate limiting and must never be used as the source of truth for balances or financial transactions.

## Development

Start dependencies:

    docker compose up -d postgres redis

Run API:

    go run ./cmd/api

Run worker:

    go run ./cmd/worker

Run tests:

    go test ./...

Run race detector:

    go test -race ./...
