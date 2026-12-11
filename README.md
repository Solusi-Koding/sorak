# SorakLive

Self-hosted event ticketing, virtual waiting room, and QR gate check-in platform for concerts, festivals, stadiums, and live venues. Combines a public event storefront, rush-traffic waiting queue, interactive multi-shape venue seat/zone selection, and QR e-ticket portal with a promoter backoffice for event setup, reusable master venue layouts, gate QR scanner, promo codes, financial settlement, and PDF exports.

The repository keeps `backend/` (Laravel for Go) and `frontend/` (Svelte 5) cleanly separated during development, and compiles them into **one self-contained binary** for production using `//go:embed`.

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Laravel Go](https://img.shields.io/badge/Laravel_Go-v0.3.0-FF2D20?logo=laravel&logoColor=white)](https://github.com/laravel/go)
[![Svelte](https://img.shields.io/badge/Svelte-5-FF3E00?logo=svelte&logoColor=white)](https://svelte.dev)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind_CSS-4-06B6D4?logo=tailwindcss&logoColor=white)](https://tailwindcss.com)
[![SQLite](https://img.shields.io/badge/SQLite-Pure_Go-003B57?logo=sqlite&logoColor=white)](https://sqlite.org)
[![CI](https://github.com/Solusi-Koding/sorak/actions/workflows/ci.yml/badge.svg)](https://github.com/Solusi-Koding/sorak/actions/workflows/ci.yml)
[![License: AGPL v3](https://img.shields.io/badge/License-AGPL_v3-blue.svg)](./LICENSE)

**Demo:** [https://sorak.solusikoding.com](https://sorak.solusikoding.com)

| Event Storefront & Lineup | Multi-Shape Seat & Festival Maps |
|---|---|
| ![Public event storefront showcasing live concerts and featured festivals](./docs/media/landing.png) | ![Interactive stadium tribun and festival box zone selector](./docs/media/venues.png) |

| Promoter Dashboard | Settlement & Financial Reports |
|---|---|
| ![Promoter dashboard with ticket sales, revenue, gate counts, and waiting queue](./docs/media/dashboard.png) | ![Event revenue, production costs, net profit breakdown, and PDF export](./docs/media/finance.png) |

Screenshots show the seeded demo dataset (`make setup`).

---

## Features

- **Public Storefront & High-Traffic Queue**:
  - **Event Discovery** (`/`): browse upcoming concerts, festivals, indoor arena events, and past event photo galleries (`/galeri`).
  - **Virtual Waiting Room Queue**: full-screen admission queue capping active checkout concurrency with FIFO promotion, live position/ETA progress, and demo fast-track simulation.
  - **Contextual Venue Layouts** (`/event/:slug`): supports numbered tribun seats, VVIP arena boxes, and standing festival blocks with promo codes and atomic checkout locking.
  - **E-Ticket & Transfer Portal** (`/cek-tiket`): lookup booking codes, upload payment proof, view pass QR codes, and download invoices or e-tickets as PDF.
- **Reusable Master Denah & Venues** (`/admin/venues`, `/admin/layouts`, `/admin/events`):
  - Design reusable venue layout templates (Stadium Tribun, Theater Hall, Standing Festival Pit) and assign or clone them per event.
- **Gate QR Check-In & Settlement** (`/admin/scanner`, `/admin/orders`, `/admin/finance`):
  - Camera & code QR scanner (`html5-qrcode`) preventing double scans at event gates, payment confirmation workflows, and net profit ledger after production expenses.
- **Server-Side PDF Engine** (`go-pdf/fpdf` with QR codes & Code128):
  - Generate **E-Ticket Pass PDF**, **Order Invoice PDF**, **Guest Check-In Manifest PDF**, and **Financial Report PDF**.
- **RBAC Roles**:
  - Role permissions tailored for promoters (`owner`, `admin_event`, `petugas_gate`, `kasir`).

## Architecture & Stack

- **Backend (`backend/`)**: [Laravel for Go](https://github.com/laravel/go) (`go.laravel.com v0.3.0`), pure-Go SQLite (`go.laravel.com/db/sqlite`), session cookie authentication, declarative validation, and PDF/CSV generation.
- **Frontend (`frontend/`)**: Svelte 5 + Vite + Tailwind CSS v4 + `@lucide/svelte` + `html5-qrcode`.
- **Single-Binary Build**: `npm run build` outputs static assets into `backend/webdist/dist/`, which `backend/webdist/embed.go` embeds into the Go executable via `//go:embed all:dist` with SPA fallback routing.

```text
sorak/
├── backend/       # Laravel for Go API, migrations, seeders, queue engine, PDF generator
├── frontend/      # Svelte 5 + Vite + Tailwind CSS v4 SPA
├── docs/media/    # README screenshots
└── Makefile       # Setup, dev, test, and single-binary build commands
```

## Quick Start (Single Binary)

Requires Go 1.27+ and Node.js 22+ to build from source:

```bash
git clone https://github.com/Solusi-Koding/sorak.git && cd sorak
cd frontend && npm ci && cd ..
make setup
make build
```

Run the compiled single binary (`dist/sorak`) from `backend/` (or any directory containing `.env`):

```bash
cd backend
cp .env.example .env
go run . key:generate   # or set a 32-byte base64 APP_KEY in .env
../dist/sorak migrate --force
../dist/sorak db:seed --force
../dist/sorak serve --host 0.0.0.0 --port 8000
```

Open `http://localhost:8000`.

## Local Development

Run backend and frontend in separate terminals with hot-module reload:

```bash
# Setup .env, run migrations, and seed sample data
make setup

# Terminal 1: Laravel Go API server (http://localhost:8000)
make dev-backend

# Terminal 2: Svelte 5 Vite dev server (http://localhost:5173, proxies /api to :8000)
make dev-frontend
```

### Seeded Demo Accounts

| Role | Email | Password | Access |
|---|---|---|---|
| Owner | `owner@sorak.id` | `sorak2026` | Full access (events, master layouts, finance, settings) |
| Admin Event | `admin@sorak.id` | `sorak2026` | Events, venues, master layouts, promos, orders, scanner |
| Petugas Gate | `gate@sorak.id` | `sorak2026` | Gate QR scanner & attendee check-in |
| Kasir | `kasir@sorak.id` | `sorak2026` | Order verification & settlement reports |

### Checks before a pull request

```bash
make test && make build
```

## Security

Please report security issues privately following [SECURITY.md](./SECURITY.md).

## Contributing

Contributions are welcome! See [CONTRIBUTING.md](./CONTRIBUTING.md) for guidelines.

## License

[AGPL-3.0-or-later](./LICENSE). If you run a modified version as a service for others, you must offer them its source code.
