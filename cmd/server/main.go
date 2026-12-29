package main

import (
	"context"
	"io/fs"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"thebillboard/pkg/config"
	"thebillboard/pkg/db"
	"thebillboard/pkg/handlers"
	"thebillboard/pkg/lifecycle"
	"thebillboard/pkg/notify"
	"thebillboard/pkg/router"
	"thebillboard/pkg/store"
	"thebillboard/web"
)

func main() {
	cfg := config.Load()

	dsn := cfg.DSNOrPath()
	conn, err := db.Open(dsn)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}
	defer conn.Close()

	mailer := notify.New(cfg)
	st := store.New(conn)
	st.SetPIISecret(cfg.SessionSecret)

	app, err := handlers.NewApp(st, mailer, cfg, web.Assets)
	if err != nil {
		log.Fatalf("template init failed: %v", err)
	}
	app.SweepFunc = func(c context.Context) error {
		return lifecycle.RunSweep(c, conn, mailer, cfg)
	}

	mux := router.New(app, web.Assets, cfg)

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

	dbLabel := cfg.DBPath
	if cfg.DatabaseURL != "" {
		dbLabel = "postgres"
	}
	go func() {
		log.Printf("The Billboard listening on %s (DB: %s)", cfg.Addr, dbLabel)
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
	return router.New(app, webFS, config.Config{})
}
