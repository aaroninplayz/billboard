package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"thebillboard/internal/config"
	"thebillboard/internal/db"
	"thebillboard/internal/handlers"
	"thebillboard/internal/models"
	"thebillboard/internal/notify"
	"thebillboard/internal/store"
	"thebillboard/web"
)

func setupTestServer(t *testing.T) (http.Handler, *store.Store) {
	t.Helper()
	conn, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open memory db: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	cfg := config.Config{
		Addr:          ":0",
		BaseURL:       "http://localhost:8080",
		AdminPassword: "test-secret-password",
		SessionSecret: "test-session-signing-key-32bytes!",
	}
	st := store.New(conn)
	app, err := handlers.NewApp(st, notify.New(cfg), cfg, web.Assets)
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	return NewRouter(app, web.Assets), st
}

func extractCSRF(cookies []*http.Cookie) string {
	for _, c := range cookies {
		if c.Name == "tb_csrf" {
			return c.Value
		}
	}
	return ""
}

func TestPublicBoardAndFilters(t *testing.T) {
	srv, _ := setupTestServer(t)

	// 1. Main board lists live items, excludes pending item (#6 Evening Python)
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Community Media &amp; Outreach Intern") {
		t.Errorf("expected seeded live internship on board")
	}
	if strings.Contains(body, "Evening Python &amp; Data Basics") {
		t.Errorf("pending listing must not appear on public board")
	}

	// 2. Category filter works
	req2 := httptest.NewRequest("GET", "/?category=events", nil)
	rec2 := httptest.NewRecorder()
	srv.ServeHTTP(rec2, req2)
	if !strings.Contains(rec2.Body.String(), "Local Career &amp; Apprenticeship Fair") {
		t.Errorf("expected seeded event when filtering category=events")
	}
	if strings.Contains(rec2.Body.String(), "Spreadsheet &amp; Budgeting Basics") {
		t.Errorf("skill-development item should be filtered out for category=events")
	}

	// 3. Synonym-expanded relevance search ("coding" matches Python & Web Foundations)
	req3 := httptest.NewRequest("GET", "/?q=coding", nil)
	rec3 := httptest.NewRecorder()
	srv.ServeHTTP(rec3, req3)
	if !strings.Contains(rec3.Body.String(), "Infosys Springboard") {
		t.Errorf("expected synonym search q=coding to match Infosys Springboard Python/Web course")
	}
}

func TestQuickApplyCSRFHoneypotAndPrivacy(t *testing.T) {
	srv, st := setupTestServer(t)

	// Fetch detail page to get CSRF cookie
	getRec := httptest.NewRecorder()
	srv.ServeHTTP(getRec, httptest.NewRequest("GET", "/opportunities/3", nil))
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET /opportunities/3 = %d", getRec.Code)
	}
	cookies := getRec.Result().Cookies()
	csrf := extractCSRF(cookies)
	if csrf == "" {
		t.Fatalf("expected CSRF cookie on detail page")
	}

	// Missing CSRF should fail 403
	formNoCSRF := url.Values{"full_name": {"Asha"}, "contact": {"99999"}}
	badReq := httptest.NewRequest("POST", "/opportunities/3/apply", strings.NewReader(formNoCSRF.Encode()))
	badReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	badRec := httptest.NewRecorder()
	srv.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusForbidden {
		t.Errorf("POST without CSRF = %d, want 403", badRec.Code)
	}

	// Honeypot filled should fail 400
	formBot := url.Values{"csrf_token": {csrf}, "website": {"http://spam.example"}, "full_name": {"Bot"}, "contact": {"000"}}
	botReq := httptest.NewRequest("POST", "/opportunities/3/apply", strings.NewReader(formBot.Encode()))
	botReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		botReq.AddCookie(c)
	}
	botRec := httptest.NewRecorder()
	srv.ServeHTTP(botRec, botReq)
	if botRec.Code != http.StatusBadRequest {
		t.Errorf("POST with honeypot = %d, want 400", botRec.Code)
	}

	// Valid Quick Apply succeeds
	formOK := url.Values{
		"csrf_token":      {csrf},
		"full_name":       {"Asha Verma"},
		"contact":         {"asha@sea.edu"},
		"education_level": {"College / University Student"},
		"availability":    {"Weekends"},
		"note":            {"Excited to join"},
	}
	okReq := httptest.NewRequest("POST", "/opportunities/3/apply", strings.NewReader(formOK.Encode()))
	okReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		okReq.AddCookie(c)
	}
	okRec := httptest.NewRecorder()
	srv.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusSeeOther {
		t.Fatalf("valid Quick Apply = %d, want 303", okRec.Code)
	}

	// Verify Poster Manage View shows the applicant
	mRec := httptest.NewRecorder()
	srv.ServeHTTP(mRec, httptest.NewRequest("GET", "/manage/demo-manage-token-int-003", nil))
	if mRec.Code != http.StatusOK || !strings.Contains(mRec.Body.String(), "Asha Verma") {
		t.Errorf("expected Asha Verma on poster manage view")
	}

	// Verify Admin Dashboard requires login, and once logged in NEVER shows applicant PII
	unauthRec := httptest.NewRecorder()
	srv.ServeHTTP(unauthRec, httptest.NewRequest("GET", "/admin", nil))
	if unauthRec.Code != http.StatusSeeOther {
		t.Errorf("unauthenticated /admin = %d, want 303 redirect", unauthRec.Code)
	}

	loginPageRec := httptest.NewRecorder()
	srv.ServeHTTP(loginPageRec, httptest.NewRequest("GET", "/admin/login", nil))
	lCookies := loginPageRec.Result().Cookies()
	lCSRF := extractCSRF(lCookies)

	loginForm := url.Values{"csrf_token": {lCSRF}, "password": {"test-secret-password"}}
	loginReq := httptest.NewRequest("POST", "/admin/login", strings.NewReader(loginForm.Encode()))
	loginReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range lCookies {
		loginReq.AddCookie(c)
	}
	loginRec := httptest.NewRecorder()
	srv.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusSeeOther {
		t.Fatalf("admin login = %d, want 303", loginRec.Code)
	}

	adminReq := httptest.NewRequest("GET", "/admin", nil)
	for _, c := range loginRec.Result().Cookies() {
		adminReq.AddCookie(c)
	}
	adminRec := httptest.NewRecorder()
	srv.ServeHTTP(adminRec, adminReq)
	if adminRec.Code != http.StatusOK {
		t.Fatalf("GET /admin = %d, want 200", adminRec.Code)
	}
	adminBody := adminRec.Body.String()
	if strings.Contains(adminBody, "Asha Verma") || strings.Contains(adminBody, "Priya Nair") || strings.Contains(adminBody, "asha@sea.edu") {
		t.Errorf("PRIVACY VIOLATION: applicant PII leaked into /admin dashboard")
	}

	// Verify renewal cap (max 3 renewals)
	for i := 0; i < 3; i++ {
		if err := st.RenewOpportunity(t.Context(), "demo-manage-token-int-003"); err != nil {
			t.Fatalf("renewal %d failed: %v", i+1, err)
		}
	}
	if err := st.RenewOpportunity(t.Context(), "demo-manage-token-int-003"); err != store.ErrMaxRenewals {
		t.Errorf("4th renewal err = %v, want ErrMaxRenewals", err)
	}
}

func TestResendManageLinkAndSecurityHeaders(t *testing.T) {
	srv, _ := setupTestServer(t)

	// /healthz returns 200 ok
	hRec := httptest.NewRecorder()
	srv.ServeHTTP(hRec, httptest.NewRequest("GET", "/healthz", nil))
	if hRec.Code != http.StatusOK || hRec.Body.String() != "ok" {
		t.Fatalf("GET /healthz = %d %q", hRec.Code, hRec.Body.String())
	}

	// /terms and /privacy return 200
	for _, path := range []string{"/terms", "/privacy"} {
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", path, rec.Code)
		}
	}

	// /manage/* sets X-Robots-Tag: noindex, nofollow and X-Frame-Options: DENY
	mRec := httptest.NewRecorder()
	srv.ServeHTTP(mRec, httptest.NewRequest("GET", "/manage/demo-manage-token-int-003", nil))
	if mRec.Header().Get("X-Robots-Tag") != "noindex, nofollow" {
		t.Errorf("expected X-Robots-Tag: noindex, nofollow, got %q", mRec.Header().Get("X-Robots-Tag"))
	}
	if mRec.Header().Get("X-Frame-Options") != "DENY" {
		t.Errorf("expected X-Frame-Options: DENY, got %q", mRec.Header().Get("X-Frame-Options"))
	}

	// /manage/resend form works cleanly
	getRec := httptest.NewRecorder()
	srv.ServeHTTP(getRec, httptest.NewRequest("GET", "/manage/resend", nil))
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET /manage/resend = %d", getRec.Code)
	}
	cookies := getRec.Result().Cookies()
	csrf := extractCSRF(cookies)

	form := url.Values{"csrf_token": {csrf}, "email": {"outreach@example.org"}}
	postReq := httptest.NewRequest("POST", "/manage/resend", strings.NewReader(form.Encode()))
	postReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		postReq.AddCookie(c)
	}
	postRec := httptest.NewRecorder()
	srv.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusSeeOther {
		t.Fatalf("POST /manage/resend = %d, want 303", postRec.Code)
	}
}

func TestDirectContactCSVExportRecreateAndAutoFlag(t *testing.T) {
	srv, st := setupTestServer(t)

	// #2: Direct Contact renders clickable wa.me and tel: links on /opportunities/2
	dRec := httptest.NewRecorder()
	srv.ServeHTTP(dRec, httptest.NewRequest("GET", "/opportunities/2", nil))
	if dRec.Code != http.StatusOK {
		t.Fatalf("GET /opportunities/2 = %d", dRec.Code)
	}
	dBody := dRec.Body.String()
	if !strings.Contains(dBody, "https://wa.me/919845011223") || !strings.Contains(dBody, "tel:&#43;919845011223") {
		t.Errorf("expected clickable wa.me and tel: links on direct contact detail page")
	}

	// #4: CSV export escapes formula injection
	err := st.CreateApplication(t.Context(), &models.Application{
		OpportunityID:  3,
		FullName:       "=HYPERLINK(\"http://evil\",\"Click\")",
		Contact:        "+91 90000 00001",
		EducationLevel: "College / University Student",
		Availability:   "Flexible",
		Note:           "+1234",
	})
	if err != nil {
		t.Fatal(err)
	}
	csvRec := httptest.NewRecorder()
	srv.ServeHTTP(csvRec, httptest.NewRequest("GET", "/manage/demo-manage-token-int-003/export.csv", nil))
	if csvRec.Code != http.StatusOK || !strings.Contains(csvRec.Header().Get("Content-Type"), "text/csv") {
		t.Fatalf("CSV export failed: code=%d ct=%s", csvRec.Code, csvRec.Header().Get("Content-Type"))
	}
	csvBody := csvRec.Body.String()
	if !strings.Contains(csvBody, "'=HYPERLINK") || !strings.Contains(csvBody, "'+1234") {
		t.Errorf("CSV formula injection was not escaped: %s", csvBody)
	}

	// #5: /post?from={token} pre-fills title & organizer
	pRec := httptest.NewRecorder()
	srv.ServeHTTP(pRec, httptest.NewRequest("GET", "/post?from=demo-manage-token-int-003", nil))
	if pRec.Code != http.StatusOK || !strings.Contains(pRec.Body.String(), "Community Media &amp; Outreach Intern") {
		t.Errorf("expected /post?from= to pre-fill listing title")
	}

	// #7: Duplicate & bit.ly auto-flagging
	dup := &models.Opportunity{
		Category:       "internships",
		Title:          "Community Media & Outreach Intern",
		OrganizerName:  "Metro Youth Health NGO",
		OrganizerEmail: "dup@example.org",
		Mode:           "hybrid",
		Location:       "Bengaluru",
		Eligibility:    "Students",
		Description:    "Duplicate test",
		PayType:        "stipend",
		ApplyMode:      "quick",
		ManageToken:    "tok-dup-test",
	}
	if err := st.CreateOpportunity(t.Context(), dup); err != nil {
		t.Fatal(err)
	}
	if dup.Status != models.StatusFlagged {
		t.Errorf("expected duplicate listing to be auto-flagged, got %q", dup.Status)
	}

	spam := &models.Opportunity{
		Category:       "employment",
		Title:          "Quick Cash Job",
		OrganizerName:  "Unknown Org",
		OrganizerEmail: "spam@example.org",
		Mode:           "online",
		Location:       "Remote",
		Eligibility:    "Anyone",
		Description:    "Click link",
		PayType:        "paid",
		ApplyMode:      "external",
		ExternalURL:    "https://bit.ly/suspicious",
		ManageToken:    "tok-spam-test",
	}
	if err := st.CreateOpportunity(t.Context(), spam); err != nil {
		t.Fatal(err)
	}
	if spam.Status != models.StatusFlagged {
		t.Errorf("expected bit.ly listing to be auto-flagged, got %q", spam.Status)
	}

	// #3: Pagination works when >15 live listings exist
	for i := 0; i < 16; i++ {
		o := &models.Opportunity{
			Category:       "skill-development",
			Title:          "Paged Course " + string(rune('A'+i)),
			OrganizerName:  "Org " + string(rune('A'+i)),
			OrganizerEmail: "paged@example.org",
			Mode:           "online",
			Location:       "Remote",
			Eligibility:    "All",
			Description:    "Paged item",
			PayType:        "free",
			ApplyMode:      "quick",
			ManageToken:    "tok-page-" + string(rune('a'+i)),
		}
		if err := st.CreateOpportunity(t.Context(), o); err != nil {
			t.Fatal(err)
		}
		if _, err := st.ApproveOpportunity(t.Context(), o.ID); err != nil {
			t.Fatal(err)
		}
	}
	p2Rec := httptest.NewRecorder()
	srv.ServeHTTP(p2Rec, httptest.NewRequest("GET", "/?page=2", nil))
	if p2Rec.Code != http.StatusOK || !strings.Contains(p2Rec.Body.String(), "Page 2 of ") {
		t.Errorf("expected pagination 'Page 2 of ...' on /?page=2")
	}

	// #6: Admin can unpublish a live listing
	if err := st.AdminCloseListing(t.Context(), 1); err != nil {
		t.Fatalf("AdminCloseListing failed: %v", err)
	}
	closedCheck := httptest.NewRecorder()
	srv.ServeHTTP(closedCheck, httptest.NewRequest("GET", "/opportunities/1", nil))
	if closedCheck.Code != http.StatusNotFound {
		t.Errorf("unpublished listing returned %d, want 404", closedCheck.Code)
	}
}
