package router

import (
	"crypto/subtle"
	"io/fs"
	"net/http"
	"strings"

	"thebillboard/pkg/config"
	"thebillboard/pkg/handlers"
)

// New wires all HTTP routes, embedded static assets, cron sweep endpoint, and security headers.
func New(app *handlers.App, webFS fs.FS, cfg config.Config) http.Handler {
	mux := http.NewServeMux()

	staticSub, _ := fs.Sub(webFS, "static")
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticSub))))

	// Public student routes (zero login)
	mux.HandleFunc("GET /{$}", app.HandleBoard)
	mux.HandleFunc("GET /terms", app.HandleTerms)
	mux.HandleFunc("GET /privacy", app.HandlePrivacy)
	mux.HandleFunc("GET /opportunities/{id}", app.HandleDetail)
	mux.HandleFunc("GET /opportunities/{id}/apply", app.HandleQuickApplyPage)
	mux.HandleFunc("POST /opportunities/{id}/apply", app.HandleQuickApplySubmit)
	mux.HandleFunc("GET /opportunities/{id}/go", app.HandleExternalGo)
	mux.HandleFunc("POST /opportunities/{id}/click", app.HandleDirectClick)
	mux.HandleFunc("POST /opportunities/{id}/report", app.HandleReport)

	// Health check
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("ok"))
	})

	// Vercel Cron endpoint for 30-day expiry reminders & PII purge
	mux.HandleFunc("GET /api/cron/sweep", func(w http.ResponseWriter, r *http.Request) {
		if cfg.CronSecret != "" {
			want := "Bearer " + cfg.CronSecret
			got := r.Header.Get("Authorization")
			if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
		}
		if app.SweepFunc == nil {
			http.Error(w, "sweep not configured", http.StatusInternalServerError)
			return
		}
		if err := app.SweepFunc(r.Context()); err != nil {
			http.Error(w, "sweep failed", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("ok"))
	})

	// Coordinator (Organizer / Poster) routes: password-authenticated portal + legacy token fallback
	mux.HandleFunc("GET /post", app.HandlePostPage)
	mux.HandleFunc("POST /post", app.HandlePostSubmit)
	mux.HandleFunc("POST /api/check-organizer-email", app.HandleCheckOrganizerEmail)
	mux.HandleFunc("GET /coordinator/login", app.HandleCoordinatorLoginPage)
	mux.HandleFunc("POST /coordinator/login", app.HandleCoordinatorLoginSubmit)
	mux.HandleFunc("POST /coordinator/logout", app.HandleCoordinatorLogout)
	mux.HandleFunc("GET /coordinator/setup", app.HandleCoordinatorSetupPage)
	mux.HandleFunc("POST /coordinator/setup", app.HandleCoordinatorSetupSubmit)
	mux.HandleFunc("GET /coordinator/forgot-password", app.HandleCoordinatorForgotPage)
	mux.HandleFunc("POST /coordinator/forgot-password", app.HandleCoordinatorForgotSubmit)
	mux.HandleFunc("GET /coordinator", app.HandleCoordinatorDashboard)
	mux.HandleFunc("GET /organizer/{token}", app.HandleOrganizerPortal)
	mux.HandleFunc("GET /manage/resend", app.HandleManageResendPage)
	mux.HandleFunc("POST /manage/resend", app.HandleManageResendSubmit)
	mux.HandleFunc("GET /manage/{token}", app.HandleManageView)
	mux.HandleFunc("GET /manage/{token}/export.csv", app.HandleManageExportCSV)
	mux.HandleFunc("POST /manage/{token}/renew", app.HandleManageRenew)
	mux.HandleFunc("POST /manage/{token}/edit", app.HandleManageEdit)
	mux.HandleFunc("POST /manage/{token}/close", app.HandleManageClose)
	mux.HandleFunc("POST /manage/{token}/applicants/{appID}/delete", app.HandleManageDeleteApplicant)

	// Admin routes (zero PII)
	mux.HandleFunc("GET /admin/login", app.HandleAdminLoginPage)
	mux.HandleFunc("POST /admin/login", app.HandleAdminLoginSubmit)
	mux.HandleFunc("POST /admin/logout", app.HandleAdminLogout)
	mux.HandleFunc("GET /admin", app.HandleAdminDashboard)
	mux.HandleFunc("GET /admin/queue/partial", app.HandleAdminQueuePartial)
	mux.HandleFunc("GET /admin/analytics/top-listings/partial", app.HandleAdminTopListingsPartial)
	mux.HandleFunc("GET /admin/analytics/search-demand/partial", app.HandleAdminSearchDemandPartial)
	mux.HandleFunc("GET /admin/listings/partial", app.HandleAdminListingsPartial)
	mux.HandleFunc("GET /admin/coordinators/partial", app.HandleAdminCoordinatorsPartial)
	mux.HandleFunc("POST /admin/listings/{id}/approve", app.HandleAdminApprove)
	mux.HandleFunc("POST /admin/listings/{id}/reject", app.HandleAdminReject)
	mux.HandleFunc("POST /admin/listings/{id}/close", app.HandleAdminClose)
	mux.HandleFunc("POST /admin/listings/{id}/delete", app.HandleAdminDeleteListing)
	mux.HandleFunc("POST /admin/listings/{id}/edit", app.HandleAdminEditListing)
	mux.HandleFunc("POST /admin/coordinators/setup-link", app.HandleAdminGenerateSetupLink)
	mux.HandleFunc("POST /admin/coordinators/{id}/delete", app.HandleAdminDeleteCoordinator)
	mux.HandleFunc("POST /admin/lifecycle/sweep", app.HandleAdminLifecycleSweep)

	return withSecurityHeaders(mux)
}

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		if strings.HasPrefix(r.URL.Path, "/manage/") || strings.HasPrefix(r.URL.Path, "/organizer/") || strings.HasPrefix(r.URL.Path, "/coordinator") || strings.HasPrefix(r.URL.Path, "/admin") {
			w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		}
		next.ServeHTTP(w, r)
	})
}
