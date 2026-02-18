package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"wgpanel/internal/service"
)

func (a *api) healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
}

func (a *api) listPeers(w http.ResponseWriter, r *http.Request) {
	device := chi.URLParam(r, "device")

	out, err := a.svc.ListPeers(r.Context(), device)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, out)
}

func (a *api) createPeer(w http.ResponseWriter, r *http.Request) {
	device := chi.URLParam(r, "device")

	var p CreatePeerPayload
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	actor := "admin" // nanti bisa diisi dari auth context
	peer, err := a.svc.CreatePeer(r.Context(), actor, service.CreatePeerReq{
		Device:     device,
		Name:       p.Name,
		PublicKey:  p.PublicKey,
		AllowedIPs: p.AllowedIPs,
		Endpoint:   p.Endpoint,
		Keepalive:  p.Keepalive,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, peer)
}

func (a *api) updatePeer(w http.ResponseWriter, r *http.Request) {
	device := chi.URLParam(r, "device")
	pub := chi.URLParam(r, "publicKey")

	var p UpdatePeerPayload
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	var ka **int
	if p.ClearKA != nil && *p.ClearKA {
		var nilInt *int = nil
		ka = &nilInt
	} else if p.Keepalive != nil {
		v := *p.Keepalive
		ka = &(&v)
	}

	actor := "admin"
	peer, err := a.svc.UpdatePeer(r.Context(), actor, device, pub, service.UpdatePeerReq{
		Name:      p.Name,
		AllowedIPs: p.AllowedIPs,
		Endpoint:  p.Endpoint,
		Keepalive: ka,
		Enabled:   p.Enabled,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, peer)
}

func (a *api) deletePeer(w http.ResponseWriter, r *http.Request) {
	device := chi.URLParam(r, "device")
	pub := chi.URLParam(r, "publicKey")

	actor := "admin"
	if err := a.svc.DeletePeer(r.Context(), actor, device, pub); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
