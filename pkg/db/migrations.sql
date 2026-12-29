PRAGMA foreign_keys = ON;
PRAGMA journal_mode = WAL;

CREATE TABLE IF NOT EXISTS opportunities (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    category TEXT NOT NULL CHECK(category IN ('skill-development','vocational-training','internships','employment','events')),
    title TEXT NOT NULL,
    organizer_name TEXT NOT NULL,
    organizer_email TEXT NOT NULL,
    mode TEXT NOT NULL CHECK(mode IN ('online','in-person','hybrid')),
    location TEXT NOT NULL,
    eligibility TEXT NOT NULL,
    description TEXT NOT NULL,
    pay_type TEXT NOT NULL DEFAULT 'free' CHECK(pay_type IN ('free','paid','stipend')),
    pay_display TEXT NOT NULL DEFAULT '',
    duration_or_shift TEXT NOT NULL DEFAULT '',
    certificate_support TEXT NOT NULL DEFAULT '',
    event_date TEXT NOT NULL DEFAULT '',
    event_time TEXT NOT NULL DEFAULT '',
    category_details TEXT NOT NULL DEFAULT '{}',
    apply_mode TEXT NOT NULL CHECK(apply_mode IN ('quick','direct','external')),
    external_url TEXT NOT NULL DEFAULT '',
    direct_contact TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','live','flagged','rejected','closed','grace','deleted')),
    flag_reason TEXT NOT NULL DEFAULT '',
    rejection_reason TEXT NOT NULL DEFAULT '',
    manage_token TEXT NOT NULL UNIQUE,
    renewals_count INTEGER NOT NULL DEFAULT 0,
    views_count INTEGER NOT NULL DEFAULT 0,
    clicks_count INTEGER NOT NULL DEFAULT 0,
    reminded_7d INTEGER NOT NULL DEFAULT 0,
    reminded_1d INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    approved_at DATETIME,
    expires_at DATETIME,
    grace_until DATETIME
);

CREATE INDEX IF NOT EXISTS idx_opportunities_status_cat ON opportunities(status, category);
CREATE INDEX IF NOT EXISTS idx_opportunities_expires ON opportunities(status, expires_at, grace_until);

CREATE TABLE IF NOT EXISTS applications (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    opportunity_id INTEGER NOT NULL REFERENCES opportunities(id) ON DELETE CASCADE,
    full_name TEXT NOT NULL,
    contact TEXT NOT NULL,
    education_level TEXT NOT NULL,
    availability TEXT NOT NULL DEFAULT 'Flexible',
    note TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_applications_opp ON applications(opportunity_id, created_at DESC);

CREATE TABLE IF NOT EXISTS search_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    query TEXT NOT NULL,
    category TEXT NOT NULL DEFAULT 'all',
    results_count INTEGER NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_search_logs_created ON search_logs(created_at DESC);

CREATE TABLE IF NOT EXISTS rate_limits (
    key_hash TEXT PRIMARY KEY,
    window_start DATETIME NOT NULL,
    hits INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS organizers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL UNIQUE,
    full_name TEXT NOT NULL DEFAULT '',
    role_title TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    organization TEXT NOT NULL DEFAULT '',
    org_website TEXT NOT NULL DEFAULT '',
    portal_token TEXT NOT NULL UNIQUE,
    verified INTEGER NOT NULL DEFAULT 0,
    password_hash TEXT NOT NULL DEFAULT '',
    setup_token_hash TEXT NOT NULL DEFAULT '',
    setup_token_expires_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
