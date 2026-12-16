# The Billboard
*Every skill. Every opportunity. One open board.*

A lightweight, mobile-first web portal connecting college students and local youth with **skill development programs**, **vocational training**, **internships**, **employment opportunities**, and **events**.

## Quick Start
1. **Prerequisites:** Go 1.22+ (uses pure-Go `modernc.org/sqlite`, no GCC/CGO required).
2. **Run locally:**
   ```bash
   go run ./cmd/server
   ```
   Open `http://localhost:8080`. On first run, `billboard.db` is created and seeded with sample listings across all 5 categories.
3. **Run tests:**
   ```bash
   go test -v ./...
   ```
4. **Build single binary:**
   ```bash
   go build -o bin/portal.exe ./cmd/server
   ```

## Default Local Credentials & Demo Links
- **Coordinator Admin:** `http://localhost:8080/admin` (default `ADMIN_PASSWORD`: `admin123` — override via env var in production).
- **Demo Poster Manage View:** `http://localhost:8080/manage/demo-manage-token-int-003` (shows seeded Quick Apply applicants).

## Documentation
- [CONTEXT.md](./CONTEXT.md) — Rolling project status, key decisions, and next steps.
- [AGENTS.md](./AGENTS.md) — Conventions and guardrails for AI coding agents.
- [DESIGN.md](./DESIGN.md) — Visual design system tokens.
- [PROPOSAL.md](./PROPOSAL.md) — College project proposal draft.
