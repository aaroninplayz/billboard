# The Billboard

**Every skill. Every opportunity. One open board.**

[![Go Version](https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go)](https://go.dev/)
[![SQLite](https://img.shields.io/badge/SQLite-Pure%20Go%20(Zero%20CGO)-003B57?style=flat-square&logo=sqlite)](https://pkg.go.dev/modernc.org/sqlite)
[![HTMX](https://img.shields.io/badge/Frontend-SSR%20%2B%20HTMX-3D72D7?style=flat-square)](https://htmx.org/)
[![Open Source](https://img.shields.io/badge/Open%20Source-Community%20Project-1B4332?style=flat-square)](https://github.com/aaroninplayz/billboard)

**The Billboard** is a fast, mobile-first, zero-login community opportunity portal built for youth, students, and non-technical local organizers. It centralizes **Skills**, **Vocational** programs, **Internships**, **Jobs**, and **Events** into a single self-contained binary (~20 MB) designed to load cleanly on budget smartphones and slow mobile networks.

---

## Download & Run

### Option 1 — Direct Source / Clone
```bash
git clone https://github.com/aaroninplayz/billboard.git
cd billboard
go run ./cmd/server
```
> **Windows One-Click:** Run [`start_billboard.bat`](./start_billboard.bat) to launch on `http://localhost:8095` and open your browser automatically.

### Option 2 — Build Single Self-Contained Binary
All HTML templates, CSS, local `htmx.min.js`, and SQLite migrations are embedded into one executable (no Node.js, no GCC/CGO, no external CDN required):

```bash
# Windows
go build -o bin/portal.exe ./cmd/server
./bin/portal.exe

# Linux / macOS
go build -o bin/portal ./cmd/server
./bin/portal
```

### Option 3 — Releases
Pre-built binaries and updates are hosted at **[github.com/aaroninplayz/billboard](https://github.com/aaroninplayz/billboard)**.

---

## Key Features

- **Zero-Login Student Access:** Browse, filter, search, and apply without creating an account.
- **5 Structured Categories:** `Skills`, `Vocational`, `Internships`, `Jobs`, and `Events` with adaptive fields (stipend/salary, duration, fees, event date).
- **Synonym-Expanded Relevance Search:** Instant HTMX search (`120ms` debounce) maps terms like `coding`, `govt`, `electric`, or `accounting` to relevant programs and ranks title/organizer matches first.
- **3-Mode Apply System:**
  1. **External Link** (official portals/forms)
  2. **Direct Contact** (auto-generates 1-tap `wa.me` WhatsApp & `tel:` links)
  3. **Built-in Quick Apply** (for local NGOs/businesses without external forms)
- **Strict Privacy & PII Separation:**
  - **Organizers** view/export (`.csv` with formula-injection protection) and delete applicants for *their own* listings via an unguessable `/manage/{token}` link (recoverable via `/manage/resend`).
  - **Coordinators (`/admin`)** moderate submissions and view **aggregate analytics only** (never applicant personal data).
- **Automated 30-Day Lifecycle:** Sends 7-day and 1-day email reminders, enforces a 3-renewal cap, moves expired listings to a 2-day soft-delete grace period, and hard-purges expired PII automatically.
- **Accessible Dark/Light Theme:** Pull-cord desk lamp toggle with tiered `prefers-reduced-motion` animations and dedicated `/terms` & `/privacy` pages.

---

## Configuration

| Environment Variable | Default | Description |
| :--- | :--- | :--- |
| `PORT` | `:8080` | HTTP listen address (use `:8095` if `8080` is occupied) |
| `DB_PATH` | `billboard.db` | SQLite database file path (auto-migrated & seeded on first run) |
| `BASE_URL` | `http://localhost:8080` | Public base URL used in organizer manage links & reminder emails |
| `ADMIN_PASSWORD` | `admin123` | Coordinator login password for `/admin` (change in production!) |
| `SESSION_SECRET` | *(random)* | HMAC signing key for admin session cookies |
| `SMTP_HOST` / `SMTP_PORT` | *(unset)* | Optional SMTP server; logs emails to console in dev when unset |

---

## Project Structure

```text
├── cmd/server/          # Main entrypoint, HTTP router, integration tests
├── internal/
│   ├── config/          # Environment configuration
│   ├── db/              # Pure-Go SQLite connection, migrations.sql, real seed data
│   ├── handlers/        # Public, Poster Manage, and Coordinator Admin handlers
│   ├── lifecycle/       # Hourly expiry, reminder, grace-period & PII purge job
│   ├── models/          # Core domain models & WhatsApp/tel/badge helpers
│   ├── notify/          # Pluggable SMTP / dev-log mailer
│   ├── security/        # CSRF tokens, HMAC sessions, per-IP rate limiter
│   └── store/           # Parameterized SQLite queries & aggregate analytics
└── web/                 # Embedded static assets (app.css, htmx.min.js) & html/template views
```

---

## Testing & Verification

```bash
go test -count=1 -v ./...
```

---

## Contributing

Contributions follow the repository workflow in [`AGENTS.md`](./AGENTS.md):
1. Open a **GitHub Issue** describing the bug or feature.
2. Create a branch from `main` (`feat/<topic>` or `fix/<topic>`).
3. Ensure `go test -count=1 -v ./...` passes and open a **Pull Request** referencing `Closes #<issue>`.
