package lifecycle

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"thebillboard/internal/config"
	"thebillboard/internal/db"
	"thebillboard/internal/notify"
)

type reminderTarget struct {
	id    int64
	title string
	email string
	token string
}

// RunSweep executes one lifecycle pass:
// 1. Send 7-day and 1-day expiry reminders for ongoing listings.
// 2. Move expired live listings to 'grace' (2-day soft-delete grace period).
// 3. Permanently purge 'grace' listings (and cascade-delete their PII applications) after grace_until.
func RunSweep(ctx context.Context, conn *sql.DB, mailer *notify.Mailer, cfg config.Config) error {
	now := time.Now().UTC()
	isPG := db.IsPostgres(conn)

	// 1a. 7-day reminders
	if err := processReminders(ctx, conn, isPG, mailer, cfg, "reminded_7d", now.Add(7*24*time.Hour), now,
		"Reminder: Your listing expires in 7 days — ",
		"Your listing %q on The Billboard expires in 7 days.\n\nRenew or manage it here:\n%s\n",
	); err != nil {
		return err
	}

	// 1b. 1-day reminders
	if err := processReminders(ctx, conn, isPG, mailer, cfg, "reminded_1d", now.Add(24*time.Hour), now,
		"Final Reminder: Your listing expires tomorrow — ",
		"Your listing %q on The Billboard expires within 24 hours.\n\nRenew it for 30 more days here:\n%s\n",
	); err != nil {
		return err
	}

	// 2. Move expired live listings into 2-day grace period
	if _, err := conn.ExecContext(ctx, db.Rebind(`
		UPDATE opportunities
		SET status = 'grace'
		WHERE status = 'live' AND expires_at IS NOT NULL AND expires_at <= ?
	`, isPG), now); err != nil {
		return err
	}

	// 3. Hard-purge expired grace-period listings (cascades to applications PII)
	res, err := conn.ExecContext(ctx, db.Rebind(`
		DELETE FROM opportunities
		WHERE status = 'grace' AND grace_until IS NOT NULL AND grace_until <= ?
	`, isPG), now)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		log.Printf("[LIFECYCLE] Hard-purged %d expired listing(s) and associated applicant PII", n)
	}
	return nil
}

func processReminders(
	ctx context.Context,
	conn *sql.DB,
	isPG bool,
	mailer *notify.Mailer,
	cfg config.Config,
	flagCol string,
	upperBound, lowerBound time.Time,
	subjectPrefix, bodyTmpl string,
) error {
	query := db.Rebind(fmt.Sprintf(`
		SELECT id, title, organizer_email, manage_token
		FROM opportunities
		WHERE status = 'live' AND category != 'events' AND %s = 0
		  AND expires_at IS NOT NULL AND expires_at <= ? AND expires_at > ?
	`, flagCol), isPG)

	rows, err := conn.QueryContext(ctx, query, upperBound, lowerBound)
	if err != nil {
		return err
	}
	var targets []reminderTarget
	for rows.Next() {
		var t reminderTarget
		if err := rows.Scan(&t.id, &t.title, &t.email, &t.token); err != nil {
			_ = rows.Close()
			return err
		}
		targets = append(targets, t)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()

	// Update after closing rows so SQLite MaxOpenConns(1) never deadlocks.
	updateSQL := db.Rebind(fmt.Sprintf(`UPDATE opportunities SET %s = 1 WHERE id = ?`, flagCol), isPG)
	for _, t := range targets {
		link := fmt.Sprintf("%s/manage/%s", cfg.BaseURL, t.token)
		_ = mailer.Send(t.email, subjectPrefix+t.title, fmt.Sprintf(bodyTmpl, t.title, link))
		if _, err := conn.ExecContext(ctx, updateSQL, t.id); err != nil {
			return err
		}
	}
	return nil
}
