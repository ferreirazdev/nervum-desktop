<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/nervum-logo-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/brand/nervum-logo-light.svg">
    <img alt="Nervum" src="docs/brand/nervum-logo-light.svg" width="280">
  </picture>
</p>

<p align="center">
  <strong>A local-first desktop app for mapping, documenting, and monitoring engineering infrastructure — no server required.</strong>
</p>

<p align="center">
  <a href="#"><img alt="Go" src="https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white"></a>
  <a href="#"><img alt="Wails" src="https://img.shields.io/badge/Wails-v2-DF0000?logo=wails&logoColor=white"></a>
  <a href="#"><img alt="React" src="https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=white"></a>
  <a href="#"><img alt="TypeScript" src="https://img.shields.io/badge/TypeScript-5-3178C6?logo=typescript&logoColor=white"></a>
  <a href="#"><img alt="SQLite" src="https://img.shields.io/badge/SQLite-local--first-003B57?logo=sqlite&logoColor=white"></a>
  <a href="#"><img alt="Status" src="https://img.shields.io/badge/status-active%20development-yellow"></a>
</p>

---

## What this is

**Nervum** helps engineering teams map their systems — services, databases,
queues — and the relationships between them, alongside internal docs,
process flowcharts, ER diagrams, and a lightweight payables ledger.

**Nervum Desktop** is a full rewrite of the original web product
(`nervum-django` + `nervum-ui`, a Django/Ninja + React SaaS) into a single
**native desktop binary** built with **Go, Wails v2, and React** — no
backend to deploy, no database to provision. Every install owns its own
local SQLite database.

This repository is both a working app and a case study in **porting a
multi-tenant web SaaS to a local-first desktop architecture**: replacing a
Postgres-backed REST API with typed Go↔TypeScript function calls, trading
Celery/cron for in-process goroutines, and re-deriving business logic
(billing entitlements, recurring payables, health checks) without a server
to lean on.

## Engineering highlights

- **Typed boundary, no REST layer** — the frontend calls Go directly through
  Wails-generated TypeScript bindings (`wailsjs/go/...`); no HTTP, no JSON
  schema drift between client and server.
- **Local-first by design** — [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite)
  (a pure-Go SQLite driver, no cgo) keeps the binary portable across
  platforms with zero native dependencies; migrations are embedded with
  `embed.FS` and applied on startup.
- **Cron → goroutine** — the entity health-check sweep that used to run as a
  Django management command behind an external cron now runs as a
  `time.Ticker` loop inside the app process, emitting events the UI can
  subscribe to.
- **Idempotent scheduling logic** — the payables module ports the original
  due-date/recurrence math (monthly/yearly clamping, e.g. day 31 falling
  back to the last day of February) with a `UNIQUE(account_id, period)`
  constraint so re-running the materializer never double-books an entry.
- **Tested at the service layer** — business logic (e.g. `internal/auth`)
  is covered by Go tests that exercise the real SQLite path end-to-end
  (register → wrong password rejected → login → session → logout),
  independent of the UI.

## Feature status

| Module | What it does | Status |
|---|---|---|
| 🔐 Auth | Local registration, login, bcrypt-backed sessions | ✅ |
| 🏢 Organizations | Local workspace settings | ✅ |
| 🌐 Environments | Environments (prod/staging/dev) per organization | ✅ |
| 🗺️ Entities & Relationships | System map graph + periodic health checks | ✅ backend / 🚧 canvas UI |
| 💸 Payables | Recurring accounts with automatic entry generation | ✅ |
| 👥 Teams | Teams and granular access roles | 🧩 scaffolded |
| 📄 Docs | Internal Markdown wiki | 🧩 scaffolded |
| 🔀 Flows | Process flowcharts | 🧩 scaffolded |
| 🧬 Schemas | ER diagrams + DDL import | 🧩 scaffolded |
| 🔌 Integrations | GitHub, Google Cloud, Sentry, Jira | 🧩 scaffolded |
| 💳 Billing | Plans and subscription (Stripe) | 🧩 scaffolded |

> ✅ working · 🚧 in progress · 🧩 Go package + DB schema in place, business logic not yet implemented

See **[ROADMAP.md](ROADMAP.md)** for the full migration plan, phase by phase.

## Tech stack

**Backend**
- [Go](https://go.dev/) 1.25+
- [Wails v2](https://wails.io/) — bundles the Go backend and the OS-native webview into a single binary
- SQLite via [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite) (pure Go, no cgo) + [`sqlx`](https://github.com/jmoiron/sqlx)

**Frontend**
- React 19 + TypeScript, Vite
- Tailwind CSS 4, Radix UI (shadcn-style components)
- React Router 7
- `@xyflow/react` (system map canvas), Recharts, React Hook Form + Zod
- Self-hosted Inter / JetBrains Mono (no CDN dependency — this is a desktop app)

## Getting started

Prerequisites: [Go](https://go.dev/dl/) 1.25+, [Node.js](https://nodejs.org/) 20+, and the [Wails CLI](https://wails.io/docs/gettingstarted/installation):

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

Clone and run in dev mode (hot reload for both the Go backend and the frontend):

```bash
git clone <this-repository>
cd nervum-desktop
make dev
```

Build a distributable binary:

```bash
make build
# output in build/bin/
```

See the [`Makefile`](Makefile) for all available targets (`make test`, `make generate`, `make clean`).

## Project structure

```text
nervum-desktop/
├── app.go                  # Wails App struct, bootstrap and lifecycle
├── main.go                 # Entry point, window, service bindings
├── internal/
│   ├── db/                 # SQLite connection + embedded migrations
│   ├── models/              # Shared domain structs
│   ├── auth/                 # Registration, login, sessions
│   ├── organizations/         # Local workspace
│   ├── environments/           # Environments
│   ├── entities/                # System map + health checks
│   ├── payables/                  # Payables ledger
│   └── teams|docs|flows|schemas|integrations|billing|internaladmin/
│       # scaffolded modules: DB schema and Go package in place
└── frontend/
    └── src/
        ├── app/layouts/      # AppLayout, DashboardLayout, AuthLayout, ProtectedRoute
        ├── app/pages/        # One page per route (see ROADMAP.md)
        ├── components/ui/    # Button, card, input, label, badge (Radix + cva)
        └── context/          # AuthContext wired to the real Wails bindings
```

## Roadmap

The full migration plan — architecture decisions, page-by-page parity with
the original `nervum-ui`, and implementation phases — lives in
**[ROADMAP.md](ROADMAP.md)**.

## Contributing

This project is in the early stages of a web-to-desktop migration. Issues
and PRs are welcome, especially on the modules still marked 🧩 in the roadmap.

## License

TBD.
