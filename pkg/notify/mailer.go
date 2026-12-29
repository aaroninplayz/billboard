package notify

import (
	"fmt"
	"log"
	"net/smtp"

	"thebillboard/pkg/config"
)

// Mailer sends transactional notifications (poster manage links, expiry reminders).
// When SMTP_HOST is unset, it logs emails cleanly for local development.
type Mailer struct {
	cfg config.Config
}

// New creates a Mailer using runtime config.
func New(cfg config.Config) *Mailer {
	return &Mailer{cfg: cfg}
}

// IsConfigured reports whether live SMTP delivery is enabled.
func (m *Mailer) IsConfigured() bool {
	return m.cfg.SMTPHost != ""
}

// Send delivers an email or logs it if SMTP is unconfigured.
func (m *Mailer) Send(to, subject, body string) error {
	if to == "" {
		return nil
	}
	if m.cfg.SMTPHost == "" {
		log.Printf("[MAIL DEV] To=%s | Subject=%q\n%s\n", to, subject, body)
		return nil
	}
	addr := m.cfg.SMTPHost + ":" + m.cfg.SMTPPort
	var auth smtp.Auth
	if m.cfg.SMTPUser != "" {
		auth = smtp.PlainAuth("", m.cfg.SMTPUser, m.cfg.SMTPPass, m.cfg.SMTPHost)
	}
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		m.cfg.SMTPFrom, to, subject, body)
	return smtp.SendMail(addr, auth, m.cfg.SMTPFrom, []string{to}, []byte(msg))
}
