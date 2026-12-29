package notify

import (
	"fmt"
	"html"
	"strings"
)

func renderEmailHTML(heading, intro, callout, ctaLabel, ctaURL, secondaryNote string) string {
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html><body style="margin:0;padding:24px;background:#f4f5f0;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;color:#1a1c1a;">`)
	b.WriteString(`<table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="max-width:560px;margin:0 auto;background:#ffffff;border:1px solid #d4d6ce;border-radius:6px;overflow:hidden;">`)
	b.WriteString(`<tr><td style="background:#121412;padding:18px 24px;color:#ffffff;font-weight:700;font-size:16px;letter-spacing:0.3px;">The Billboard <span style="color:#fb923c;font-weight:500;font-size:12px;margin-left:6px;">Open Opportunity Board</span></td></tr>`)
	b.WriteString(`<tr><td style="padding:24px;">`)
	fmt.Fprintf(&b, `<h1 style="margin:0 0 12px 0;font-size:20px;line-height:1.3;color:#121412;">%s</h1>`, html.EscapeString(heading))
	fmt.Fprintf(&b, `<p style="margin:0 0 16px 0;font-size:15px;line-height:1.55;color:#2e312d;">%s</p>`, html.EscapeString(intro))
	if callout != "" {
		fmt.Fprintf(&b, `<div style="margin:0 0 18px 0;padding:12px 14px;background:#f9faf6;border:1px solid #e2e4dc;border-radius:4px;font-size:14px;line-height:1.5;color:#2e312d;">%s</div>`, html.EscapeString(callout))
	}
	if ctaLabel != "" && ctaURL != "" {
		fmt.Fprintf(&b, `<p style="margin:0 0 18px 0;"><a href="%s" style="display:inline-block;background:#c2410c;color:#ffffff;text-decoration:none;font-weight:600;font-size:14px;padding:11px 18px;border-radius:4px;">%s</a></p>`, html.EscapeString(ctaURL), html.EscapeString(ctaLabel))
		fmt.Fprintf(&b, `<p style="margin:0 0 12px 0;font-size:12px;line-height:1.5;color:#5c605a;word-break:break-all;">Or copy this link:<br>%s</p>`, html.EscapeString(ctaURL))
	}
	if secondaryNote != "" {
		fmt.Fprintf(&b, `<p style="margin:12px 0 0 0;font-size:13px;line-height:1.5;color:#5c605a;">%s</p>`, html.EscapeString(secondaryNote))
	}
	b.WriteString(`</td></tr>`)
	b.WriteString(`<tr><td style="padding:14px 24px;background:#f9faf6;border-top:1px solid #e2e4dc;font-size:12px;color:#6c706a;">The Billboard · Every skill. Every opportunity. One open board.</td></tr>`)
	b.WriteString(`</table></body></html>`)
	return b.String()
}

// SendSubmissionReceived notifies a coordinator that their submission is queued for admin review.
func (m *Mailer) SendSubmissionReceived(to, title string) error {
	subj := "Received for review — " + title
	text := fmt.Sprintf("Thanks for submitting %q to The Billboard.\n\nAn admin will review your submission shortly. Once approved, we will email you a link to access your Coordinator Portal (or set your Coordinator password if this is your first listing).\n", title)
	htm := renderEmailHTML(
		"Submission Received",
		fmt.Sprintf("Thanks for submitting %q to The Billboard.", title),
		"An admin will review your listing shortly. Once approved, we'll email your Coordinator Portal link (or a one-time password setup link if this is your first listing).",
		"", "", "No action is needed from you right now.",
	)
	return m.SendMultipart(to, subj, text, htm)
}

// SendApprovedSetup notifies a first-time coordinator that their listing is live and sends a 48h password setup link.
func (m *Mailer) SendApprovedSetup(to, title, setupURL, loginURL string) error {
	subj := "Approved: Set your Coordinator Password — " + title
	text := fmt.Sprintf("Your listing %q has been approved and is now live on The Billboard!\n\nSet your Coordinator Portal password using this one-time link (valid for 48 hours):\n%s\n\nOnce set, you can sign in anytime at:\n%s\n", title, setupURL, loginURL)
	htm := renderEmailHTML(
		"Your Listing Is Live!",
		fmt.Sprintf("Your submission %q has been approved and published on The Billboard.", title),
		"Use the one-time link below (valid for 48 hours) to create your Coordinator Portal password so you can track views, clicks, and applicants.",
		"Set Coordinator Password",
		setupURL,
		"After setting your password, sign in anytime at "+loginURL,
	)
	return m.SendMultipart(to, subj, text, htm)
}

// SendApprovedLive notifies an existing coordinator that their new listing is live.
func (m *Mailer) SendApprovedLive(to, title, loginURL, manageURL string) error {
	subj := "Approved: Your listing is live — " + title
	text := fmt.Sprintf("Your listing %q has been approved and is now live on The Billboard!\n\nSign in to your Coordinator Portal to view analytics & applicants:\n%s\n\nDirect listing manage link:\n%s\n", title, loginURL, manageURL)
	htm := renderEmailHTML(
		"Your Listing Is Live!",
		fmt.Sprintf("Your submission %q has been approved and published on The Billboard.", title),
		"Sign in to your Coordinator Portal to track views, engagement, and student applications.",
		"Open Coordinator Portal",
		loginURL,
		"Direct listing manage link: "+manageURL,
	)
	return m.SendMultipart(to, subj, text, htm)
}

// SendListingRejected notifies a coordinator why their listing was not approved.
func (m *Mailer) SendListingRejected(to, title, reason, postURL string) error {
	subj := "Update on your listing — " + title
	text := fmt.Sprintf("Your submission %q was not approved for The Billboard.\n\nReason: %s\n\nYou can submit an updated listing at %s.\n", title, reason, postURL)
	htm := renderEmailHTML(
		"Listing Not Approved",
		fmt.Sprintf("Your submission %q could not be published on The Billboard.", title),
		"Reason: "+reason,
		"Submit Updated Listing",
		postURL,
		"Update the missing details and resubmit anytime.",
	)
	return m.SendMultipart(to, subj, text, htm)
}

// SendAdminSetupLink sends an admin-issued 48h one-time password setup/reset link to a coordinator.
func (m *Mailer) SendAdminSetupLink(to, setupURL string) error {
	subj := "Your Coordinator Portal Setup Link — The Billboard"
	text := fmt.Sprintf("Use this one-time link (valid for 48 hours) to set or reset your Coordinator Portal password:\n\n%s\n", setupURL)
	htm := renderEmailHTML(
		"Coordinator Portal Access",
		"An admin generated a one-time password setup link for your Coordinator Portal account.",
		"This link is valid for 48 hours and can only be used once.",
		"Set or Reset Password",
		setupURL,
		"If you did not expect this email, you can safely ignore it.",
	)
	return m.SendMultipart(to, subj, text, htm)
}

// SendPasswordReset sends a 1-hour self-service password reset link to a verified coordinator.
func (m *Mailer) SendPasswordReset(to, setupURL string) error {
	subj := "Reset your Coordinator Password — The Billboard"
	text := fmt.Sprintf("Use this one-time link (valid for 1 hour) to set or reset your Coordinator Portal password:\n\n%s\n\nIf you did not request this, you can safely ignore this email.\n", setupURL)
	htm := renderEmailHTML(
		"Reset Your Password",
		"We received a request to reset your Coordinator Portal password.",
		"This one-time link expires in 1 hour.",
		"Reset Coordinator Password",
		setupURL,
		"If you did not request this reset, no changes have been made to your account.",
	)
	return m.SendMultipart(to, subj, text, htm)
}

// SendManageLinks emails legacy direct manage links when requested via /manage/resend.
func (m *Mailer) SendManageLinks(to string, lines []string, loginURL string) error {
	subj := "Your Manage Links — The Billboard"
	joined := strings.Join(lines, "\n")
	text := "Here are the private management links for your listings on The Billboard:\n\n" + joined + "\n"
	htm := renderEmailHTML(
		"Your Listing Manage Links",
		"Here are the active management links associated with your email on The Billboard:",
		joined,
		"Coordinator Login",
		loginURL,
		"Keep these links private — anyone with a manage link can view applicants for that listing.",
	)
	return m.SendMultipart(to, subj, text, htm)
}

// SendExpiryReminder sends a 7-day or 1-day renewal reminder before a listing expires.
func (m *Mailer) SendExpiryReminder(to, title, manageURL string, daysLeft int) error {
	var subj, intro, callout string
	if daysLeft <= 1 {
		subj = "Final Reminder: Your listing expires tomorrow — " + title
		intro = fmt.Sprintf("Your listing %q on The Billboard expires within 24 hours.", title)
		callout = "Renew it now for 30 more days, or it will enter a 2-day grace period before applicant data is purged."
	} else {
		subj = fmt.Sprintf("Reminder: Your listing expires in %d days — %s", daysLeft, title)
		intro = fmt.Sprintf("Your listing %q on The Billboard expires in %d days.", title, daysLeft)
		callout = "Renew or close your listing anytime from your management page."
	}
	text := fmt.Sprintf("%s\n\nRenew or manage it here:\n%s\n", intro, manageURL)
	htm := renderEmailHTML(
		"Listing Expiry Reminder",
		intro,
		callout,
		"Renew or Manage Listing",
		manageURL,
		"Once expired past the 2-day grace period, applicant PII is permanently purged.",
	)
	return m.SendMultipart(to, subj, text, htm)
}
