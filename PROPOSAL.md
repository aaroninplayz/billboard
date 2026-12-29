# Project Proposal: The Billboard
### *Every skill. Every opportunity. One open board.*

## 1. Problem Statement
Design and develop a web-based portal that provides accessible, verified, and up-to-date information on local **skill development programs**, **vocational training**, **internships**, **employment opportunities**, and **community/tech events** for college students and youth in the community.

---

## 2. Project Description & Why It Is Important

### The Current Gap
In college campuses and local communities, opportunities for youth are fragmented across informal WhatsApp groups, physical notice boards, word-of-mouth, and disconnected websites. As a result:
- **Students miss out** on relevant trainings, scholarships, and internships simply because they never saw the announcement in time or couldn't filter by eligibility, location, or stipend.
- **Stale and unverified posts** waste students' time when deadlines have already passed or listings lack basic details.
- **Local NGOs, vocational centers, and small businesses** often lack the technical setup (such as custom career portals or Google Forms) to collect applications cleanly, while students on budget smartphones and slow mobile networks struggle with heavy, login-walled job boards.

### Why This Matters
Bridging the gap between local opportunity providers and youth directly improves employability, practical skill acquisition, and community-level economic mobility. By centralizing verified opportunities in a fast, zero-friction, mobile-first portal, both tech-savvy students and non-technical local organizations can connect reliably.

---

## 3. Proposed Solution

We will build a **lightweight, mobile-first Community Opportunity Portal** designed around four core pillars:

1. **Five Structured Opportunity Categories:**
   - Skill Development Programs (`Skills`)
   - Vocational Training (`Vocational`)
   - Internships (`Internships`)
   - Local Employment Opportunities (`Jobs`)
   - Community & Tech Events (`Events`, auto-expiring after event date)
2. **Zero-Friction Public Access:**
   - Students can browse, search, and filter opportunities (by category, location, online/in-person mode, eligibility, and stipend/cost) **without creating an account**.
3. **Flexible, Inclusive Apply System (3 Modes):**
   - **External Link:** Redirects to an official registration page or form when available.
   - **Direct Verified Contact:** Clickable WhatsApp, phone, or walk-in address for local providers.
   - **Built-in Stateful Quick Apply:** A simple, no-login application form on the portal for local NGOs and businesses that lack their own application tools.
4. **Quality Control & Privacy-by-Design:**
   - **Admin Moderation & Aggregate Analytics:** Coordinators review and approve submitted listings before publication and view **aggregate analytics only** (views, category demand, application counts) without accessing students' personal data.
   - **Private Poster Manage Links:** Opportunity providers receive a private, tokenized link (`/manage/<token>`) to view and delete applications submitted to *their own* listings—eliminating password friction for non-technical local owners.
   - **30-Day Auto-Expiry & Data Retention:** Listings automatically expire after 30 days unless renewed to prevent stale posts, and stored applications auto-purge after listing expiry.

---

## 4. Development Methodology

We will follow an **Iterative, Vertical-Slice Agile Methodology** in four phases:

1. **Phase 1 — Discovery & Scope Lock:**
   - Define user personas (Students, Community Coordinators/Admins, Local Providers), core workflows, privacy boundaries, and non-functional constraints (low-bandwidth mobile performance).
2. **Phase 2 — System Design & Data Modeling:**
   - Design the relational database schema (opportunities, applications, moderation status, aggregate analytics, hashed rate-limit buckets), URL routes, and mobile-first UI wireframes.
3. **Phase 3 — Vertical-Slice MVP Implementation:**
   - Build the end-to-end core loop first: public listing feed + search/filters -> opportunity detail & 3-mode apply -> submission & admin approval -> tokenized poster applicant management.
4. **Phase 4 — Verification, Hardening & Community Pilot:**
   - Write automated unit/integration tests, validate low-bandwidth payload size, add DB-backed rate limiting & `Origin`-checked CSRF protection, seed 79 realistic local listings, and deploy to Vercel (`bom1`) + Supabase (`ap-south-1`).

---

## 5. Technical Specifications & Tools

| Layer | Technology / Tool | Justification |
| :--- | :--- | :--- |
| **Backend** | **Go 1.27 (`net/http` ServeMux)** | Compiles to a single small binary (`cmd/server`) and Vercel serverless handler (`api/index.go` in `bom1`) with minimal RAM footprint and fast request handling. |
| **Frontend** | **Go `html/template` + HTMX + Custom CSS (~6 KB)** | Server-Side Rendered (SSR) HTML + HTMX delivers tiny page payloads (15–30 KB) with minimal JavaScript, ensuring fast load times on slow mobile networks and budget phones. |
| **Database** | **PostgreSQL (Supabase `ap-south-1`) + SQLite Fallback** | Cloud-persistent PostgreSQL via `pgx/v5/stdlib` (`simple_protocol` for PgBouncer) in production, with pure-Go SQLite (`modernc.org/sqlite`) for zero-setup local dev and offline tests. |
| **Security & Privacy** | **Parameterized SQL, CSRF + Origin Check, DB-Backed Rate Limiting, Tokenized Manage Links** | Prevents SQL injection, cross-origin form spoofing, and serverless form spam (using SHA-256 hashed IPs in `rate_limits`) while enforcing strict separation between admin analytics and poster-only applicant PII. |
| **Version Control & Docs** | **Git (`main` / `development` / `documents`), Markdown** | Separates showcase/deploy code (`main`), agent context (`development`), and academic papers/decks (`documents`). |

---

## 6. Future Scope (Post-MVP)
- **Featured / Promoted Listings:** Optional small fee for commercial employers to pin listings while keeping standard community, NGO, and training listings permanently free.
- **Multilingual / Regional Language Support** for broader local community reach.
- **Automated Notifications** (email/WhatsApp digest) for new opportunities in a student's chosen category.
