package db

import (
	"database/sql"
	_ "embed"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

//go:embed migrations.sql
var migrationsSQL string

//go:embed migrations_pg.sql
var migrationsPGSQL string

// IsPostgres reports whether conn is backed by PostgreSQL (pgx stdlib driver).
func IsPostgres(conn *sql.DB) bool {
	if conn == nil {
		return false
	}
	_, ok := conn.Driver().(*stdlib.Driver)
	return ok
}

// Rebind converts `?` placeholders to `$1, $2, ...` when targeting PostgreSQL.
func Rebind(query string, isPG bool) string {
	if !isPG || !strings.Contains(query, "?") {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 16)
	argIdx := 1
	inQuote := false
	for i := 0; i < len(query); i++ {
		ch := query[i]
		if ch == '\'' {
			inQuote = !inQuote
			b.WriteByte(ch)
			continue
		}
		if ch == '?' && !inQuote {
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(argIdx))
			argIdx++
			continue
		}
		b.WriteByte(ch)
	}
	return b.String()
}

// Open initializes either PostgreSQL (Supabase when dsnOrPath is a postgres:// URL)
// or local SQLite, runs migrations, and seeds initial data if empty.
func Open(dsnOrPath string) (*sql.DB, error) {
	isPG := strings.HasPrefix(dsnOrPath, "postgres://") || strings.HasPrefix(dsnOrPath, "postgresql://")
	var (
		conn *sql.DB
		err  error
	)
	if isPG {
		pgCfg, err := pgx.ParseConfig(dsnOrPath)
		if err != nil {
			return nil, fmt.Errorf("parse postgres config: %w", err)
		}
		// Simple protocol avoids prepared-statement collisions on Supabase PgBouncer transaction poolers.
		pgCfg.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
		conn = stdlib.OpenDB(*pgCfg)
		conn.SetMaxOpenConns(5)
		conn.SetMaxIdleConns(2)
		conn.SetConnMaxLifetime(5 * time.Minute)
		// Fast cold-start path: skip DDL + seed count if tables & new columns already exist.
		var probe int
		var probeStr string
		errOpp := conn.QueryRow(`SELECT 1 FROM opportunities LIMIT 1`).Scan(&probe)
		errRL := conn.QueryRow(`SELECT 1 FROM rate_limits LIMIT 1`).Scan(&probe)
		errOrg := conn.QueryRow(`SELECT 1 FROM organizers LIMIT 1`).Scan(&probe)
		errCol := conn.QueryRow(`SELECT category_details FROM opportunities LIMIT 1`).Scan(&probeStr)
		errPwd := conn.QueryRow(`SELECT password_hash FROM organizers LIMIT 1`).Scan(&probeStr)
		errSL := conn.QueryRow(`SELECT category FROM search_logs LIMIT 1`).Scan(&probeStr)
		errRes := conn.QueryRow(`SELECT 1 FROM opportunities WHERE manage_token = 'res-evt-002' LIMIT 1`).Scan(&probe)
		errB2 := conn.QueryRow(`SELECT 1 FROM opportunities WHERE manage_token = 'batch2-evt-008' LIMIT 1`).Scan(&probe)
		if errOpp == nil && errRL == nil && errOrg == nil && errCol == nil && errPwd == nil && errSL == nil && errRes == nil && errB2 == nil {
			return conn, nil
		}
		if _, err := conn.Exec(migrationsPGSQL); err != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("run postgres migrations: %w", err)
		}
		_, _ = conn.Exec(`ALTER TABLE opportunities ADD COLUMN IF NOT EXISTS category_details TEXT NOT NULL DEFAULT '{}'`)
		_, _ = conn.Exec(`ALTER TABLE organizers ADD COLUMN IF NOT EXISTS password_hash TEXT NOT NULL DEFAULT ''`)
		_, _ = conn.Exec(`ALTER TABLE organizers ADD COLUMN IF NOT EXISTS setup_token_hash TEXT NOT NULL DEFAULT ''`)
		_, _ = conn.Exec(`ALTER TABLE organizers ADD COLUMN IF NOT EXISTS setup_token_expires_at TIMESTAMPTZ`)
		_, _ = conn.Exec(`ALTER TABLE search_logs ADD COLUMN IF NOT EXISTS category TEXT NOT NULL DEFAULT 'all'`)
	} else {
		conn, err = sql.Open("sqlite", dsnOrPath)
		if err != nil {
			return nil, fmt.Errorf("open sqlite: %w", err)
		}
		conn.SetMaxOpenConns(1) // SQLite single-writer best practice
		if _, err := conn.Exec(migrationsSQL); err != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("run migrations: %w", err)
		}
		// Ensure category_details exists on pre-existing local SQLite databases
		var probeStr string
		if err := conn.QueryRow(`SELECT category_details FROM opportunities LIMIT 1`).Scan(&probeStr); err != nil && err != sql.ErrNoRows {
			_, _ = conn.Exec(`ALTER TABLE opportunities ADD COLUMN category_details TEXT NOT NULL DEFAULT '{}'`)
		}
		if err := conn.QueryRow(`SELECT password_hash FROM organizers LIMIT 1`).Scan(&probeStr); err != nil && err != sql.ErrNoRows {
			_, _ = conn.Exec(`ALTER TABLE organizers ADD COLUMN password_hash TEXT NOT NULL DEFAULT ''`)
			_, _ = conn.Exec(`ALTER TABLE organizers ADD COLUMN setup_token_hash TEXT NOT NULL DEFAULT ''`)
			_, _ = conn.Exec(`ALTER TABLE organizers ADD COLUMN setup_token_expires_at DATETIME`)
		}
		if err := conn.QueryRow(`SELECT category FROM search_logs LIMIT 1`).Scan(&probeStr); err != nil && err != sql.ErrNoRows {
			_, _ = conn.Exec(`ALTER TABLE search_logs ADD COLUMN category TEXT NOT NULL DEFAULT 'all'`)
		}
	}

	if err := seedIfEmpty(conn, isPG); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("seed database: %w", err)
	}
	return conn, nil
}

func seedIfEmpty(conn *sql.DB, isPG bool) error {
	var count int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM opportunities`).Scan(&count); err != nil {
		return err
	}
	now := time.Now().UTC()
	seeds := buildSeedItems(now)
	if count >= len(seeds) {
		return nil
	}

	insertSQL := Rebind(`
		INSERT INTO opportunities (
			category, title, organizer_name, organizer_email, mode, location, eligibility, description,
			pay_type, pay_display, duration_or_shift, certificate_support, event_date, event_time,
			category_details, apply_mode, external_url, direct_contact, status, flag_reason, manage_token,
			views_count, clicks_count, approved_at, expires_at, grace_until
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (manage_token) DO NOTHING
	`, isPG)

	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, s := range seeds {
		var approvedAt any
		var expiresAt any
		var graceUntil any
		if s.status == "live" {
			approvedAt = now.Add(-s.approvedOffset)
			expiresAt = s.exp
			graceUntil = s.exp.Add(48 * time.Hour)
		}
		catDetails := s.catDetails
		if catDetails == "" {
			catDetails = "{}"
		}
		if _, err := tx.Exec(insertSQL,
			s.cat, s.title, s.org, s.email, s.mode, s.loc, s.elig, s.desc,
			s.payType, s.payDisp, s.dur, s.cert, s.evDate, s.evTime,
			catDetails, s.applyMode, s.extURL, s.direct, s.status, s.flag, s.token,
			s.views, s.clicks, approvedAt, expiresAt, graceUntil,
		); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	// Seed 2 realistic Quick Apply rows on the AICTE/internship listing for demo Manage View
	var appCount int
	_ = conn.QueryRow(`SELECT COUNT(*) FROM applications`).Scan(&appCount)
	if appCount == 0 {
		var demoOppID int64
		if err := conn.QueryRow(`SELECT id FROM opportunities WHERE manage_token = 'demo-manage-token-int-003'`).Scan(&demoOppID); err == nil {
			appSQL := Rebind(`
				INSERT INTO applications (opportunity_id, full_name, contact, education_level, availability, note)
				VALUES
					(?, 'Priya Nair', '+91 98451 22334', 'College / University Student', 'Weekends', 'I handle posters and social media for our youth club.'),
					(?, 'Karthik Rao', 'karthik.rao@example.edu', 'College / University Student', 'Flexible', 'Strong bilingual writing in English and Kannada.')
			`, isPG)
			if _, err := conn.Exec(appSQL, demoOppID, demoOppID); err != nil {
				return err
			}
		}
	}

	// Seed sample search demand logs for Admin Analytics
	var logCount int
	_ = conn.QueryRow(`SELECT COUNT(*) FROM search_logs`).Scan(&logCount)
	if logCount == 0 {
		_, err = conn.Exec(`
			INSERT INTO search_logs (query, results_count)
			VALUES ('internship', 1), ('internship', 1), ('solar', 1), ('graphic design', 0), ('graphic design', 0), ('tally', 0)
		`)
		return err
	}
	return nil
}
