package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"thebillboard/pkg/models"
	"thebillboard/pkg/security"
	"thebillboard/pkg/store"
)

func (a *App) requireCoordinator(w http.ResponseWriter, r *http.Request) (string, bool) {
	email, ok := security.VerifyCoordinatorSession(r, a.Config.SessionSecret)
	if !ok {
		http.Redirect(w, r, "/coordinator/login", http.StatusSeeOther)
		return "", false
	}
	return email, true
}

func (a *App) renderCoordinatorPortal(w http.ResponseWriter, r *http.Request, org models.Organizer, opps []models.Opportunity, apps []models.Application, authenticated bool) {
	var totalViews, totalClicks, totalApps, liveCount, pendingCount int
	for _, o := range opps {
		totalViews += o.ViewsCount
		totalClicks += o.ClicksCount
		totalApps += o.ApplicationsCount
		if o.Status == models.StatusLive || o.Status == models.StatusGrace {
			liveCount++
		} else if o.Status == models.StatusPending || o.Status == models.StatusFlagged {
			pendingCount++
		}
	}
	engRate := "0%"
	if totalViews > 0 {
		engRate = fmt.Sprintf("%.1f%%", float64(totalClicks+totalApps)*100.0/float64(totalViews))
	}
	a.render(w, "organizer_portal.html", http.StatusOK, map[string]any{
		"Title":          "Coordinator Portal",
		"Organizer":      org,
		"Listings":       opps,
		"Applications":   apps,
		"TotalViews":     totalViews,
		"TotalClicks":    totalClicks,
		"TotalApps":      totalApps,
		"LiveCount":      liveCount,
		"PendingCount":   pendingCount,
		"EngagementRate": engRate,
		"Authenticated":  authenticated,
		"CSRFToken":      security.EnsureCSRFCookie(w, r),
	})
}

// HandleCoordinatorDashboard renders the authenticated coordinator's portal.
func (a *App) HandleCoordinatorDashboard(w http.ResponseWriter, r *http.Request) {
	email, ok := a.requireCoordinator(w, r)
	if !ok {
		return
	}
	org, opps, apps, err := a.Store.GetCoordinatorPortalByEmail(r.Context(), email)
	if errors.Is(err, store.ErrNotFound) {
		security.ClearCoordinatorCookie(w)
		http.Redirect(w, r, "/coordinator/login", http.StatusSeeOther)
		return
	}
	if err != nil {
		http.Error(w, "failed to load coordinator portal", http.StatusInternalServerError)
		return
	}
	a.renderCoordinatorPortal(w, r, org, opps, apps, true)
}

// HandleCoordinatorLoginPage renders the coordinator email+password login page.
func (a *App) HandleCoordinatorLoginPage(w http.ResponseWriter, r *http.Request) {
	if _, ok := security.VerifyCoordinatorSession(r, a.Config.SessionSecret); ok {
		http.Redirect(w, r, "/coordinator", http.StatusSeeOther)
		return
	}
	a.render(w, "coordinator_login.html", http.StatusOK, map[string]any{
		"Title":     "Coordinator Login",
		"CSRFToken": security.EnsureCSRFCookie(w, r),
		"Message":   r.URL.Query().Get("msg"),
	})
}

// HandleCoordinatorLoginSubmit verifies coordinator email + password and sets session cookie.
func (a *App) HandleCoordinatorLoginSubmit(w http.ResponseWriter, r *http.Request) {
	if !security.ValidateCSRF(r) {
		http.Error(w, "Invalid form token.", http.StatusForbidden)
		return
	}
	if !a.Limiter.Allow(r) {
		http.Error(w, "Too many attempts. Please wait a minute.", http.StatusTooManyRequests)
		return
	}
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	pw := r.FormValue("password")

	org, err := a.Store.GetOrganizerByEmail(r.Context(), email)
	if err != nil || !org.HasPassword() || !security.VerifyPasswordHash(pw, org.PasswordHash) {
		errMsg := "Invalid email or password."
		if err == nil && !org.HasPassword() {
			errMsg = "Your account hasn't set a password yet. Use the setup link from your approval email, or request a new one via Forgot Password."
		}
		a.render(w, "coordinator_login.html", http.StatusUnauthorized, map[string]any{
			"Title":     "Coordinator Login",
			"CSRFToken": security.EnsureCSRFCookie(w, r),
			"Email":     email,
			"Error":     errMsg,
		})
		return
	}

	security.SetCoordinatorCookie(w, r, org.Email, a.Config.SessionSecret)
	http.Redirect(w, r, "/coordinator", http.StatusSeeOther)
}

// HandleCoordinatorLogout clears the coordinator session cookie.
func (a *App) HandleCoordinatorLogout(w http.ResponseWriter, r *http.Request) {
	if !security.ValidateCSRF(r) {
		http.Error(w, "Invalid form token.", http.StatusForbidden)
		return
	}
	security.ClearCoordinatorCookie(w)
	http.Redirect(w, r, "/coordinator/login?msg=Signed+out", http.StatusSeeOther)
}

// HandleCoordinatorSetupPage renders the one-time password setup/reset page for a valid token.
func (a *App) HandleCoordinatorSetupPage(w http.ResponseWriter, r *http.Request) {
	rawToken := strings.TrimSpace(r.URL.Query().Get("token"))
	if rawToken == "" {
		a.render(w, "coordinator_setup.html", http.StatusBadRequest, map[string]any{
			"Title":        "Set Coordinator Password",
			"InvalidToken": true,
		})
		return
	}
	org, err := a.Store.GetOrganizerBySetupTokenHash(r.Context(), security.HashToken(rawToken))
	if err != nil || org.SetupTokenExpiresAt == nil || time.Now().UTC().After(*org.SetupTokenExpiresAt) {
		a.render(w, "coordinator_setup.html", http.StatusBadRequest, map[string]any{
			"Title":        "Set Coordinator Password",
			"InvalidToken": true,
		})
		return
	}
	a.render(w, "coordinator_setup.html", http.StatusOK, map[string]any{
		"Title":     "Set Coordinator Password",
		"Token":     rawToken,
		"Email":     org.Email,
		"OrgName":   org.Organization,
		"CSRFToken": security.EnsureCSRFCookie(w, r),
	})
}

// HandleCoordinatorSetupSubmit validates the one-time token, saves the bcrypt password, and signs the coordinator in.
func (a *App) HandleCoordinatorSetupSubmit(w http.ResponseWriter, r *http.Request) {
	if !security.ValidateCSRF(r) {
		http.Error(w, "Invalid form token.", http.StatusForbidden)
		return
	}
	if !a.Limiter.Allow(r) {
		http.Error(w, "Too many attempts. Please wait a minute.", http.StatusTooManyRequests)
		return
	}
	rawToken := strings.TrimSpace(r.FormValue("token"))
	pw := r.FormValue("password")
	confirm := r.FormValue("confirm_password")

	org, err := a.Store.GetOrganizerBySetupTokenHash(r.Context(), security.HashToken(rawToken))
	if err != nil || org.SetupTokenExpiresAt == nil || time.Now().UTC().After(*org.SetupTokenExpiresAt) {
		a.render(w, "coordinator_setup.html", http.StatusBadRequest, map[string]any{
			"Title":        "Set Coordinator Password",
			"InvalidToken": true,
		})
		return
	}
	if len(pw) < 8 {
		a.render(w, "coordinator_setup.html", http.StatusBadRequest, map[string]any{
			"Title":     "Set Coordinator Password",
			"Token":     rawToken,
			"Email":     org.Email,
			"OrgName":   org.Organization,
			"CSRFToken": security.EnsureCSRFCookie(w, r),
			"Error":     "Password must be at least 8 characters long.",
		})
		return
	}
	if pw != confirm {
		a.render(w, "coordinator_setup.html", http.StatusBadRequest, map[string]any{
			"Title":     "Set Coordinator Password",
			"Token":     rawToken,
			"Email":     org.Email,
			"OrgName":   org.Organization,
			"CSRFToken": security.EnsureCSRFCookie(w, r),
			"Error":     "Passwords do not match.",
		})
		return
	}

	hash, err := security.HashPassword(pw)
	if err != nil {
		http.Error(w, "failed to secure password", http.StatusInternalServerError)
		return
	}
	if err := a.Store.SetOrganizerPassword(r.Context(), org.ID, hash); err != nil {
		http.Error(w, "failed to save password", http.StatusInternalServerError)
		return
	}

	security.SetCoordinatorCookie(w, r, org.Email, a.Config.SessionSecret)
	http.Redirect(w, r, "/coordinator", http.StatusSeeOther)
}

// HandleCoordinatorForgotPage renders the password-reset / setup-link request page.
func (a *App) HandleCoordinatorForgotPage(w http.ResponseWriter, r *http.Request) {
	a.render(w, "coordinator_forgot.html", http.StatusOK, map[string]any{
		"Title":          "Coordinator Password Reset",
		"CSRFToken":      security.EnsureCSRFCookie(w, r),
		"Sent":           r.URL.Query().Get("sent") == "1",
		"SMTPConfigured": a.Mailer.IsConfigured(),
	})
}

// HandleCoordinatorForgotSubmit emails a 1-hour one-time setup/reset link to verified coordinators.
func (a *App) HandleCoordinatorForgotSubmit(w http.ResponseWriter, r *http.Request) {
	if !a.checkPublicForm(w, r) {
		return
	}
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	if email != "" {
		if org, err := a.Store.GetOrganizerByEmail(r.Context(), email); err == nil && org.Verified {
			rawTok := security.NewToken(24)
			exp := time.Now().UTC().Add(1 * time.Hour)
			if err := a.Store.SetOrganizerSetupToken(r.Context(), org.Email, security.HashToken(rawTok), exp); err == nil {
				setupURL := fmt.Sprintf("%s/coordinator/setup?token=%s", a.Config.BaseURL, rawTok)
				_ = a.Mailer.Send(org.Email, "Reset your Coordinator Password — The Billboard",
					fmt.Sprintf("Use this one-time link (valid for 1 hour) to set or reset your Coordinator Portal password:\n\n%s\n\nIf you did not request this, you can safely ignore this email.\n", setupURL))
			}
		}
	}
	http.Redirect(w, r, "/coordinator/forgot-password?sent=1", http.StatusSeeOther)
}
