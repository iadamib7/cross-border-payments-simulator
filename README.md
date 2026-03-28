# Cross-Border Payments Simulator

A portfolio-ready distributed payments project that simulates banks and wallets moving money across borders with FX conversion, routing choices, ledger entries, and dashboard analytics.

## What this project demonstrates

- cross-border transfer initiation
- FX quoting between supported currencies
- route selection (cheapest, fastest, balanced)
- double-entry style ledger movements
- settlement status tracking
- metrics dashboard for transfers and volume
- a simple React UI for demos and interviews

## Tech stack

- **Backend:** Go + Gin
- **Frontend:** React + TypeScript + Vite + Recharts
- **Data model:** designed for PostgreSQL, with an included schema
- **Local orchestration:** Docker Compose

## Project structure

```text
cross_border_payments_simulator/
  backend/
    cmd/server/main.go
    internal/api/
    internal/domain/
    internal/fx/
    internal/ledger/
    internal/storage/
    db/schema.sql
  frontend/
    src/
  docker-compose.yml
```

## Run locally

### Option 1: Docker Compose

```bash
docker compose up
```

Then open:
- frontend: http://localhost:5173
- backend: http://localhost:8080

### Option 2: Run manually

Backend:
```bash
cd backend
go mod tidy
go run ./cmd/server
```

Frontend:
```bash
cd frontend
npm install
npm run dev
```

## Demo accounts

- `acct-alex-usd` with USD balance
- `acct-ama-ghs` with GHS balance
- `acct-kofi-gbp` with GBP balance

## Supported currency pairs

- USD/USD
- USD/EUR, EUR/USD
- USD/GBP, GBP/USD
- USD/GHS, GHS/USD
- USD/NGN, NGN/USD
- EUR/GBP, GBP/EUR

## Suggested next upgrades

- replace in-memory storage with PostgreSQL persistence
- add idempotency keys for transfer creation
- add retry queues with Redis or RabbitMQ
- split settlement and routing into separate services
- add authentication and role-based access
- store immutable event logs for replay
- add Prometheus metrics and Grafana dashboards
- add tests for routing, FX, and ledger reconciliation

## Resume-ready talking points

- designed a payment simulator that models FX conversion, routing, and settlement across institutions
- built a Go backend with transfer APIs and ledger posting logic
- created a React dashboard to visualize transfer states and settlement volume
- structured the system for future extension into event-driven microservices
