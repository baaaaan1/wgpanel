package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"wgpanel/internal/config"
	"wgpanel/internal/service"
)

type Deps struct {
	Log *slog.Logger
	Svc *service.Service
	Cfg config.Config
}

type api struct {
	log *slog.Logger
	svc *service.Service
	cfg config.Config
}

func NewRouter(d Deps) http.Handler {
	a := &api{log: d.Log, svc: d.Svc, cfg: d.Cfg}

	r := chi.NewRouter()
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(10 * time.Second))
	r.Use(middleware.RequestSize(1 << 20)) // 1MB

	r.Get("/healthz", a.healthz)

	// API protected by optional Bearer token
	r.Route("/api", func(r chi.Router) {
		r.Use(tokenAuth(d.Cfg))

		r.Route("/devices/{device}", func(r chi.Router) {
			r.Get("/peers", a.listPeers)
			r.Post("/peers", a.createPeer)
			r.Put("/peers/{publicKey}", a.updatePeer)
			r.Delete("/peers/{publicKey}", a.deletePeer)
		})
	})

	return r
}
