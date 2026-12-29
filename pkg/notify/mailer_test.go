package notify

import (
	"testing"

	"thebillboard/pkg/config"
)

func TestAllEmailTemplatesRenderCleanly(t *testing.T) {
	m := New(config.Config{BaseURL: "http://localhost:8080"}) // dev log mode (SMTPHost empty)

	cases := []struct {
		name string
		fn   func() error
	}{
		{"SubmissionReceived", func() error { return m.SendSubmissionReceived("c@example.org", "Go Intern") }},
		{"ApprovedSetup", func() error {
			return m.SendApprovedSetup("c@example.org", "Go Intern", "http://localhost:8080/coordinator/setup?token=abc", "http://localhost:8080/coordinator/login")
		}},
		{"ApprovedLive", func() error {
			return m.SendApprovedLive("c@example.org", "Go Intern", "http://localhost:8080/coordinator/login", "http://localhost:8080/manage/tok")
		}},
		{"ListingRejected", func() error {
			return m.SendListingRejected("c@example.org", "Go Intern", "Incomplete details", "http://localhost:8080/post")
		}},
		{"AdminSetupLink", func() error {
			return m.SendAdminSetupLink("c@example.org", "http://localhost:8080/coordinator/setup?token=abc")
		}},
		{"PasswordReset", func() error {
			return m.SendPasswordReset("c@example.org", "http://localhost:8080/coordinator/setup?token=xyz")
		}},
		{"ManageLinks", func() error {
			return m.SendManageLinks("c@example.org", []string{"- Go Intern (live): http://localhost:8080/manage/tok"}, "http://localhost:8080/coordinator/login")
		}},
		{"ExpiryReminder7d", func() error {
			return m.SendExpiryReminder("c@example.org", "Go Intern", "http://localhost:8080/manage/tok", 7)
		}},
		{"ExpiryReminder1d", func() error {
			return m.SendExpiryReminder("c@example.org", "Go Intern", "http://localhost:8080/manage/tok", 1)
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(); err != nil {
				t.Fatalf("%s failed: %v", tc.name, err)
			}
		})
	}
}
