# Architecture

## Layers

transport
    ↓
application
    ↓
domain
    ↑
infrastructure

## Modules

- auth
- wallet
- transfer
- ledger
- outbox

## Infrastructure

- PostgreSQL: source of truth
- Redis: rate limiting / temporary infrastructure state
- pgx: PostgreSQL driver
- sqlc: generated database access

## Financial rules

PostgreSQL is authoritative for all financial state.

Redis must never contain authoritative wallet balances.

Money is represented using integer minor units.

Example:

USD 12.34 = 1234 minor units

Every completed transfer must produce balanced ledger entries.

Debit total must equal credit total.

Transfers must be idempotent.

Financial mutations must happen in PostgreSQL transactions.

The outbox event must be inserted in the same transaction as the
financial mutation.
