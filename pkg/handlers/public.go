package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"thebillboard/pkg/models"
	"thebillboard/pkg/security"
	"thebillboard/pkg/store"
)

// HandleBoard renders the public opportunity board with search, filters, and pagination.
func (a *App) HandleBoard(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	f := models.OpportunityFilter{
		Query:    strings.TrimSpace(r.URL.Query().Get("q")),
		Category: strings.TrimSpace(r.URL.Query().Get("category")),
		Mode:     strings.TrimSpace(r.URL.Query().Get("mode")),
		PayType:  strings.TrimSpace(r.URL.Query().Get("pay")),
		Location: strings.TrimSpace(r.URL.Query().Get("location")),
		Page:     page,
	}
	if f.Category == "" {
		f.Category = "all"
	}
	if f.Mode == "" {
		f.Mode = "all"
	}
	if f.PayType == "" {
		f.PayType = "all"
	}

	opps, total, err := a.Store.ListPublicOpportunities(r.Context(), f)
	if err != nil {
		log.Printf("HandleBoard ListPublicOpportunities error: %v", err)
		http.Error(w, "failed to load opportunities", http.StatusInternalServerError)
		return
	}

	const pageSize = 15
	totalPages := (total + pageSize - 1) / pageSize
	if totalPages < 1 {
		totalPages = 1
	}

	if f.Query == "" {
		w.Header().Set("Cache-Control", "public, s-maxage=60, stale-while-revalidate=600")
	}

	a.render(w, "board.html", http.StatusOK, map[string]any{
		"Title":         "Open Board",
		"Filter":        f,
		"Opportunities": opps,
		"TotalCount":    total,
		"Page":          page,
		"TotalPages":    totalPages,
		"HasPrev":       page > 1,
		"HasNext":       page < totalPages,
		"PrevPage":      page - 1,
		"NextPage":      page + 1,
	})
}

// HandleDetail renders a single opportunity's detail & 3-mode apply page.
func (a *App) HandleDetail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var opp models.Opportunity
	if r.Header.Get("X-Prefetch") == "1" {
		opp, err = a.Store.GetPublicOpportunityReadOnly(r.Context(), id)
	} else {
		opp, err = a.Store.GetPublicOpportunity(r.Context(), id)
	}
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "failed to load listing", http.StatusInternalServerError)
		return
	}

	a.render(w, "detail.html", http.StatusOK, map[string]any{
		"Title":     opp.Title,
		"Opp":       opp,
		"CSRFToken": security.EnsureCSRFCookie(w, r),
		"Applied":   r.URL.Query().Get("applied") == "1",
		"Flagged":   r.URL.Query().Get("flagged") == "1",
	})
}

// HandleQuickApplyPage renders the dedicated standalone Quick Apply form.
func (a *App) HandleQuickApplyPage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var opp models.Opportunity
	if r.Header.Get("X-Prefetch") == "1" {
		opp, err = a.Store.GetPublicOpportunityReadOnly(r.Context(), id)
	} else {
		opp, err = a.Store.GetPublicOpportunity(r.Context(), id)
	}
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "failed to load listing", http.StatusInternalServerError)
		return
	}

	a.render(w, "quick_apply.html", http.StatusOK, map[string]any{
		"Title":     "Quick Apply — " + opp.Title,
		"Opp":       opp,
		"CSRFToken": security.EnsureCSRFCookie(w, r),
		"Applied":   r.URL.Query().Get("applied") == "1",
	})
}

// HandleQuickApplySubmit stores a student's Quick Apply submission (zero login).
func (a *App) HandleQuickApplySubmit(w http.ResponseWriter, r *http.Request) {
	if !a.checkPublicForm(w, r) {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	fullName := strings.TrimSpace(r.FormValue("full_name"))
	contact := strings.TrimSpace(r.FormValue("contact"))
	edu := strings.TrimSpace(r.FormValue("education_level"))
	avail := strings.TrimSpace(r.FormValue("availability"))
	note := strings.TrimSpace(r.FormValue("note"))
	customAns := strings.TrimSpace(r.FormValue("custom_answers"))
	hasCustom := r.FormValue("has_custom") == "1"
	if customAns != "" {
		if note != "" {
			note = note + "\n\n" + customAns
		} else {
			note = customAns
		}
	}

	if hasCustom {
		if fullName == "" {
			fullName = "Custom Form Applicant"
		}
		if contact == "" {
			contact = "See responses"
		}
	} else if fullName == "" || contact == "" {
		http.Error(w, "Full name and phone/email are required.", http.StatusBadRequest)
		return
	}
	if edu == "" {
		edu = "—"
	}
	if avail == "" {
		avail = "—"
	}

	app := &models.Application{
		OpportunityID:  id,
		FullName:       fullName,
		Contact:        contact,
		EducationLevel: edu,
		Availability:   avail,
		Note:           note,
	}
	if err := a.Store.CreateApplication(r.Context(), app); errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		http.Error(w, "failed to submit application", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/opportunities/"+strconv.FormatInt(id, 10)+"?applied=1", http.StatusSeeOther)
}

// HandleExternalGo tracks an external apply click and redirects safely.
func (a *App) HandleExternalGo(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var opp models.Opportunity
	if r.Header.Get("X-Prefetch") == "1" {
		opp, err = a.Store.GetPublicOpportunityReadOnly(r.Context(), id)
	} else {
		opp, err = a.Store.GetPublicOpportunity(r.Context(), id)
	}
	if errors.Is(err, store.ErrNotFound) || opp.ExternalURL == "" {
		http.NotFound(w, r)
		return
	}
	if !strings.HasPrefix(opp.ExternalURL, "https://") && !strings.HasPrefix(opp.ExternalURL, "http://") {
		http.Error(w, "invalid external url", http.StatusBadRequest)
		return
	}
	_ = a.Store.IncrementClick(r.Context(), id)
	http.Redirect(w, r, opp.ExternalURL, http.StatusFound)
}

// HandleDirectClick tracks interest on a Direct Contact listing.
func (a *App) HandleDirectClick(w http.ResponseWriter, r *http.Request) {
	if !security.ValidateCSRF(r) {
		http.Error(w, "Invalid form token.", http.StatusForbidden)
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	_ = a.Store.IncrementClick(r.Context(), id)
	http.Redirect(w, r, "/opportunities/"+strconv.FormatInt(id, 10)+"?applied=1", http.StatusSeeOther)
}

// HandleReport flags a listing for coordinator review.
func (a *App) HandleReport(w http.ResponseWriter, r *http.Request) {
	if !a.checkPublicForm(w, r) {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := a.Store.FlagOpportunity(r.Context(), id, "Visitor reported inaccurate details"); errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/opportunities/"+strconv.FormatInt(id, 10)+"?flagged=1", http.StatusSeeOther)
}

// HandleTerms renders the Terms & Conditions page.
func (a *App) HandleTerms(w http.ResponseWriter, r *http.Request) {
	a.render(w, "terms.html", http.StatusOK, map[string]any{
		"Title": "Terms & Conditions",
	})
}

// HandlePrivacy renders the Privacy Policy page.
func (a *App) HandlePrivacy(w http.ResponseWriter, r *http.Request) {
	a.render(w, "privacy.html", http.StatusOK, map[string]any{
		"Title": "Privacy Policy",
	})
}
