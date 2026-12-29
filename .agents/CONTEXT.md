# CONTEXT.md — Master Project Handoff (The Billboard)

> **For any new agent:** Read this file and `.agents/rules/billboard-rules.md` to get 100% of the project context, locked decisions, rejected ideas, and next steps without scanning the repo.

## 1. Identity & Goal
- **Project:** **The Billboard** — *"Every skill. Every opportunity. One open board."*
- **Context:** Community Project for **S.E.A. College of Engineering & Technology** (Dept. of CSE, VTU), built for academic submission, portfolio, and real college/local community hosting.
- **Team:** Aaron Shibu Mammen (`1SP25CS001`), Arun Kumar G (`1SP25CS013`).
- **Live URL:** `https://billboard-iota-three.vercel.app/` (Vercel `bom1` + Supabase `ap-south-1`).

## 2. Locked Product Scope (5 Categories)
Unified `opportunities` core model with category-specific fields:
1. **Skill Development Programs** (`Skills` — 15 live seeded)
2. **Vocational Training** (`Vocational` — 16 live seeded)
3. **Internships** (`Internships` — 16 live seeded)
4. **Employment Opportunities** (`Jobs` — 16 live seeded)
5. **Events** (`Events` — 16 live seeded, auto-expires right after `event_date` passes)

## 3. Tech Stack & UI Direction (Locked)
- **Stack:** **Go 1.27 (`net/http`) + `html/template` + local HTMX + custom ~6 KB CSS + PostgreSQL (`pgx/v5/stdlib` for Supabase) / SQLite (`modernc.org/sqlite` local fallback)**.
- **UI Style:** **High-Contrast Dark-First Minimalism** (`#121412` / `#1A1C1A` / `#C2410C` burnt-orange lamp beam in dark mode; `#F9FAF6` / `#FFFFFF` / `#FDBA74` warm-orange beam in light mode), intro lamp-sweep choreography, preloaded smooth page transitions, and cursor-following spotlight on `/post`, `/admin*`, `/manage/resend`, `/terms`, `/privacy`.

## 4. User Flows, Privacy & Security
- **Students (Visitors):** Zero-login browsing, live HTMX search (`hx-sync="this:replace"`), and 3-mode Apply (External Link, Direct Verified Contact, Stateful Quick Apply).
- **Strict PII Separation:** Organizers manage applicants via private tokenized links (`/manage/<token>`); Admins see moderation queue + aggregate analytics only.
- **Hardening:** DB-backed per-IP rate limiting (`rate_limits` table using SHA-256 hashed `X-Vercel-Forwarded-For` / `X-Forwarded-For` IPs, persistent across serverless cold starts), `Secure` + `SameSite=Lax` cookies on HTTPS, and `Origin`-verified CSRF tokens.
- **Auto-Expiry:** 30-day lifecycle -> 7d & 1d email reminders -> 2-day grace period -> hard PII purge (via Vercel Cron `GET /api/cron/sweep` daily).

## 5. Current State & Next Steps
- **Status:** Deployed live on Vercel (`bom1`) + Supabase (`ap-south-1`) with **79 live seeded listings** across 5 categories; all 5 Go test suites pass.
- **Repo Branches:** `main` (clean app-only showcase/deploy), `development` (app + `.agents/`), `documents` (orphan branch for `.pptx`, `.docx`, `.pdf`, `PROPOSAL.md`, `DESIGN*.md`, `SLIDES_BLUEPRINT.md`, `design_refs/`).
- **Remaining Pre-Pilot Items:** Configure `SMTP_*` env vars on Vercel for live email delivery, run a full live write-flow smoke test (`/post` → `/admin` → Quick Apply → `/manage/{token}`), and sync updated docs to `documents` via `.agents/sync-docs.ps1`.
- **Cross-Chat Reminder (IEEE Paper):** Remind the user when relevant about the **IEEE paper submission/publication procedure**.
