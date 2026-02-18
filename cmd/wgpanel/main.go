
---

### `cmd/wgpanel/main.go`
```go
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"wgpanel/internal/config"
	"wgpanel/internal/httpapi"
	"wgpanel/internal/service"
	"wgpanel/internal/store"
	"wgpanel/internal/wg"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(log)

	cfg := config.Load()

	st, err := store.NewSQLite(cfg.DBPath)
	if err != nil {
		log.Error("store init failed", "err", err)
		os.Exit(1)
	}
	defer st.Close()

	if err := st.Migrate(); err != nil {
		log.Error("migrate failed", "err", err)
		os.Exit(1)
	}

	wgMgr, err := wg.NewManager()
	if err != nil {
		log.Error("wg manager init failed", "err", err)
		os.Exit(1)
	}
	defer wgMgr.Close()

	svc := service.New(service.Deps{
		Log:   log,
		Store: st,
		WG:    wgMgr,
		Cfg:   cfg,
	})

	router := httpapi.NewRouter(httpapi.Deps{
		Log: log,
		Svc: svc,
		Cfg: cfg,
	})

	srv := &http.Server{
		Addr:              cfg.Listen,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Info("listening", "addr", cfg.Listen)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server error", "err", err)
		}
	}()

	// Graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	<-ctx.Done()
	stop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	log.Info("shutdown complete")
}
