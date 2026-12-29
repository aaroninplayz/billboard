package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"thebillboard/pkg/models"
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

// HandleAdminLoginPage renders the admin login page.
func (a *App) HandleAdminLoginPage(w http.ResponseWriter, r *http.Request) {
	if security.VerifyAdminSession(r, a.Config.SessionSecret) {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	a.render(w, "admin_login.html", http.StatusOK, map[string]any{
		"Title":     "Admin Login",
		"CSRFToken": security.EnsureCSRFCookie(w, r),
	})
}

// HandleAdminLoginSubmit verifies the admin password and sets the session cookie.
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
			"Title":     "Admin Login",
			"CSRFToken": security.EnsureCSRFCookie(w, r),
			"Error":     "Incorrect admin password.",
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

// HandleAdminDashboard renders the moderation queue, zero-PII analytics, listings oversight, and coordinator access recovery.
func (a *App) HandleAdminDashboard(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	if coordIDStr := strings.TrimSpace(r.URL.Query().Get("coordinator")); coordIDStr != "" {
		if coordID, err := strconv.ParseInt(coordIDStr, 10, 64); err == nil {
			if detail, cAnalytics, err := a.Store.GetAdminCoordinatorDetail(r.Context(), coordID); err == nil {
				a.render(w, "admin.html", http.StatusOK, map[string]any{
					"Title":          "Coordinator Detail — Admin",
					"CoordDetail":    &detail,
					"CoordAnalytics": cAnalytics,
					"SMTPConfigured": a.Mailer.IsConfigured(),
					"CSRFToken":      security.EnsureCSRFCookie(w, r),
					"Message":        r.URL.Query().Get("msg"),
					"SetupLink":      r.URL.Query().Get("setup_link"),
					"SetupEmail":     r.URL.Query().Get("setup_email"),
				})
				return
			}
		}
	}

	tab := r.URL.Query().Get("tab")
	if tab == "" {
		tab = "live"
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	cat := r.URL.Query().Get("cat")
	coordQ := strings.TrimSpace(r.URL.Query().Get("coord_q"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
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
	listings, totalListings, err := a.Store.GetAdminListingsPaginated(r.Context(), tab, q, cat, page, 10)
	if err != nil {
		http.Error(w, "failed to load listings", http.StatusInternalServerError)
		return
	}
	coords, err := a.Store.GetAdminCoordinatorSummaries(r.Context(), coordQ)
	if err != nil {
		http.Error(w, "failed to load coordinators", http.StatusInternalServerError)
		return
	}

	totalPages := (totalListings + 9) / 10
	if totalPages < 1 {
		totalPages = 1
	}

	a.render(w, "admin.html", http.StatusOK, map[string]any{
		"Title":          "Admin Dashboard",
		"Queue":          queue,
		"Listings":       listings,
		"TotalListings":  totalListings,
		"Page":           page,
		"TotalPages":     totalPages,
		"PrevPage":       page - 1,
		"NextPage":       page + 1,
		"HasPrev":        page > 1,
		"HasNext":        page < totalPages,
		"Coordinators":   coords,
		"Analytics":      analytics,
		"Tab":            tab,
		"Query":          q,
		"Category":       cat,
		"CoordQuery":     coordQ,
		"SMTPConfigured": a.Mailer.IsConfigured(),
		"CSRFToken":      security.EnsureCSRFCookie(w, r),
		"Message":        r.URL.Query().Get("msg"),
		"SetupLink":      r.URL.Query().Get("setup_link"),
		"SetupEmail":     r.URL.Query().Get("setup_email"),
	})
}

// HandleAdminQueuePartial renders filtered & sorted moderation queue items via HTMX.
func (a *App) HandleAdminQueuePartial(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("qq"))
	cat := r.URL.Query().Get("qcat")
	coordType := r.URL.Query().Get("qcoord")
	sortBy := r.URL.Query().Get("qsort")
	queue, err := a.Store.GetAdminModerationQueueFiltered(r.Context(), q, cat, coordType, sortBy)
	if err != nil {
		http.Error(w, "failed to load queue", http.StatusInternalServerError)
		return
	}
	a.renderPartial(w, "admin.html", "admin_queue_rows", http.StatusOK, map[string]any{
		"Queue":     queue,
		"CSRFToken": security.EnsureCSRFCookie(w, r),
	})
}

// HandleAdminTopListingsPartial renders sorted/filtered top live listings via HTMX.
func (a *App) HandleAdminTopListingsPartial(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	metric := r.URL.Query().Get("metric")
	order := r.URL.Query().Get("order")
	cat := r.URL.Query().Get("cat")
	items, err := a.Store.GetAdminTopListings(r.Context(), metric, order, cat)
	if err != nil {
		http.Error(w, "failed to load top listings", http.StatusInternalServerError)
		return
	}
	a.renderPartial(w, "admin.html", "admin_top_listings_rows", http.StatusOK, map[string]any{
		"TopListings": items,
	})
}

// HandleAdminSearchDemandPartial renders category-filtered & sorted search demand keywords via HTMX.
func (a *App) HandleAdminSearchDemandPartial(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	order := r.URL.Query().Get("order")
	cat := r.URL.Query().Get("cat")
	topKW, err := a.Store.GetAdminSearchDemand(r.Context(), cat, order)
	if err != nil {
		http.Error(w, "failed to load search demand", http.StatusInternalServerError)
		return
	}
	a.renderPartial(w, "admin.html", "admin_search_demand_rows", http.StatusOK, map[string]any{
		"TopKeywords": topKW,
	})
}

// HandleAdminListingsPartial renders only the filtered & paginated listings rows (10 per page) for HTMX.
func (a *App) HandleAdminListingsPartial(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	if coordIDStr := strings.TrimSpace(r.URL.Query().Get("coordinator")); coordIDStr != "" {
		if coordID, err := strconv.ParseInt(coordIDStr, 10, 64); err == nil {
			if detail, cAnalytics, err := a.Store.GetAdminCoordinatorDetail(r.Context(), coordID); err == nil {
				a.render(w, "admin.html", http.StatusOK, map[string]any{
					"Title":          "Coordinator Detail — Admin",
					"CoordDetail":    &detail,
					"CoordAnalytics": cAnalytics,
					"SMTPConfigured": a.Mailer.IsConfigured(),
					"CSRFToken":      security.EnsureCSRFCookie(w, r),
					"Message":        r.URL.Query().Get("msg"),
					"SetupLink":      r.URL.Query().Get("setup_link"),
					"SetupEmail":     r.URL.Query().Get("setup_email"),
				})
				return
			}
		}
	}

	tab := r.URL.Query().Get("tab")
	if tab == "" {
		tab = "live"
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	cat := r.URL.Query().Get("cat")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	listings, total, err := a.Store.GetAdminListingsPaginated(r.Context(), tab, q, cat, page, 10)
	if err != nil {
		http.Error(w, "failed to load listings", http.StatusInternalServerError)
		return
	}
	totalPages := (total + 9) / 10
	if totalPages < 1 {
		totalPages = 1
	}
	a.renderPartial(w, "admin.html", "admin_listings_rows", http.StatusOK, map[string]any{
		"Listings":      listings,
		"TotalListings": total,
		"Page":          page,
		"TotalPages":    totalPages,
		"PrevPage":      page - 1,
		"NextPage":      page + 1,
		"HasPrev":       page > 1,
		"HasNext":       page < totalPages,
		"CSRFToken":     security.EnsureCSRFCookie(w, r),
	})
}

// HandleAdminCoordinatorsPartial renders only the filtered coordinator summaries for instantaneous HTMX search.
func (a *App) HandleAdminCoordinatorsPartial(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	coordQ := strings.TrimSpace(r.URL.Query().Get("coord_q"))
	coords, err := a.Store.GetAdminCoordinatorSummaries(r.Context(), coordQ)
	if err != nil {
		http.Error(w, "failed to load coordinators", http.StatusInternalServerError)
		return
	}
	a.renderPartial(w, "admin.html", "admin_coordinators_rows", http.StatusOK, map[string]any{
		"Coordinators": coords,
		"CSRFToken":    security.EnsureCSRFCookie(w, r),
	})
}

// HandleAdminClose moves a live listing into a 2-day grace period before deletion.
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
	http.Redirect(w, r, "/admin?msg=Listing+moved+to+2-day+grace+period", http.StatusSeeOther)
}

// HandleAdminDeleteListing permanently deletes a listing and its applicant data.
func (a *App) HandleAdminDeleteListing(w http.ResponseWriter, r *http.Request) {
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
	if err := a.Store.AdminDeleteListing(r.Context(), id); errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/admin?tab=grace&msg=Listing+permanently+deleted", http.StatusSeeOther)
}

// HandleAdminEditListing updates all core creation fields on a listing from the Admin Dashboard.
func (a *App) HandleAdminEditListing(w http.ResponseWriter, r *http.Request) {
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
	opp := models.Opportunity{
		Category:           strings.TrimSpace(r.FormValue("category")),
		Title:              strings.TrimSpace(r.FormValue("title")),
		OrganizerName:      strings.TrimSpace(r.FormValue("organizer_name")),
		Mode:               strings.TrimSpace(r.FormValue("mode")),
		Location:           strings.TrimSpace(r.FormValue("location")),
		Eligibility:        strings.TrimSpace(r.FormValue("eligibility")),
		PayType:            strings.TrimSpace(r.FormValue("pay_type")),
		PayDisplay:         strings.TrimSpace(r.FormValue("pay_display")),
		DurationOrShift:    strings.TrimSpace(r.FormValue("duration_or_shift")),
		CertificateSupport: strings.TrimSpace(r.FormValue("certificate_support")),
		EventDate:          strings.TrimSpace(r.FormValue("event_date")),
		EventTime:          strings.TrimSpace(r.FormValue("event_time")),
		ApplyMode:          strings.TrimSpace(r.FormValue("apply_mode")),
		ExternalURL:        strings.TrimSpace(r.FormValue("external_url")),
		DirectContact:      strings.TrimSpace(r.FormValue("direct_contact")),
		Description:        strings.TrimSpace(r.FormValue("description")),
	}
	if opp.Title == "" || opp.OrganizerName == "" || opp.Location == "" || opp.Description == "" {
		http.Redirect(w, r, "/admin?msg=Title,+coordinator+name,+location,+and+description+are+required", http.StatusSeeOther)
		return
	}
	if err := a.Store.AdminUpdateListingFull(r.Context(), id, opp); errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/admin?msg=Listing+updated", http.StatusSeeOther)
}

// HandleAdminLifecycleSweep triggers a manual expiry/reminder/purge sweep without losing scroll position.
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
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprintf(w, `<span class="pill bg-badge-civic-bg text-badge-civic-ink">Sweep completed (%s)</span>`, time.Now().Format("15:04:05"))
		return
	}
	http.Redirect(w, r, "/admin?msg=Lifecycle+sweep+completed", http.StatusSeeOther)
}

// HandleAdminApprove approves a pending/flagged listing and emails the coordinator
// either a one-time password setup link (first time) or a Coordinator Login link.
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
	loginURL := fmt.Sprintf("%s/coordinator/login", a.Config.BaseURL)
	manageURL := fmt.Sprintf("%s/manage/%s", a.Config.BaseURL, opp.ManageToken)

	if !org.HasPassword() {
		rawTok := security.NewToken(24)
		exp := time.Now().UTC().Add(48 * time.Hour)
		if err := a.Store.SetOrganizerSetupToken(r.Context(), org.Email, security.HashToken(rawTok), exp); err == nil {
			setupURL := fmt.Sprintf("%s/coordinator/setup?token=%s", a.Config.BaseURL, rawTok)
			_ = a.Mailer.Send(opp.OrganizerEmail, "Approved: Set your Coordinator Password — "+opp.Title,
				fmt.Sprintf("Your listing %q has been approved and is now live on The Billboard!\n\nSet your Coordinator Portal password using this one-time link (valid for 48 hours):\n%s\n\nOnce set, you can sign in anytime at:\n%s\n", opp.Title, setupURL, loginURL))
			redir := fmt.Sprintf("/admin?msg=%s&setup_link=%s&setup_email=%s",
				url.QueryEscape("Listing approved and one-time Coordinator password setup link generated"),
				url.QueryEscape(setupURL),
				url.QueryEscape(org.Email))
			http.Redirect(w, r, redir, http.StatusSeeOther)
			return
		}
	}

	_ = a.Mailer.Send(opp.OrganizerEmail, "Approved: Your listing is live — "+opp.Title,
		fmt.Sprintf("Your listing %q has been approved and is now live on The Billboard!\n\nSign in to your Coordinator Portal to view analytics & applicants:\n%s\n\nDirect listing manage link:\n%s\n", opp.Title, loginURL, manageURL))

	http.Redirect(w, r, "/admin?msg=Listing+approved+and+published", http.StatusSeeOther)
}

// HandleAdminReject rejects a listing with a reason and emails the coordinator.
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
	reason := strings.TrimSpace(r.FormValue("custom_reason"))
	if reason == "" {
		reason = strings.TrimSpace(r.FormValue("reason"))
	}
	if reason == "" {
		reason = "Did not meet board guidelines"
	}
	opp, err := a.Store.RejectOpportunity(r.Context(), id, reason)
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "failed to reject listing", http.StatusInternalServerError)
		return
	}
	_ = a.Mailer.Send(opp.OrganizerEmail, "Update on your listing — "+opp.Title,
		fmt.Sprintf("Your submission %q was not approved for The Billboard.\n\nReason: %s\n\nYou can submit an updated listing at %s/post.\n", opp.Title, reason, a.Config.BaseURL))

	http.Redirect(w, r, "/admin?msg=Listing+rejected+and+coordinator+notified", http.StatusSeeOther)
}

// HandleAdminGenerateSetupLink mints a 48-hour one-time password setup/reset link for a coordinator.
func (a *App) HandleAdminGenerateSetupLink(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	if !security.ValidateCSRF(r) {
		http.Error(w, "Invalid form token.", http.StatusForbidden)
		return
	}
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	if email == "" {
		http.Redirect(w, r, "/admin?msg=Coordinator+email+required", http.StatusSeeOther)
		return
	}
	rawTok := security.NewToken(24)
	exp := time.Now().UTC().Add(48 * time.Hour)
	if err := a.Store.SetOrganizerSetupToken(r.Context(), email, security.HashToken(rawTok), exp); err != nil {
		http.Redirect(w, r, "/admin?msg=Coordinator+not+found", http.StatusSeeOther)
		return
	}
	setupURL := fmt.Sprintf("%s/coordinator/setup?token=%s", a.Config.BaseURL, rawTok)
	_ = a.Mailer.Send(email, "Your Coordinator Portal Setup Link — The Billboard",
		fmt.Sprintf("Use this one-time link (valid for 48 hours) to set or reset your Coordinator Portal password:\n\n%s\n", setupURL))

	redir := fmt.Sprintf("/admin?msg=%s&setup_link=%s&setup_email=%s",
		url.QueryEscape("One-time password setup link generated"),
		url.QueryEscape(setupURL),
		url.QueryEscape(email))
	if back := strings.TrimSpace(r.FormValue("return_to")); back != "" && strings.HasPrefix(back, "/admin") {
		sep := "&"
		if !strings.Contains(back, "?") {
			sep = "?"
		}
		redir = fmt.Sprintf("%s%smsg=%s&setup_link=%s&setup_email=%s",
			back, sep,
			url.QueryEscape("Password reset link generated and emailed"),
			url.QueryEscape(setupURL),
			url.QueryEscape(email))
	}
	http.Redirect(w, r, redir, http.StatusSeeOther)
}

// HandleAdminDeleteCoordinator permanently removes a coordinator, their listings, and applicant PII.
func (a *App) HandleAdminDeleteCoordinator(w http.ResponseWriter, r *http.Request) {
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
	if err := a.Store.AdminDeleteCoordinator(r.Context(), id); errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/admin?msg=Coordinator+and+all+their+listings+permanently+removed", http.StatusSeeOther)
}
