# The Billboard — Designer Agent Prompts (Strict Abstraction)

> **How to Use:** Each section below is a self-contained, copy-pasteable prompt for an external UI/Visual Designer agent. Backend details (Go, SQLite, HTMX, tokens) are intentionally abstracted away so the designer focuses purely on visual clarity, low-end mobile performance, and user experience.

---

## Global Design System (Include with Every Prompt or Paste Once First)

```markdown
### Brand & Visual Direction: The Billboard
- **Tagline:** "Every skill. Every opportunity. One open board."
- **Target Audience:** College students, local youth, and non-technical local NGOs/small business owners—primarily browsing on **budget smartphones and slow mobile networks**.
- **Visual Style:** **High-Contrast Minimalism** with **subtle tactile depth** (light, clean clay-like card borders/surfaces and minimal glass accents where appropriate—**strictly avoid** heavy `backdrop-blur`, large multi-layer drop shadows, or heavy animations that lag low-end phone GPUs).
- **Typography & Readability:** Large, bold, ultra-legible sans-serif headings, generous whitespace, and clear visual hierarchy so first-time or non-digital-native users never feel overwhelmed.
- **Color Palette:** High-contrast dark ink on crisp light/off-white surfaces, paired with a bold, trustworthy primary accent (deep forest green) and clear category badges.
- **Mobile-First Rule:** Design for a 360px–390px mobile viewport first, then scale cleanly to desktop. Touch targets must be at least 44×44px.
```

---

## Prompt 0: Logo Design Rules

```markdown
Design a foundational brand mark and wordmark for **The Billboard** ("Every skill. Every opportunity. One open board.").

### Abstraction & Scope
- Treat this strictly as a visual identity task. Do not include UI screenshots, code, servers, or tech-heavy motifs.

### Visual & Technical Rules
1. **Ultra-Simple Geometry:** Use 2–3 clean geometric shapes (e.g., a stylized board/frame, pinned card, or open doorway/horizon) that read instantly as a trusted public community board.
2. **Scalability:** Must remain crisp and recognizable at **16×16px (browser favicon)**, **48×48px (mobile header)**, and full banner size.
3. **High Contrast, Flat/Minimal Finish:** Use solid, high-contrast fills (deep forest green + crisp dark slate/white). **No** intricate line art, **no** complex gradients, and **no** heavy drop shadows.
4. **Deliverables:**
   - Primary horizontal lockup (icon + "The Billboard" wordmark).
   - Standalone square icon mark (for favicon & app icon).
   - Monochrome (pure black / pure white) variants.
```

---

## Prompt 1: Main Board Page (Public Browse & Filter)

```markdown
Design the **Main Board** page for **The Billboard**—a zero-login public opportunity portal for youth and college students.

### Visual Style
- High-Contrast Minimalism with subtle tactile card surfaces (no heavy blurs or GPU-heavy shadows; fast and crisp on budget phones).

### Required Elements
1. **Compact Header:** Logo + "The Billboard" + subtle tagline ("Every skill. Every opportunity. One open board.") + a clear secondary CTA button: **"Post an Opportunity"**. (No student login/signup buttons.)
2. **Search & Category Filter Bar:**
   - Instant keyword search input.
   - 5 clear, tappable category tabs/pills: **All**, **Skill Development**, **Vocational Training**, **Internships**, **Employment**, **Events**.
   - Lightweight secondary filters (collapsible on mobile): Mode (Online / In-Person / Hybrid), Cost/Pay (Free / Paid / Stipend), Location.
3. **Opportunity Feed (Cards):**
   - Each card must show at a glance: **Category Badge**, **Title**, **Organizer Name**, **Location / Mode**, **Key Metric** (Stipend / Salary / Fee / Event Date), and **Deadline / Expiry badge** (e.g., "Closes in 5 days" or "Event: Sat, 14 Dec").
   - Card must feel scannable in 2 seconds with zero clutter.
4. **Empty State:** Friendly message when no listings match a filter, with a "Clear filters" button.
```

---

## Prompt 2: Opportunity Detail & Apply Page

```markdown
Design the **Opportunity Detail** page for **The Billboard**, where a student reads full details and takes action without logging in.

### Visual Style
- High-Contrast Minimalism, single-column reading layout on mobile, clean two-column (details + sticky action card) on desktop.

### Required Elements
1. **Header & Key Facts Strip:** Back-to-board link, Category badge, Title, Organizer Name, Location/Mode, and a highlighted **Key Facts** summary box (adapts cleanly by category: Stipend/Salary, Duration, Fee/Scholarship, Eligibility, or Event Date & Venue).
2. **Full Description:** Cleanly formatted sections for Overview, Who Can Apply (Eligibility), and What You'll Get/Learn.
3. **Action / Apply Card (Supports 3 Modes):**
   - *Mode A (External Link):* Clear primary button ("Apply on Official Site ↗" / "Register Now ↗").
   - *Mode B (Direct Contact):* Verified clickable options—WhatsApp button (pre-filled message), Call Phone, or Walk-in Address.
   - *Mode C (Built-in Quick Apply):* Clean, friction-free inline form (**Full Name**, **Phone or Email**, **College / Education Level**, **Short Note**) with a single bold submit button and clear confirmation state.
4. **Trust & Freshness Footer:** Shows posting date, expiry/event date, and a subtle "Report inaccurate listing" link.
```

---

## Prompt 3: Post an Opportunity Page (Submission Form)

```markdown
Design the **Post an Opportunity** page for **The Billboard**, built for non-technical local NGOs, college coordinators, and small business owners.

### Visual Style
- High-Contrast Minimalism, calm step-by-step or sectioned form with generous spacing and plain-language labels (avoid technical jargon).

### Required Elements
1. **Category Selector First:** User picks one of the 5 categories (**Skill Development**, **Vocational Training**, **Internships**, **Employment**, **Events**).
2. **Core Details Section:** Title, Organizer/Business Name, Mode (Online/In-Person/Hybrid), Location/Address, Eligibility, and Clear Description.
3. **Category-Specific Fields (Adaptive):**
   - *Events:* Event Date, Time, Entry Fee.
   - *Skill / Vocational:* Fee (Free/Paid), Duration, Certificate/Placement support.
   - *Internships / Employment:* Stipend/Salary, Duration or Shift Type.
4. **How Applicants Reach You (3-Mode Choice):** Radio/card selector for External Link, Direct Contact (WhatsApp/Phone/Walk-in), or Built-in Quick Apply.
5. **Organizer Email & Notice:** Email input (for receiving their private management link and expiry reminders) + clear note: *"Listings stay active for 30 days (events expire after event date) and go live after quick coordinator review."*
```

---

## Prompt 4: Poster Manage View (Organizer Dashboard)

```markdown
Design the **Poster Manage View** for **The Billboard**—a simple, private page opened from an organizer's email link so they can manage their listing and applicants without complex account dashboards.

### Visual Style
- High-Contrast Minimalism, focused single-purpose utility layout suitable for non-technical small business owners on a phone.

### Required Elements
1. **Listing Status Banner:** Shows listing title, current status (**Live**, **Expiring Soon**, **Grace Period**, or **Pending Review**), remaining days (e.g., "Expires in 7 days — Renewal 1 of 3"), and quick action buttons: **Renew (+30 Days)**, **Edit Details**, or **Close Listing**.
2. **Simple Summary Counters:** Total Views and Total Applicants.
3. **Applicants List (for Built-in Quick Apply):**
   - Clean, readable cards/rows showing Applicant Name, Phone/Email, Education/College, Note, and Submitted Date.
   - One-tap **Call / Email** action and a clear **Delete Applicant** button (with confirmation) so the organizer stays in control of their data.
4. **Empty State:** Clear message if no applications have arrived yet (or if the listing uses External Link / Direct Contact).
```

---

## Prompt 5: Admin Moderation & Aggregate Analytics Dashboard

```markdown
Design the **Admin Dashboard** for **The Billboard**—used by college/community coordinators to approve listings and monitor community demand.

### Critical Privacy Constraint
- **Zero Personal Data (PII):** This dashboard must **never** display individual student names, phone numbers, emails, or application notes—only listing moderation details and **aggregate analytics**.

### Required Elements
1. **Top KPI Strip (4 Cards):** Active Listings, Pending Approvals, Total Views (30d), Total Applications/Clicks (30d).
2. **Moderation Queue (Primary Focus):**
   - List of newly submitted or flagged listings showing Title, Category, Organizer, Apply Mode, and Submission Date.
   - Quick **Preview**, **Approve**, and **Reject (with reason)** actions.
3. **Aggregate Analytics Section:**
   - **Demand by Category:** Simple bar/breakdown comparing Views vs. Applications across the 5 categories.
   - **Top Searched Keywords & Zero-Result Searches:** Highlights what students are searching for that isn't on the board yet (guides outreach).
4. **Lifecycle Monitor:** Count of listings expiring soon or in the 2-day grace period.
```
