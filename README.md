# Orderly

Orderly is a multi-tenant order management SaaS built on [Laravel for Go](https://laravel.com/go/docs). Teams create a workspace, invite members, manage customers and products, place orders, record payments, issue invoices, and review sales reports — all in one app.

## Features

- **Workspaces and roles** — every customer, product, order, and invoice belongs to a workspace. Members are `owner`, `admin`, or `member`.
- **Customers** — searchable directory with per-workspace unique email addresses.
- **Products and inventory** — SKUs, prices, stock levels, active/inactive state, and low-stock visibility.
- **Orders** — line items with snapshotted prices, server-computed totals, sequential order numbers, and an activity timeline.
- **Payments** — partial or full payments, automatic promotion to paid, and voiding that reopens the order.
- **Invoices** — sequential per workspace, printable as a standalone document that can be saved as PDF.
- **Dashboard and reports** — revenue, order counts, top products, and daily revenue for 7/30/90-day ranges.
- **CSV exports** — orders and customers.
- **Tenant isolation** — every workspace URL is scoped to `/w/{workspace-slug}`; cross-tenant lookups return `404`.

## Stack

- Go 1.27 + [Laravel for Go](https://laravel.com/go/docs) (`go.laravel.com`)
- PostgreSQL
- Inertia v3 + React 19 + TypeScript
- Tailwind CSS 4
- Vite Plus (`vp`)

## Requirements

- Go 1.27+
- Node.js 22.18+, 24.11+, or 26+
- PostgreSQL running locally

## Getting started

```bash
cp .env.example .env

# Set APP_KEY and your PostgreSQL connection
go run . key:generate
# edit DATABASE_URL in .env, for example:
# DATABASE_URL=postgres://postgres@127.0.0.1/orderly

# Create the schema and demo data
go run . migrate --seed

# Install frontend dependencies and start everything
npm install
npm run dev
```

Open <http://localhost:8000>.

`npm run dev` starts the Go server with Air, the queue worker, and Vite together. If the `laravel` CLI is installed, you can replace `go run . <command>` with `laravel <command>`.

### Demo account

The seeder creates a workspace named **Acme Supply** with customers, products, orders, payments, and an invoice.

```text
Email:    test@example.com
Password: password
```

## Roles

| Capability | Member | Admin | Owner |
| --- | :---: | :---: | :---: |
| View workspace data, reports, exports | ✓ | ✓ | ✓ |
| Create and update customers | ✓ | ✓ | ✓ |
| Delete customers | | ✓ | ✓ |
| Manage products | | ✓ | ✓ |
| Create orders | ✓ | ✓ | ✓ |
| Edit, cancel, and fulfill orders; record/void payments; issue invoices | | ✓ | ✓ |
| Manage workspace settings and members | | | ✓ |

## Order lifecycle

```text
pending ──payment covers total──▶ paid ──fulfill──▶ fulfilled
   │                                 │
   └──────────── cancel ─────────────┴──▶ cancelled
```

- Stock is reserved atomically when an order is placed and restored when it is cancelled.
- Payments are recorded in minor units; the order becomes paid automatically once payments cover the total.
- Line items are immutable after placement — cancel and re-place an order to change them.
- Money is stored as integer cents with a single currency per workspace (fixed at creation).

## Invoices and printing

Invoices are generated from an order and numbered per workspace (`INV-00001`). The **Print / Save PDF** button opens a standalone, server-rendered document:

```text
/w/{workspace}/invoices/{invoice}/print
```

Append `?auto=1` to open the print dialog automatically. The page is independent of the React bundle and uses a fixed print layout, so it works with any browser print settings.

## Project layout

| Path | Purpose |
| --- | --- |
| `bootstrap/app.go` | Application wiring, middleware, shared Inertia props |
| `routes/web.go` | Web routes and workspace-scoped route groups |
| `handlers/<resource>/` | Resource handlers (`Index`, `Show`, `Store`, …) |
| `actions/` | Multi-step domain operations and transactions |
| `models/` | Models, relationships, and enums |
| `policies/` | Role-based authorization abilities |
| `middleware/tenant/` | Workspace resolution and membership context |
| `database/migrations/` | Schema migrations |
| `database/factories/` | Test and seed factories |
| `database/seeders/` | Demo data |
| `resources/js/pages/` | Inertia page components |
| `resources/js/layouts/` | App, auth, and workspace layouts |
| `resources/js/components/` | Shared UI components |
| `resources/views/invoices/print.html` | Standalone invoice print document |
| `tests/feature/` | End-to-end feature tests |

## Commands

| Command | What it does |
| --- | --- |
| `npm run dev` | Run the Go server, queue worker, and Vite together |
| `npm run build` | Build production frontend assets |
| `npm run types:check` | Type-check the frontend |
| `npm run check` | Lint, format check, and type-check |
| `npm run check:fix` | Fix formatting and lint issues |
| `go test ./...` | Run all Go tests |
| `go test ./tests/feature -run Orders` | Run matching feature tests |
| `go vet ./...` | Vet Go packages |
| `gofmt -w .` | Format Go code |
| `go run . migrate` | Run pending migrations |
| `go run . migrate:fresh --seed` | Rebuild the database and seed demo data |
| `go run . db:seed` | Run seeders only |
| `go run . serve` | Serve without Air |

> `migrate:fresh` drops every table in the configured database. Use it only against a local development database.

## Testing

Feature tests use the application's database and `laraveltest.RefreshDatabase`, so PostgreSQL must be running and `DATABASE_URL` must point at a test-safe database.

```bash
go test ./...
```

## Notes and non-goals

- No tenant subscription billing or Stripe integration.
- No tax, shipping, discounts, refunds, or partial returns.
- No email notifications or server-generated PDF library; invoices use the browser's print-to-PDF.
- Workspace currency and role names are fixed (`USD` by default; `owner`/`admin`/`member`).

## License

Based on the Laravel for Go starter. Released under the [MIT license](https://opensource.org/licenses/MIT).
