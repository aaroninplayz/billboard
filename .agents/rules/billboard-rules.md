# AGENTS.md — The Billboard (Community Opportunity Portal)

> **First Step for Every New Chat:** Read `CONTEXT.md` before exploring or editing files.

## 1. Project Overview
- **Goal:** A lightweight, mobile-first web portal providing information on local **skill development programs**, **vocational training**, **internships**, and **employment opportunities** for college students and local youth.
- **Target Constraints:** Must load fast on low-end phones and slow mobile connections, and run smoothly on modest personal/college hosting.

## 2. Tech Stack (Locked)
- **Backend:** Go 1.27+ (`net/http` stdlib ServeMux) — compiled binary (`cmd/server`) + Vercel serverless entrypoint (`api/index.go`) sharing `pkg/router` and embedded `web/` assets.
- **Frontend:** Server-Side Rendered (SSR) Go `html/template` + local **HTMX** (`web/static/js/htmx.min.js`) + lightweight custom CSS (`web/static/css/app.css`).
- **Database:** **PostgreSQL** (`github.com/jackc/pgx/v5/stdlib` for **Supabase** via `DATABASE_URL` / `POSTGRES_URL` with `simple_protocol` for PgBouncer) and pure-Go **SQLite** (`modernc.org/sqlite`) fallback for zero-setup local dev & tests.
- **PDF / Docs:** `PROPOSAL.md`, `DESIGN.md`, `DESIGN_PROMPTS.md`, `SLIDES_BLUEPRINT.md`.

## 3. Setup, Build & Test Commands
- `go run ./cmd/server` — Run local dev server on `http://localhost:8080` (uses `DATABASE_URL` if set, otherwise seeds `billboard.db`).
- `go test -v ./...` — Run unit and integration tests.
- `go build -o bin/portal.exe ./cmd/server` — Build single self-contained binary.
- `go build ./api/...` — Verify Vercel serverless entrypoint compiles.
- **Env Vars:** `DATABASE_URL` (Supabase Postgres Transaction Pooler URI), `CRON_SECRET` (Vercel Cron auth for `/api/cron/sweep`), `PORT` (`:8080`), `DB_PATH` (`billboard.db`), `BASE_URL` (`http://localhost:8080`), `ADMIN_PASSWORD` (`admin123`), `SESSION_SECRET`, `SMTP_HOST` (optional; logs emails in dev if unset).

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

## 6. Three-Branch Repository Layout
- **`main` (Showcase & Vercel Production):** App files only (`api/`, `cmd/`, `pkg/`, `web/`, `go.mod`, `go.sum`, `vercel.json`, `README.md`, `.gitignore`). `.agents/` and all academic/planning documents are gitignored here.
- **`development` (Active Development):** App files + `.agents/` (`.agents/rules/billboard-rules.md`, `.agents/CONTEXT.md`), not gitignored. When shipping app changes, push to `development` and cherry-pick/sync only app files to `main`.
- **`documents` (Orphan Branch):** Stores all `.pptx`, `.docx`, `.pdf`, `PROPOSAL.md`, `DESIGN.md`, `DESIGN_PROMPTS.md`, `SLIDES_BLUEPRINT.md`, and `design_refs/` (pushed via temporary `git worktree` so local files remain intact).
- **Auto-Sync Docs:** Whenever `PROPOSAL.md`, `DESIGN*.md`, `SLIDES_BLUEPRINT.md`, `.pptx`, `.docx`, or `.pdf` files change, run `.\.agents\sync-docs.ps1` to push them to `origin/documents`.
