package handlers

import (
	"context"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"time"

	"thebillboard/pkg/config"
	"thebillboard/pkg/notify"
	"thebillboard/pkg/security"
	"thebillboard/pkg/store"
)

// App holds shared dependencies and parsed templates for HTTP handlers.
type App struct {
	Store     *store.Store
	Mailer    *notify.Mailer
	Config    config.Config
	Limiter   *security.RateLimiter
	Templates map[string]*template.Template
	SweepFunc func(context.Context) error
}

// NewApp parses all page templates paired with layout.html.
func NewApp(s *store.Store, m *notify.Mailer, cfg config.Config, webFS fs.FS) (*App, error) {
	pages := []string{
		"board.html",
		"detail.html",
		"quick_apply.html",
		"post.html",
		"manage.html",
		"resend_manage.html",
		"organizer_portal.html",
		"coordinator_login.html",
		"coordinator_setup.html",
		"coordinator_forgot.html",
		"terms.html",
		"privacy.html",
		"admin_login.html",
		"admin.html",
	}
	tmpls := make(map[string]*template.Template, len(pages))
	for _, p := range pages {
		t, err := template.ParseFS(webFS, "templates/layout.html", "templates/"+p)
		if err != nil {
			return nil, err
		}
		tmpls[p] = t
	}
	return &App{
		Store:     s,
		Mailer:    m,
		Config:    cfg,
		Limiter:   security.NewDBRateLimiter(s.DB(), s.IsPostgres(), 15, time.Minute),
		Templates: tmpls,
	}, nil
}

func (a *App) render(w http.ResponseWriter, name string, status int, data any) {
	t, ok := a.Templates[name]
	if !ok {
		http.Error(w, "template not found", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := t.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("template %s error: %v", name, err)
	}
}

func (a *App) renderPartial(w http.ResponseWriter, name, block string, status int, data any) {
	t, ok := a.Templates[name]
	if !ok {
		http.Error(w, "template not found", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := t.ExecuteTemplate(w, block, data); err != nil {
		log.Printf("template %s#%s error: %v", name, block, err)
	}
}

func (a *App) checkPublicForm(w http.ResponseWriter, r *http.Request) bool {
	if !a.Limiter.Allow(r) {
		http.Error(w, "Too many requests. Please wait a minute and try again.", http.StatusTooManyRequests)
		return false
	}
	if !security.ValidateCSRF(r) {
		http.Error(w, "Invalid or expired form token. Please reload the page.", http.StatusForbidden)
		return false
	}
	// Honeypot field must remain empty.
	if r.FormValue("website") != "" {
		http.Error(w, "Invalid submission.", http.StatusBadRequest)
		return false
	}
	return true
}
