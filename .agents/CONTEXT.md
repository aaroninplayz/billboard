# CONTEXT.md — Master Project Handoff (The Billboard)

> **For any new agent:** Read this file to get 100% of the project context, locked decisions, rejected ideas, and next steps without scanning the repo.

## 1. Identity & Goal
- **Project:** **The Billboard** — *"Every skill. Every opportunity. One open board."*
- **Context:** Community Project for **S.E.A. College of Engineering & Technology** (Dept. of CSE, VTU), built for academic submission, portfolio, and real college/local community hosting.
- **Live Portal:** `https://thebillboard.vercel.app/` (GitHub: `https://github.com/aaroninplayz/billboard`).
- **Team:** Aaron Shibu Mammen (`1SP25CS001`, `aaronshibumammen@seaedu.ac.in`, `+91 6363784835`), Arun Kumar G (`1SP25CS013`, `a34954501@gmail.com`, `+91 99453 14349`).
- **Guide:** **Nagabhiravanath K N** (Assistant Professor, `ananth.nagabhiravanath@gmail.com`, `+91 98484 19055`).
- **Mentor/Working Style:** Global rules (`~/.gemini/config/AGENTS.md`) require direct technical scrutiny, immediate objection to flaws/over-engineering, high-level-then-deep explanations, and research-first advice.

## 2. Locked Product Scope (5 Categories)
Unified `opportunities` core model with category-specific fields:
1. **Skill Development Programs** (fees, duration, certificate, batch dates)
2. **Vocational Training** (trade, fee/scholarship, center address, language, placement support)
3. **Internships** (stipend, duration, weekly hours, skills)
4. **Employment Opportunities** (salary/wage, shift/type, fresher-friendly)
5. **Events** (event date/time, venue/link, entry fee — auto-expires right after `event_date` passes)

## 3. Tech Stack & UI Direction (Locked)
- **Stack:** **Go (`net/http` / `chi`) + Go `html/template` + HTMX + Tailwind CSS + SQLite + SMTP**.
- **Why:** Target users are on budget phones and slow mobile internet, and hosting is modest personal/college hardware. SSR + HTMX sends tiny HTML payloads (~15–30 KB), and Go compiles to a single binary (~15–30 MB RAM) without Rust's compile/AI-iteration friction or React SPA bundle bloat.
- **UI Style:** **High-Contrast Dark-First Minimalism** (`#121412` / `#1A1C1A` / `#A5D0B9` with Light Mode toggle), collapsible `Filters` drawer beside search, crisp 5 category tabs (`Skills`, `Trades`, `Internships`, `Jobs`, `Events`), compact footer (no college-specific branding), and throttled desktop-only particle canvas.

## 4. User Flows, Privacy & Lifecycle
- **Students (Visitors):** Zero-login browsing, filtering, and applying.
- **3-Mode Apply:** (A) External Link, (B) Direct Verified Contact (`wa.me`/phone/walk-in), (C) Built-in **Stateful Quick Apply** (stored in SQLite because non-tech local NGOs/businesses struggle with external Google Forms).
- **Strict PII Separation:**
  - **Posters:** Email-based access / resendable verified manage links (avoiding paid/restricted WhatsApp Business API). Can view & delete applicants for *their own* listings only.
  - **Admins:** Approval queue + **aggregate analytics only** (views, category demand, zero-result searches) — **never student PII**.
- **Auto-Expiry & Retention:** Ongoing listings stay live **30 days** -> email reminders at **7d & 1d before expiry** -> **2-day soft-delete grace period** -> permanent hard delete (purging associated PII). Max **3 continuous renewals** (90 days).

## 5. Explicitly Rejected / Deferred (Do NOT Re-Add to MVP)
- **No Fiverr-style freelance marketplace** (platform leakage).
- **No ₹100/listing fee in v1** (kills cold-start supply + payment gateway overhead; optional featured listings deferred to Phase 2).
- **No AI / agentic chatbot in v1** (prompt-injection/security risk, API cost, latency; deterministic code + cron handles automation in v1; AI deferred to Phase 2 *after* stable end-to-end MVP is deployed).
- **Domain parked** for now (`thebillboard.com` has Billboard.com trademark/SEO conflict; `the-billboard.xyz` has hyphen/spam-filter trade-offs).

## 6. Current State & Next Steps
- **Status:** Phase 2 MVP built & verified (`go build` + `go test -v ./...` + `bin/portal.exe` single binary).
- **Implemented:**
  - Embedded SQLite schema + pure-Go `modernc.org/sqlite` + realistic 5-category seed data (`internal/db/`).
  - Public zero-login board with HTMX live search/category/mode/pay/location filters & pagination (`GET /?page=N`), Detail + clickable `wa.me`/`tel:` Direct Contact + 3-mode Apply (`GET /opportunities/{id}`), standalone Quick Apply (`GET/POST /opportunities/{id}/apply`), Report flagging (`POST /opportunities/{id}/report`).
  - Poster submission (`GET/POST /post`, `/post?from={token}` recreate), Lost Manage Link recovery (`GET/POST /manage/resend`), Private Manage View (`GET /manage/{token}`, renew up to 3x, edit, close, view/delete own applicants, CSV export `/manage/{token}/export.csv` with formula escaping).
  - Coordinator Admin (`GET/POST /admin/login`, `/admin` moderation queue with auto-flagging for duplicates/short-links, unpublish live listings, manual sweep trigger, zero-PII aggregate analytics).
  - Hourly lifecycle sweeper (`internal/lifecycle/expiry.go`: 7d/1d reminders, 2d grace period, hard PII purge) + security/noindex headers & `/healthz`.
- **Next:** Run `go run ./cmd/server` to preview locally, customize seed data / `ADMIN_PASSWORD`, and deploy to college/personal server (or begin Phase 2 AI features).
- **Cross-Chat Reminder (IEEE Paper):** Remind the user at the start of future conversations about explaining the **IEEE paper submission/publication procedure** (and if they ask to skip it, keep this reminder here for the next chat).
