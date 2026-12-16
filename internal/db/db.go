package db

import (
	"database/sql"
	_ "embed"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed migrations.sql
var migrationsSQL string

// Open initializes the SQLite connection, runs migrations, and seeds initial data if empty.
func Open(path string) (*sql.DB, error) {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	conn.SetMaxOpenConns(1) // SQLite single-writer best practice

	if _, err := conn.Exec(migrationsSQL); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}
	if err := seedIfEmpty(conn); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("seed database: %w", err)
	}
	return conn, nil
}

func seedIfEmpty(conn *sql.DB) error {
	var count int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM opportunities`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	now := time.Now().UTC()
	seeds := buildSeedItems(now)

	stmt, err := conn.Prepare(`
		INSERT INTO opportunities (
			category, title, organizer_name, organizer_email, mode, location, eligibility, description,
			pay_type, pay_display, duration_or_shift, certificate_support, event_date, event_time,
			apply_mode, external_url, direct_contact, status, flag_reason, manage_token,
			views_count, clicks_count, approved_at, expires_at, grace_until
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, s := range seeds {
		var approvedAt any
		var expiresAt any
		var graceUntil any
		if s.status == "live" {
			approvedAt = now.Add(-s.approvedOffset)
			expiresAt = s.exp
			graceUntil = s.exp.Add(48 * time.Hour)
		}
		if _, err := stmt.Exec(
			s.cat, s.title, s.org, s.email, s.mode, s.loc, s.elig, s.desc,
			s.payType, s.payDisp, s.dur, s.cert, s.evDate, s.evTime,
			s.applyMode, s.extURL, s.direct, s.status, s.flag, s.token,
			s.views, s.clicks, approvedAt, expiresAt, graceUntil,
		); err != nil {
			return err
		}
	}

	// Seed 2 realistic Quick Apply rows on listing #3 (Community Media Intern) for demo Manage View
	_, err = conn.Exec(`
		INSERT INTO applications (opportunity_id, full_name, contact, education_level, availability, note)
		VALUES
			(3, 'Priya Nair', '+91 98451 22334', 'College / University Student', 'Weekends', 'I handle posters and social media for our youth club.'),
			(3, 'Karthik Rao', 'karthik.rao@example.edu', 'College / University Student', 'Flexible', 'Strong bilingual writing in English and Kannada.')
	`)
	if err != nil {
		return err
	}

	// Seed sample search demand logs for Admin Analytics
	_, err = conn.Exec(`
		INSERT INTO search_logs (query, results_count)
		VALUES ('internship', 1), ('internship', 1), ('solar', 1), ('graphic design', 0), ('graphic design', 0), ('tally', 0)
	`)
	return err
}
