package lifecycle

import (
	"testing"
	"time"

	"thebillboard/internal/config"
	"thebillboard/internal/db"
	"thebillboard/internal/notify"
)

func TestLifecycleSweepRemindersGraceAndPurge(t *testing.T) {
	conn, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer conn.Close()

	cfg := config.Config{BaseURL: "http://localhost:8080"}
	mailer := notify.New(cfg)

	// Listing #1 expires in 5 days -> should trigger 7d reminder
	if _, err := conn.Exec(`UPDATE opportunities SET expires_at = ? WHERE id = 1`, time.Now().UTC().Add(5*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	// Listing #2 expired 1h ago, grace_until is +47h in future -> sweep 1 moves to 'grace' without purging yet
	pastExp := time.Now().UTC().Add(-1 * time.Hour)
	futureGrace := time.Now().UTC().Add(47 * time.Hour)
	if _, err := conn.Exec(`UPDATE opportunities SET expires_at = ?, grace_until = ? WHERE id = 2`, pastExp, futureGrace); err != nil {
		t.Fatal(err)
	}

	if err := RunSweep(t.Context(), conn, mailer, cfg); err != nil {
		t.Fatalf("sweep 1: %v", err)
	}

	var rem7 int
	_ = conn.QueryRow(`SELECT reminded_7d FROM opportunities WHERE id = 1`).Scan(&rem7)
	if rem7 != 1 {
		t.Errorf("expected reminded_7d=1 for listing #1, got %d", rem7)
	}

	var status2 string
	_ = conn.QueryRow(`SELECT status FROM opportunities WHERE id = 2`).Scan(&status2)
	if status2 != "grace" {
		t.Errorf("expected listing #2 to transition to grace, got %q", status2)
	}

	// Now expire grace_until -> sweep 2 should hard-purge listing #2
	if _, err := conn.Exec(`UPDATE opportunities SET grace_until = ? WHERE id = 2`, time.Now().UTC().Add(-1*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := RunSweep(t.Context(), conn, mailer, cfg); err != nil {
		t.Fatalf("sweep 2: %v", err)
	}
	var count2 int
	_ = conn.QueryRow(`SELECT COUNT(*) FROM opportunities WHERE id = 2`).Scan(&count2)
	if count2 != 0 {
		t.Errorf("expected listing #2 to be hard-purged after grace period, count=%d", count2)
	}
}
