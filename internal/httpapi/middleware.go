package httpapi

import (
	"net/http"
	"strings"

	"wgpanel/internal/config"
)

func tokenAuth(cfg config.Config) func(http.Handler) http.Handler {
	// Kalau AdminToken kosong, middleware ini no-op (mTLS dari Caddy tetap jadi pagar utama).
	if strings.TrimSpace(cfg.AdminToken) == "" {
		return func(next http.Handler) http.Handler { return next }
	}

	want := "Bearer " + cfg.AdminToken
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got := r.Header.Get("Authorization")
			if got != want {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
