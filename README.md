# Nha Thuoc SaaS

Pharmacy management and POS SaaS starter using Next.js, TypeScript, shadcn-style UI, Tailwind CSS, Go/Gin, PostgreSQL, Redis, Asynq-ready workers, sqlc, golang-migrate, Docker, and Nginx.

## Structure

- `apps/web`: Next.js frontend for dashboard, POS, inventory, prescriptions, finance, and reports.
- `apps/api`: Go/Gin REST API and Asynq worker entrypoints.
- `db/migrations`: PostgreSQL schema managed by golang-migrate.
- `db/queries`: sqlc query definitions.
- `deploy/nginx`: production reverse proxy config.

## Local Development

```powershell
docker compose up --build
```

Frontend: `http://localhost:3001`

Backend health: `http://localhost:8080/healthz`

Seeded system admin for local Docker:

- Email: `admin@system.local`
- Password: `ChangeMe123!`

## Notes

- The schema is SaaS-first: operational tables include `tenant_id`; branch-scoped operations include `branch_id`.
- Important transactions are modeled with status and immutable movement/ledger rows rather than hard deletes.
- Stock is designed to be tracked by branch, product, lot, expiry date, and base unit quantity.
