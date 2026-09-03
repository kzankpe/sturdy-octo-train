# Money Flow

Client
  |
  v
HTTP API
  |
  v
Authentication
  |
  v
Transfer application service
  |
  v
PostgreSQL transaction
  |
  +-- lock sender wallet
  |
  +-- lock receiver wallet
  |
  +-- validate balance
  |
  +-- create transfer
  |
  +-- debit sender
  |
  +-- credit receiver
  |
  +-- create ledger entries
  |
  +-- create outbox event
  |
  +-- commit
  |
  v
Outbox worker
  |
  v
External consumers / notifications
