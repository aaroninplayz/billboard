package main

import (
	"context"
	"io/fs"
	"log"
	"net/http"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"thebillboard/internal/config"
	"thebillboard/internal/db"
	"thebillboard/internal/handlers"
	"thebillboard/internal/lifecycle"
	"thebillboard/internal/notify"
	"thebillboard/internal/store"
	"thebillboard/web"
)

func main() {
	cfg := config.Load()

	conn, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}
	defer conn.Close()

	mailer := notify.New(cfg)
	st := store.New(conn)

	app, err := handlers.NewApp(st, mailer, cfg, web.Assets)
	if err != nil {
		log.Fatalf("template init failed: %v", err)
	}
	app.SweepFunc = func(c context.Context) error {
		return lifecycle.RunSweep(c, conn, mailer, cfg)
	}

	mux := NewRouter(app, web.Assets)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Run initial lifecycle sweep and repeat hourly.
	_ = lifecycle.RunSweep(ctx, conn, mailer, cfg)
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := lifecycle.RunSweep(ctx, conn, mailer, cfg); err != nil {
					log.Printf("lifecycle sweep error: %v", err)
				}
			}
		}
	}()

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
	}

	go func() {
		log.Printf("The Billboard listening on %s (DB: %s)", cfg.Addr, cfg.DBPath)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

// NewRouter wires all HTTP routes and embedded static assets.
func NewRouter(app *handlers.App, webFS fs.FS) http.Handler {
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

	// Organizer / Poster routes (tokenized private access)
	mux.HandleFunc("GET /post", app.HandlePostPage)
	mux.HandleFunc("POST /post", app.HandlePostSubmit)
	mux.HandleFunc("GET /manage/resend", app.HandleManageResendPage)
	mux.HandleFunc("POST /manage/resend", app.HandleManageResendSubmit)
	mux.HandleFunc("GET /manage/{token}", app.HandleManageView)
	mux.HandleFunc("GET /manage/{token}/export.csv", app.HandleManageExportCSV)
	mux.HandleFunc("POST /manage/{token}/renew", app.HandleManageRenew)
	mux.HandleFunc("POST /manage/{token}/edit", app.HandleManageEdit)
	mux.HandleFunc("POST /manage/{token}/close", app.HandleManageClose)
	mux.HandleFunc("POST /manage/{token}/applicants/{appID}/delete", app.HandleManageDeleteApplicant)

	// Coordinator Admin routes (zero PII)
	mux.HandleFunc("GET /admin/login", app.HandleAdminLoginPage)
	mux.HandleFunc("POST /admin/login", app.HandleAdminLoginSubmit)
	mux.HandleFunc("POST /admin/logout", app.HandleAdminLogout)
	mux.HandleFunc("GET /admin", app.HandleAdminDashboard)
	mux.HandleFunc("POST /admin/listings/{id}/approve", app.HandleAdminApprove)
	mux.HandleFunc("POST /admin/listings/{id}/reject", app.HandleAdminReject)
	mux.HandleFunc("POST /admin/listings/{id}/close", app.HandleAdminClose)
	mux.HandleFunc("POST /admin/lifecycle/sweep", app.HandleAdminLifecycleSweep)

	return withSecurityHeaders(mux)
}

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		if strings.HasPrefix(r.URL.Path, "/manage/") || strings.HasPrefix(r.URL.Path, "/admin") {
			w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		}
		next.ServeHTTP(w, r)
	})
}
