# AGENTS.md — The Billboard (Community Opportunity Portal)

> **First Step for Every New Chat:** Read `CONTEXT.md` before exploring or editing files.

## 1. Project Overview
- **Goal:** A lightweight, mobile-first web portal providing information on local **skill development programs**, **vocational training**, **internships**, and **employment opportunities** for college students and local youth.
- **Target Constraints:** Must load fast on low-end phones and slow mobile connections, and run smoothly on modest personal/college hosting.

## 2. Tech Stack (Locked)
- **Backend:** Go 1.27+ (`net/http` stdlib ServeMux) — single compiled binary with embedded `web/` assets and `migrations.sql`.
- **Frontend:** Server-Side Rendered (SSR) Go `html/template` + local **HTMX** (`web/static/js/htmx.min.js`) + lightweight custom CSS (`web/static/css/app.css`, ~6 KB).
- **Database:** Pure-Go **SQLite** (`modernc.org/sqlite`, zero CGO) with WAL mode, 30-day auto-expiry, and strict PII separation.
- **PDF / Docs:** `PROPOSAL.md`, `DESIGN.md`, `DESIGN_PROMPTS.md`, `SLIDES_BLUEPRINT.md`.

## 3. Setup, Build & Test Commands
- `go run ./cmd/server` — Run local dev server on `http://localhost:8080` (seeds `billboard.db` on first run).
- `go test -v ./...` — Run unit and integration tests.
- `go build -o bin/portal.exe ./cmd/server` — Build single self-contained binary.
- **Env Vars:** `PORT` (`:8080`), `DB_PATH` (`billboard.db`), `BASE_URL` (`http://localhost:8080`), `ADMIN_PASSWORD` (`admin123`), `SESSION_SECRET`, `SMTP_HOST` (optional; logs emails in dev if unset).

## 4. Architecture & Privacy Guardrails
- **Zero-Login Student Browsing & Applying:** Students never need an account to browse, filter, or apply.
- **3-Mode Apply System:** External Link, Direct Verified Contact (WhatsApp/Phone/Walk-in), and Built-in Stateful Quick Apply.
- **Strict PII Separation:**
  - **Admin Dashboard:** Sees approval queue + **aggregate analytics only** (never applicant PII).
  - **Poster Manage View:** Accessed via a private, unguessable token link (`/manage/<token>`). Posters can view and delete applications for *their own* listings only.
  - **Retention:** Applications auto-purge 30 days after listing expiry.
- **30-Day Auto-Expiry:** Listings automatically expire after 30 days unless renewed.
- **Security:** Parameterized SQL queries only, CSRF protection, rate-limiting + honeypot on public forms, no hardcoded secrets.

## 5. GitHub Change Workflow
For any future feature or bugfix on `https://github.com/aaroninplayz/billboard.git`:
1. **Create a GitHub Issue** describing the change/bug.
2. **Create a feature/fix branch** from `main` (e.g., `feat/<topic>` or `fix/<topic>`).
3. **Commit & push** changes referencing the issue (`#<issue-number>`).
4. **Open a Pull Request** (`Closes #<issue-number>`), verify `go test -v ./...` passes, and merge into `main`.
