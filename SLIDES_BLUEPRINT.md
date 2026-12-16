# The Billboard — Slide Content Blueprint

> **Context for Any Agent / Contributor:**
> This document contains the **information and background context** for **The Billboard** (*Every skill. Every opportunity. One open board.*), a community-driven web portal for **S.E.A. College of Engineering & Technology (Dept. of CSE, VTU)**.
> It intentionally specifies **content and context only** (no layout or visual styling instructions).

---

## Slide 1: Title & Team Details
- **Project Title:** The Billboard
- **Subtitle:** Local Youth & Community Opportunity Portal
- **Tagline:** Every skill. Every opportunity. One open board.
- **Department:** Department of Computer Science & Engineering
- **Institution:** S.E.A. College of Engineering & Technology (Affiliated to VTU, Karnataka)
- **Team Members & USNs:**
  1. Aaron Shibu Mammen (`1SP25CS001`)
  2. Arun Kumar G (`1SP25CS013`)

---

## Slide 2: Problem Statement — Need & Importance
- **Core Problem Statement:**
  Design and develop a web-based portal that provides accessible, verified, and up-to-date information on local **skill development programs**, **vocational training**, **internships**, **employment opportunities**, and **community events** for college students and youth.
- **Current Gaps:**
  - Opportunities are scattered across informal WhatsApp groups, physical notice boards, and disconnected websites.
  - Students miss relevant openings due to zero filtering (by eligibility, location, or stipend/cost), expired links, and login-walled portals that load poorly on budget phones and slow mobile networks.
  - Local NGOs, vocational centers, and small businesses often lack the technical setup (like Google Forms or career portals) to collect applications cleanly.
- **Why Addressing This Matters:**
  - Centralizes 5 core youth pathways into one zero-login, mobile-first public board.
  - Serves both tech-savvy students and non-technical local organizers.
  - Replaces unverified forwards and stale posts with moderated listings and automatic expiry.

---

## Slide 3: Methodology
- **1. Unified 5-Category Data Model:**
  - Single core structure supporting *Skill Development*, *Vocational Training*, *Internships*, *Employment*, and *Events*, with category-specific fields (stipend/salary, duration, fees, event date/time, center address).
- **2. Low-Bandwidth, Zero-Login Public Access:**
  - Server-Side Rendered (SSR) HTML + HTMX keeps page payloads tiny (~15–30 KB) for budget smartphones and slow mobile connections. Students browse, search, and apply with zero account creation.
- **3. Inclusive 3-Mode Apply System:**
  - *External Link* (official forms/portals), *Direct Verified Contact* (WhatsApp/Phone/Walk-in), and *Built-in Stateful Quick Apply* (stored in DB for local NGOs/businesses without external tools).
- **4. Strict Privacy Separation & Moderation:**
  - **Admins:** Review/approve listings and view **aggregate analytics only** (views, category demand, search trends)—never student PII.
  - **Posters:** Manage and delete applicants for *their own* listings only via email-verified access links.
- **5. Automated Freshness & Lifecycle:**
  - 30-day active window for ongoing listings with email reminders (7 days and 1 day before expiry), a 2-day soft-delete grace period before permanent purge, and a 3-renewal cap.
  - *Events* auto-expire immediately after their scheduled event date passes.
- **6. Phased Delivery:**
  - Phase 1 (MVP) is 100% deterministic and deployed end-to-end first; AI assistance and optional featured listings are deferred to Phase 2.

---

## Slide 4: Specifications (Tools, Technologies, Platforms & Resources)
- **Backend:** Go (`net/http` / `chi`) — compiles to a single lightweight binary (~15–30 MB RAM), suited for modest personal or college server hosting.
- **Frontend:** Go `html/template` + HTMX + Tailwind CSS — server-rendered HTML with minimal JavaScript for fast mobile loading on slow connections.
- **Database:** SQLite — zero-configuration, ACID-compliant embedded relational database for listings, applications, and aggregate analytics.
- **Email & Security:** SMTP (for poster verification/manage links and expiry reminders), parameterized SQL queries, CSRF protection, and rate-limiting/honeypot spam checks on public forms.
- **Development Tools:** Go toolchain, Git/GitHub, VS Code.
- **Deployment & Client:** Single Linux/Windows binary on a college server or personal/cloud VPS with automated daily SQLite backups; accessible from any mobile or desktop browser with no app install required.

---

## Slide 5: Thank You / Q&A
- **Project:** The Billboard — *Every skill. Every opportunity. One open board.*
- **Team:** Aaron Shibu Mammen (`1SP25CS001`), Arun Kumar G (`1SP25CS013`)
- **Closing:** Thank you — Questions & Feedback Welcome.
