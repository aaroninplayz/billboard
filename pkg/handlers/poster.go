package handlers

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"thebillboard/pkg/models"
	"thebillboard/pkg/security"
	"thebillboard/pkg/store"
)

// HandleCheckOrganizerEmail checks whether an email belongs to a previously verified organizer.
// Returns only a boolean flag (zero PII) so returning organizers can skip personal vetting.
func (a *App) HandleCheckOrganizerEmail(w http.ResponseWriter, r *http.Request) {
	if !a.Limiter.Allow(r) {
		http.Error(w, `{"error":"rate_limited"}`, http.StatusTooManyRequests)
		return
	}
	var payload struct {
		Email string `json:"email"`
	}
	if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		_ = json.NewDecoder(r.Body).Decode(&payload)
	} else {
		payload.Email = r.FormValue("email")
	}
	email := strings.ToLower(strings.TrimSpace(payload.Email))
	verified := false
	if email != "" && strings.Contains(email, "@") {
		verified, _ = a.Store.IsVerifiedOrganizerEmail(r.Context(), email)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"known_verified": verified,
	})
}

// HandlePostPage renders the Post an Opportunity form, optionally pre-filled from an expired/max-renewed listing.
func (a *App) HandlePostPage(w http.ResponseWriter, r *http.Request) {
	var prefill models.Opportunity
	if fromTok := strings.TrimSpace(r.URL.Query().Get("from")); fromTok != "" {
		if existing, err := a.Store.GetOpportunityByToken(r.Context(), fromTok); err == nil {
			prefill = existing
		}
	}
	a.render(w, "post.html", http.StatusOK, map[string]any{
		"Title":     "Post an Opportunity",
		"CSRFToken": security.EnsureCSRFCookie(w, r),
		"Prefill":   prefill,
	})
}

// HandlePostSubmit validates and saves a new pending listing, and emails the private manage link.
func (a *App) HandlePostSubmit(w http.ResponseWriter, r *http.Request) {
	if !a.checkPublicForm(w, r) {
		return
	}

	detailKeys := []string{
		"skill_level", "batch_size", "prerequisites", "tools_needed",
		"exact_address", "maps_url", "online_platform", "meeting_link", "link_registered_only",
		"weeks", "days_of_week", "start_date", "end_date", "timings", "custom_form",
		"hands_on_split", "equipment", "placement_tieups",
		"openings", "weekly_hours", "mentorship", "selection_process", "ppo_chance",
		"work_days", "min_qualification", "interview_mode", "benefits",
		"event_type", "capacity", "speakers_orgs", "what_to_bring", "rsvp_deadline",
	}
	details := make(map[string]string)
	for _, k := range detailKeys {
		if v := strings.TrimSpace(r.FormValue("detail_" + k)); v != "" {
			details[k] = v
		}
	}
	detailsJSON, _ := json.Marshal(details)

	orgEmail := strings.ToLower(strings.TrimSpace(r.FormValue("organizer_email")))
	orgName := strings.TrimSpace(r.FormValue("organizer_name"))
	if orgName == "" && orgEmail != "" {
		if existingOrg, err := a.Store.GetOrganizerByEmail(r.Context(), orgEmail); err == nil && existingOrg.Organization != "" {
			orgName = existingOrg.Organization
		}
	}

	modeVal := strings.TrimSpace(r.FormValue("mode"))
	locVal := strings.TrimSpace(r.FormValue("location"))
	if locVal == "" && modeVal == "online" {
		if plat := details["online_platform"]; plat != "" {
			locVal = "Online (" + plat + ")"
		} else {
			locVal = "Remote / Online"
		}
	}

	opp := &models.Opportunity{
		Category:           strings.TrimSpace(r.FormValue("category")),
		Title:              strings.TrimSpace(r.FormValue("title")),
		OrganizerName:      orgName,
		OrganizerEmail:     orgEmail,
		Mode:               modeVal,
		Location:           locVal,
		Eligibility:        strings.TrimSpace(r.FormValue("eligibility")),
		Description:        strings.TrimSpace(r.FormValue("description")),
		PayType:            strings.TrimSpace(r.FormValue("pay_type")),
		PayDisplay:         strings.TrimSpace(r.FormValue("pay_display")),
		DurationOrShift:    strings.TrimSpace(r.FormValue("duration_or_shift")),
		CertificateSupport: strings.TrimSpace(r.FormValue("certificate_support")),
		EventDate:          strings.TrimSpace(r.FormValue("event_date")),
		EventTime:          strings.TrimSpace(r.FormValue("event_time")),
		CategoryDetails:    string(detailsJSON),
		ApplyMode:          strings.TrimSpace(r.FormValue("apply_mode")),
		ExternalURL:        strings.TrimSpace(r.FormValue("external_url")),
		DirectContact:      strings.TrimSpace(r.FormValue("direct_contact")),
		ManageToken:        security.NewToken(24),
	}

	if opp.Title == "" || opp.OrganizerName == "" || opp.OrganizerEmail == "" || opp.Location == "" || opp.Description == "" {
		a.render(w, "post.html", http.StatusBadRequest, map[string]any{
			"Title":     "Post an Opportunity",
			"CSRFToken": security.EnsureCSRFCookie(w, r),
			"Error":     "Please fill in all required fields.",
		})
		return
	}
	if opp.ApplyMode == models.ApplyExternal && !strings.HasPrefix(opp.ExternalURL, "http://") && !strings.HasPrefix(opp.ExternalURL, "https://") {
		a.render(w, "post.html", http.StatusBadRequest, map[string]any{
			"Title":     "Post an Opportunity",
			"CSRFToken": security.EnsureCSRFCookie(w, r),
			"Error":     "External URL must start with http:// or https://.",
		})
		return
	}
	if opp.ApplyMode == models.ApplyDirect && opp.DirectContact == "" {
		a.render(w, "post.html", http.StatusBadRequest, map[string]any{
			"Title":     "Post an Opportunity",
			"CSRFToken": security.EnsureCSRFCookie(w, r),
			"Error":     "Please provide your WhatsApp, phone, or walk-in address.",
		})
		return
	}

	orgRec := &models.Organizer{
		Email:        opp.OrganizerEmail,
		FullName:     strings.TrimSpace(r.FormValue("organizer_contact_name")),
		RoleTitle:    strings.TrimSpace(r.FormValue("organizer_role")),
		Phone:        strings.TrimSpace(r.FormValue("organizer_phone")),
		Organization: opp.OrganizerName,
		OrgWebsite:   strings.TrimSpace(r.FormValue("organizer_website")),
		PortalToken:  security.NewToken(24),
	}
	_ = a.Store.UpsertOrganizer(r.Context(), orgRec)

	if err := a.Store.CreateOpportunity(r.Context(), opp); err != nil {
		a.render(w, "post.html", http.StatusBadRequest, map[string]any{
			"Title":     "Post an Opportunity",
			"CSRFToken": security.EnsureCSRFCookie(w, r),
			"Error":     "Could not save listing. Please check your inputs.",
		})
		return
	}

	_ = a.Mailer.Send(opp.OrganizerEmail, "Received for review — "+opp.Title,
		fmt.Sprintf("Thanks for submitting %q to The Billboard.\n\nA coordinator will review your submission shortly. Once approved, we will email your private Organizer Portal link so you can track views, clicks, and applicants.\n", opp.Title))

	a.render(w, "post.html", http.StatusCreated, map[string]any{
		"Title":       "Listing Submitted",
		"Submitted":   true,
		"ManageToken": opp.ManageToken,
	})
}

// HandleOrganizerPortal renders the verified coordinator's isolated multi-listing dashboard & applicant inbox.
func (a *App) HandleOrganizerPortal(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	org, opps, err := a.Store.GetOrganizerByPortalToken(r.Context(), token)
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "failed to load coordinator portal", http.StatusInternalServerError)
		return
	}
	apps, err := a.Store.ListApplicationsByPortalToken(r.Context(), token)
	if err != nil {
		http.Error(w, "failed to load coordinator applications", http.StatusInternalServerError)
		return
	}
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
	})
}

// HandleManageResendPage renders the form to recover lost private manage links.
func (a *App) HandleManageResendPage(w http.ResponseWriter, r *http.Request) {
	a.render(w, "resend_manage.html", http.StatusOK, map[string]any{
		"Title":     "Resend Manage Link",
		"CSRFToken": security.EnsureCSRFCookie(w, r),
		"Sent":      r.URL.Query().Get("sent") == "1",
	})
}

// HandleManageResendSubmit emails active manage links without leaking account existence.
func (a *App) HandleManageResendSubmit(w http.ResponseWriter, r *http.Request) {
	if !a.checkPublicForm(w, r) {
		return
	}
	email := strings.TrimSpace(r.FormValue("email"))
	if email != "" {
		opps, err := a.Store.ListManageLinksByEmail(r.Context(), email)
		if err == nil && len(opps) > 0 {
			var lines []string
			for _, o := range opps {
				lines = append(lines, fmt.Sprintf("- %s (%s): %s/manage/%s", o.Title, o.Status, a.Config.BaseURL, o.ManageToken))
			}
			_ = a.Mailer.Send(email, "Your Manage Links — The Billboard",
				"Here are the private management links for your listings on The Billboard:\n\n"+strings.Join(lines, "\n")+"\n")
		}
	}
	http.Redirect(w, r, "/manage/resend?sent=1", http.StatusSeeOther)
}

// HandleManageView renders the poster's private listing & applicant management page.
func (a *App) HandleManageView(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	opp, err := a.Store.GetOpportunityByToken(r.Context(), token)
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "failed to load listing", http.StatusInternalServerError)
		return
	}
	apps, err := a.Store.ListApplicationsByToken(r.Context(), token)
	if err != nil {
		http.Error(w, "failed to load applicants", http.StatusInternalServerError)
		return
	}

	a.render(w, "manage.html", http.StatusOK, map[string]any{
		"Title":        "Manage — " + opp.Title,
		"Opp":          opp,
		"Applications": apps,
		"CSRFToken":    security.EnsureCSRFCookie(w, r),
		"Message":      r.URL.Query().Get("msg"),
		"Error":        r.URL.Query().Get("err"),
	})
}

// HandleManageRenew extends a listing for 30 days (up to 3 renewals).
func (a *App) HandleManageRenew(w http.ResponseWriter, r *http.Request) {
	if !security.ValidateCSRF(r) {
		http.Error(w, "Invalid form token.", http.StatusForbidden)
		return
	}
	token := r.PathValue("token")
	err := a.Store.RenewOpportunity(r.Context(), token)
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, store.ErrMaxRenewals) {
		http.Redirect(w, r, "/manage/"+token+"?err=Maximum+3+renewals+reached", http.StatusSeeOther)
		return
	}
	if err != nil {
		http.Error(w, "failed to renew listing", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/manage/"+token+"?msg=Listing+renewed+for+30+days", http.StatusSeeOther)
}

// HandleManageEdit updates a listing's core details.
func (a *App) HandleManageEdit(w http.ResponseWriter, r *http.Request) {
	if !security.ValidateCSRF(r) {
		http.Error(w, "Invalid form token.", http.StatusForbidden)
		return
	}
	token := r.PathValue("token")
	title := strings.TrimSpace(r.FormValue("title"))
	loc := strings.TrimSpace(r.FormValue("location"))
	elig := strings.TrimSpace(r.FormValue("eligibility"))
	desc := strings.TrimSpace(r.FormValue("description"))
	payDisp := strings.TrimSpace(r.FormValue("pay_display"))
	if title == "" || loc == "" || elig == "" || desc == "" {
		http.Redirect(w, r, "/manage/"+token+"?err=All+required+fields+must+be+filled", http.StatusSeeOther)
		return
	}
	if err := a.Store.UpdateOpportunityByToken(r.Context(), token, title, loc, elig, desc, payDisp); errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/manage/"+token+"?msg=Listing+updated", http.StatusSeeOther)
}

// HandleManageClose closes a listing immediately.
func (a *App) HandleManageClose(w http.ResponseWriter, r *http.Request) {
	if !security.ValidateCSRF(r) {
		http.Error(w, "Invalid form token.", http.StatusForbidden)
		return
	}
	token := r.PathValue("token")
	if err := a.Store.CloseOpportunityByToken(r.Context(), token); errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/manage/"+token+"?msg=Listing+closed+and+removed+from+board", http.StatusSeeOther)
}

// HandleManageDeleteApplicant deletes a single applicant from the poster's listing.
func (a *App) HandleManageDeleteApplicant(w http.ResponseWriter, r *http.Request) {
	if !security.ValidateCSRF(r) {
		http.Error(w, "Invalid form token.", http.StatusForbidden)
		return
	}
	token := r.PathValue("token")
	appID, err := strconv.ParseInt(r.PathValue("appID"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := a.Store.DeleteApplicationByToken(r.Context(), token, appID); errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/manage/"+token+"?msg=Applicant+deleted", http.StatusSeeOther)
}

func safeCSVCell(s string) string {
	if s == "" {
		return ""
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	}
	return s
}

// HandleManageExportCSV downloads applications for the token's listing as a safe CSV.
func (a *App) HandleManageExportCSV(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	opp, err := a.Store.GetOpportunityByToken(r.Context(), token)
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "failed to load listing", http.StatusInternalServerError)
		return
	}
	apps, err := a.Store.ListApplicationsByToken(r.Context(), token)
	if err != nil {
		http.Error(w, "failed to load applicants", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"applicants-listing-%d.csv\"", opp.ID))
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"Full Name", "Contact", "Education Level", "Availability", "Note", "Submitted At"})
	for _, app := range apps {
		_ = cw.Write([]string{
			safeCSVCell(app.FullName),
			safeCSVCell(app.Contact),
			safeCSVCell(app.EducationLevel),
			safeCSVCell(app.Availability),
			safeCSVCell(app.Note),
			app.CreatedAt.Format("2006-01-02 15:04"),
		})
	}
	cw.Flush()
}
