package handler

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	"thebillboard/pkg/config"
	"thebillboard/pkg/db"
	"thebillboard/pkg/handlers"
	"thebillboard/pkg/lifecycle"
	"thebillboard/pkg/notify"
	"thebillboard/pkg/router"
	"thebillboard/pkg/store"
	"thebillboard/web"
)

var (
	initOnce sync.Once
	appMux   http.Handler
	initErr  error
)

func initHandler() {
	cfg := config.Load()
	dsn := cfg.DSNOrPath()
	// If no DATABASE_URL is configured in serverless, fall back to writable /tmp.
	if cfg.DatabaseURL == "" && cfg.DBPath == "billboard.db" {
		dsn = "/tmp/billboard.db"
	}

	conn, err := db.Open(dsn)
	if err != nil {
		initErr = fmt.Errorf("database init failed: %w", err)
		return
	}

	mailer := notify.New(cfg)
	st := store.New(conn)
	st.SetPIISecret(cfg.SessionSecret)

	app, err := handlers.NewApp(st, mailer, cfg, web.Assets)
	if err != nil {
		initErr = fmt.Errorf("template init failed: %w", err)
		return
	}
	app.SweepFunc = func(c context.Context) error {
		return lifecycle.RunSweep(c, conn, mailer, cfg)
	}

	appMux = router.New(app, web.Assets, cfg)
}

// Handler is the Vercel Go serverless entrypoint.
func Handler(w http.ResponseWriter, r *http.Request) {
	initOnce.Do(initHandler)
	if initErr != nil {
		http.Error(w, initErr.Error(), http.StatusInternalServerError)
		return
	}
	appMux.ServeHTTP(w, r)
}
