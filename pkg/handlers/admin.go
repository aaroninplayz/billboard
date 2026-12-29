package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"thebillboard/pkg/security"
	"thebillboard/pkg/store"
)

func (a *App) requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	if !security.VerifyAdminSession(r, a.Config.SessionSecret) {
		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
		return false
	}
	return true
}

// HandleAdminLoginPage renders the coordinator login page.
func (a *App) HandleAdminLoginPage(w http.ResponseWriter, r *http.Request) {
	if security.VerifyAdminSession(r, a.Config.SessionSecret) {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	a.render(w, "admin_login.html", http.StatusOK, map[string]any{
		"Title":     "Coordinator Login",
		"CSRFToken": security.EnsureCSRFCookie(w, r),
	})
}

// HandleAdminLoginSubmit verifies the coordinator password and sets the session cookie.
func (a *App) HandleAdminLoginSubmit(w http.ResponseWriter, r *http.Request) {
	if !security.ValidateCSRF(r) {
		http.Error(w, "Invalid form token.", http.StatusForbidden)
		return
	}
	if !a.Limiter.Allow(r) {
		http.Error(w, "Too many attempts. Please wait a minute.", http.StatusTooManyRequests)
		return
	}
	pw := r.FormValue("password")
	if !security.CheckPassword(pw, a.Config.AdminPassword) {
		a.render(w, "admin_login.html", http.StatusUnauthorized, map[string]any{
			"Title":     "Coordinator Login",
			"CSRFToken": security.EnsureCSRFCookie(w, r),
			"Error":     "Incorrect coordinator password.",
		})
		return
	}
	security.SetAdminCookie(w, r, a.Config.SessionSecret)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// HandleAdminLogout clears the admin session cookie.
func (a *App) HandleAdminLogout(w http.ResponseWriter, r *http.Request) {
	if !security.ValidateCSRF(r) {
		http.Error(w, "Invalid form token.", http.StatusForbidden)
		return
	}
	security.ClearAdminCookie(w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// HandleAdminDashboard renders the moderation queue and zero-PII aggregate analytics.
func (a *App) HandleAdminDashboard(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	queue, err := a.Store.GetAdminModerationQueue(r.Context())
	if err != nil {
		http.Error(w, "failed to load queue", http.StatusInternalServerError)
		return
	}
	analytics, err := a.Store.GetAdminAnalytics(r.Context())
	if err != nil {
		http.Error(w, "failed to load analytics", http.StatusInternalServerError)
		return
	}
	liveList, err := a.Store.GetAdminLiveListings(r.Context())
	if err != nil {
		http.Error(w, "failed to load live listings", http.StatusInternalServerError)
		return
	}
	a.render(w, "admin.html", http.StatusOK, map[string]any{
		"Title":        "Coordinator Dashboard",
		"Queue":        queue,
		"LiveListings": liveList,
		"Analytics":    analytics,
		"CSRFToken":    security.EnsureCSRFCookie(w, r),
		"Message":      r.URL.Query().Get("msg"),
	})
}

// HandleAdminClose unpublishes a live listing from the public board.
func (a *App) HandleAdminClose(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	if !security.ValidateCSRF(r) {
		http.Error(w, "Invalid form token.", http.StatusForbidden)
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := a.Store.AdminCloseListing(r.Context(), id); errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/admin?msg=Listing+unpublished+from+board", http.StatusSeeOther)
}

// HandleAdminLifecycleSweep triggers a manual expiry/reminder/purge sweep.
func (a *App) HandleAdminLifecycleSweep(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	if !security.ValidateCSRF(r) {
		http.Error(w, "Invalid form token.", http.StatusForbidden)
		return
	}
	if a.SweepFunc != nil {
		if err := a.SweepFunc(r.Context()); err != nil {
			http.Error(w, "lifecycle sweep failed", http.StatusInternalServerError)
			return
		}
	}
	http.Redirect(w, r, "/admin?msg=Lifecycle+sweep+completed", http.StatusSeeOther)
}

// HandleAdminApprove approves a pending/flagged listing and notifies the organizer.
func (a *App) HandleAdminApprove(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	if !security.ValidateCSRF(r) {
		http.Error(w, "Invalid form token.", http.StatusForbidden)
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	opp, err := a.Store.ApproveOpportunity(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "failed to approve listing", http.StatusInternalServerError)
		return
	}

	org, _ := a.Store.VerifyOrganizerByEmail(r.Context(), opp.OrganizerEmail, opp.OrganizerName, security.NewToken(24))
	portalURL := fmt.Sprintf("%s/organizer/%s", a.Config.BaseURL, org.PortalToken)
	manageURL := fmt.Sprintf("%s/manage/%s", a.Config.BaseURL, opp.ManageToken)
	_ = a.Mailer.Send(opp.OrganizerEmail, "Approved: Your listing is live — "+opp.Title,
		fmt.Sprintf("Your listing %q has been verified and is now live on The Billboard!\n\nOpen your Organizer Portal (all listings, tracking & applicants):\n%s\n\nDirect manage link for this listing:\n%s\n", opp.Title, portalURL, manageURL))

	http.Redirect(w, r, "/admin?msg=Listing+approved+and+published", http.StatusSeeOther)
}

// HandleAdminReject rejects a listing with a coordinator reason.
func (a *App) HandleAdminReject(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	if !security.ValidateCSRF(r) {
		http.Error(w, "Invalid form token.", http.StatusForbidden)
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	reason := strings.TrimSpace(r.FormValue("reason"))
	if reason == "" {
		reason = "Did not meet board guidelines"
	}
	if err := a.Store.RejectOpportunity(r.Context(), id, reason); errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/admin?msg=Listing+rejected", http.StatusSeeOther)
}
