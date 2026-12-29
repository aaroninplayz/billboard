package notify

import (
	"fmt"
	"log"
	"net/smtp"
	"strings"

	"thebillboard/pkg/config"
)

// Mailer sends transactional notifications (coordinator setup links, approvals, rejections, expiry reminders).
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

// Send delivers a plain-text email or logs it if SMTP is unconfigured.
func (m *Mailer) Send(to, subject, body string) error {
	if to == "" {
		return nil
	}
	if m.cfg.SMTPHost == "" {
		log.Printf("[MAIL DEV] To=%s | Subject=%q\n%s\n", to, subject, body)
		return nil
	}
	msg := fmt.Sprintf("From: The Billboard <%s>\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		m.cfg.SMTPFrom, to, sanitizeHeader(subject), body)
	return m.deliver(to, msg)
}

// SendMultipart delivers a MIME multipart/alternative email (plain text + HTML) or logs it in dev.
func (m *Mailer) SendMultipart(to, subject, textBody, htmlBody string) error {
	if to == "" {
		return nil
	}
	if m.cfg.SMTPHost == "" {
		log.Printf("[MAIL DEV] To=%s | Subject=%q\n%s\n", to, subject, textBody)
		return nil
	}
	const boundary = "thebillboard-alt-boundary-v1"
	var b strings.Builder
	fmt.Fprintf(&b, "From: The Billboard <%s>\r\n", m.cfg.SMTPFrom)
	fmt.Fprintf(&b, "To: %s\r\n", to)
	fmt.Fprintf(&b, "Subject: %s\r\n", sanitizeHeader(subject))
	b.WriteString("MIME-Version: 1.0\r\n")
	fmt.Fprintf(&b, "Content-Type: multipart/alternative; boundary=%q\r\n\r\n", boundary)

	fmt.Fprintf(&b, "--%s\r\n", boundary)
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n\r\n")
	b.WriteString(textBody)
	b.WriteString("\r\n\r\n")

	fmt.Fprintf(&b, "--%s\r\n", boundary)
	b.WriteString("Content-Type: text/html; charset=UTF-8\r\n\r\n")
	b.WriteString(htmlBody)
	b.WriteString("\r\n\r\n")

	fmt.Fprintf(&b, "--%s--\r\n", boundary)
	return m.deliver(to, b.String())
}

func (m *Mailer) deliver(to, rawMsg string) error {
	addr := m.cfg.SMTPHost + ":" + m.cfg.SMTPPort
	var auth smtp.Auth
	if m.cfg.SMTPUser != "" {
		auth = smtp.PlainAuth("", m.cfg.SMTPUser, m.cfg.SMTPPass, m.cfg.SMTPHost)
	}
	return smtp.SendMail(addr, auth, m.cfg.SMTPFrom, []string{to}, []byte(rawMsg))
}

func sanitizeHeader(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
}
