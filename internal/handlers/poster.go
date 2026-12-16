package handlers

import (
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"thebillboard/internal/models"
	"thebillboard/internal/security"
	"thebillboard/internal/store"
)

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

	opp := &models.Opportunity{
		Category:           strings.TrimSpace(r.FormValue("category")),
		Title:              strings.TrimSpace(r.FormValue("title")),
		OrganizerName:      strings.TrimSpace(r.FormValue("organizer_name")),
		OrganizerEmail:     strings.TrimSpace(r.FormValue("organizer_email")),
		Mode:               strings.TrimSpace(r.FormValue("mode")),
		Location:           strings.TrimSpace(r.FormValue("location")),
		Eligibility:        strings.TrimSpace(r.FormValue("eligibility")),
		Description:        strings.TrimSpace(r.FormValue("description")),
		PayType:            strings.TrimSpace(r.FormValue("pay_type")),
		PayDisplay:         strings.TrimSpace(r.FormValue("pay_display")),
		DurationOrShift:    strings.TrimSpace(r.FormValue("duration_or_shift")),
		CertificateSupport: strings.TrimSpace(r.FormValue("certificate_support")),
		EventDate:          strings.TrimSpace(r.FormValue("event_date")),
		EventTime:          strings.TrimSpace(r.FormValue("event_time")),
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

	if err := a.Store.CreateOpportunity(r.Context(), opp); err != nil {
		a.render(w, "post.html", http.StatusBadRequest, map[string]any{
			"Title":     "Post an Opportunity",
			"CSRFToken": security.EnsureCSRFCookie(w, r),
			"Error":     "Could not save listing. Please check your inputs.",
		})
		return
	}

	manageURL := fmt.Sprintf("%s/manage/%s", a.Config.BaseURL, opp.ManageToken)
	_ = a.Mailer.Send(opp.OrganizerEmail, "Your private manage link — "+opp.Title,
		fmt.Sprintf("Thanks for submitting %q to The Billboard.\n\nOnce approved by a coordinator, it will stay live for 30 days (or until event date).\nManage, renew, or view applicants here:\n%s\n", opp.Title, manageURL))

	a.render(w, "post.html", http.StatusCreated, map[string]any{
		"Title":       "Listing Submitted",
		"Submitted":   true,
		"ManageToken": opp.ManageToken,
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
