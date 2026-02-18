package service

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/netip"
	"strings"
	"sync"
	"time"

	"wgpanel/internal/config"
	"wgpanel/internal/model"
	"wgpanel/internal/store"
	"wgpanel/internal/wg"
)

type Deps struct {
	Log   *slog.Logger
	Store *store.SQLiteStore
	WG    *wg.Manager
	Cfg   config.Config
}

type Service struct {
	log *slog.Logger
	st  *store.SQLiteStore
	wg  *wg.Manager
	cfg config.Config

	mu sync.Map // device -> *sync.Mutex
}

func New(d Deps) *Service {
	return &Service{log: d.Log, st: d.Store, wg: d.WG, cfg: d.Cfg}
}

func (s *Service) lock(device string) func() {
	v, _ := s.mu.LoadOrStore(device, &sync.Mutex{})
	m := v.(*sync.Mutex)
	m.Lock()
	return m.Unlock
}

type CreatePeerReq struct {
	Device     string
	Name       string
	PublicKey  string
	AllowedIPs []string
	Endpoint   string
	Keepalive  *int
}

type UpdatePeerReq struct {
	Name       *string
	AllowedIPs *[]string
	Endpoint   *string
	Keepalive  **int // pointer to pointer: nil=unchanged, &nil=clear, &val=set
	Enabled    *bool
}

func (s *Service) ListPeers(ctx context.Context, device string) ([]model.PeerView, error) {
	peers, err := s.st.ListPeers(ctx, device)
	if err != nil {
		return nil, err
	}

	// runtime status (best effort)
	runtime := map[string]model.PeerRuntime{}
	if dev, err := s.wg.GetDevice(device); err == nil {
		for _, p := range dev.Peers {
			rt := model.PeerRuntime{
				PublicKey:     p.PublicKey.String(),
				LastHandshake: p.LastHandshakeTime.Unix(),
				RxBytes:       int64(p.ReceiveBytes),
				TxBytes:       int64(p.TransmitBytes),
			}
			if p.Endpoint != nil {
				rt.Endpoint = p.Endpoint.String()
			}
			runtime[rt.PublicKey] = rt
		}
	}

	out := make([]model.PeerView, 0, len(peers))
	for _, p := range peers {
		pv := model.PeerView{Peer: p}
		if rt, ok := runtime[p.PublicKey]; ok {
			pv.Runtime = &rt
		}
		out = append(out, pv)
	}
	return out, nil
}

func (s *Service) CreatePeer(ctx context.Context, actor string, req CreatePeerReq) (*model.Peer, error) {
	if strings.TrimSpace(req.Device) == "" {
		return nil, errors.New("device required")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("name required")
	}

	unlock := s.lock(req.Device)
	defer unlock()

	pub, err := parsePublicKey(req.PublicKey)
	if err != nil {
		return nil, errors.New("invalid publicKey")
	}

	ep, err := parseEndpoint(req.Endpoint)
	if err != nil {
		return nil, err
	}

	allowed, err := parsePrefixes(req.AllowedIPs)
	if err != nil {
		return nil, err
	}

	// IPAM: kalau allowed kosong, auto assign 1 IP /32 dari pool
	if len(allowed) == 0 {
		ip, err := s.allocateIPv4(ctx, req.Device)
		if err != nil {
			return nil, err
		}
		allowed = []netip.Prefix{netip.PrefixFrom(ip, 32)}
		req.AllowedIPs = []string{netip.PrefixFrom(ip, 32).String()}
	}

	// overlap check (simple): pastikan allowed /32 tidak dipakai peer enabled lain
	if err := s.ensureNoOverlap(ctx, req.Device, req.AllowedIPs); err != nil {
		return nil, err
	}

	now := time.Now().UTC()

	tx, err := s.st.DB().BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	p := model.Peer{
		Device:     req.Device,
		Name:       req.Name,
		PublicKey:  req.PublicKey,
		AllowedIPs: strings.Join(req.AllowedIPs, ","),
		Endpoint:   strings.TrimSpace(req.Endpoint),
		Keepalive:  req.Keepalive,
		Enabled:    true,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	id, err := s.st.InsertPeerTx(ctx, tx, p)
	if err != nil {
		return nil, err
	}
	p.ID = id

	// Apply to kernel first, then commit DB
	if err := s.wg.ApplyPeer(req.Device, wg.PeerApply{
		PublicKey:         pub,
		Remove:            false,
		Endpoint:          ep,
		AllowedIPs:        allowed,
		PersistentKA:      req.Keepalive,
		ReplaceAllowedIPs: true,
	}); err != nil {
		return nil, err
	}

	_ = s.st.InsertAuditTx(ctx, tx, actor, "peer.create", req.Device, req.PublicKey, "created "+req.Name)

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &p, nil
}

func (s *Service) UpdatePeer(ctx context.Context, actor, device, pubKey string, req UpdatePeerReq) (*model.Peer, error) {
	unlock := s.lock(device)
	defer unlock()

	existing, err := s.st.GetPeer(ctx, device, pubKey)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errors.New("peer not found")
	}

	pub, err := parsePublicKey(pubKey)
	if err != nil {
		return nil, errors.New("invalid publicKey")
	}

	upd := *existing
	upd.UpdatedAt = time.Now().UTC()

	var applyAllowed []netip.Prefix
	var applyEndpoint = existing.Endpoint
	var applyKA = existing.Keepalive

	if req.Name != nil {
		upd.Name = strings.TrimSpace(*req.Name)
	}
	if req.Endpoint != nil {
		upd.Endpoint = strings.TrimSpace(*req.Endpoint)
		applyEndpoint = upd.Endpoint
	}
	if req.Keepalive != nil {
		// req.Keepalive == &nil berarti clear keepalive
		upd.Keepalive = *req.Keepalive
		applyKA = upd.Keepalive
	}
	if req.Enabled != nil {
		upd.Enabled = *req.Enabled
		if !upd.Enabled {
			t := time.Now().UTC()
			upd.RevokedAt = &t
		} else {
			upd.RevokedAt = nil
		}
	}
	if req.AllowedIPs != nil {
		upd.AllowedIPs = strings.Join(*req.AllowedIPs, ",")
		if err := s.ensureNoOverlap(ctx, device, *req.AllowedIPs); err != nil {
			return nil, err
		}
		pfx, err := parsePrefixes(*req.AllowedIPs)
		if err != nil {
			return nil, err
		}
		applyAllowed = pfx
	} else {
		// use existing
		pfx, _ := parsePrefixes(strings.Split(existing.AllowedIPs, ","))
		applyAllowed = pfx
	}

	ep, err := parseEndpoint(applyEndpoint)
	if err != nil {
		return nil, err
	}

	tx, err := s.st.DB().BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Apply: kalau disabled → Remove peer dari interface
	if !upd.Enabled {
		if err := s.wg.ApplyPeer(device, wg.PeerApply{
			PublicKey: pub,
			Remove:    true,
		}); err != nil {
			return nil, err
		}
	} else {
		if err := s.wg.ApplyPeer(device, wg.PeerApply{
			PublicKey:         pub,
			Remove:            false,
			Endpoint:          ep,
			AllowedIPs:        applyAllowed,
			PersistentKA:      applyKA,
			ReplaceAllowedIPs: true,
		}); err != nil {
			return nil, err
		}
	}

	if err := s.st.UpdatePeerTx(ctx, tx, device, pubKey, upd); err != nil {
		return nil, err
	}
	_ = s.st.InsertAuditTx(ctx, tx, actor, "peer.update", device, pubKey, "updated "+upd.Name)

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &upd, nil
}

func (s *Service) DeletePeer(ctx context.Context, actor, device, pubKey string) error {
	// soft delete: disable + revoked_at, then Remove from kernel
	unlock := s.lock(device)
	defer unlock()

	existing, err := s.st.GetPeer(ctx, device, pubKey)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("peer not found")
	}

	pub, err := parsePublicKey(pubKey)
	if err != nil {
		return errors.New("invalid publicKey")
	}

	tx, err := s.st.DB().BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// remove from interface first
	if err := s.wg.ApplyPeer(device, wg.PeerApply{
		PublicKey: pub,
		Remove:    true,
	}); err != nil {
		return err
	}

	upd := *existing
	upd.Enabled = false
	now := time.Now().UTC()
	upd.RevokedAt = &now
	upd.UpdatedAt = now

	if err := s.st.UpdatePeerTx(ctx, tx, device, pubKey, upd); err != nil {
		return err
	}
	_ = s.st.InsertAuditTx(ctx, tx, actor, "peer.revoke", device, pubKey, "revoked "+existing.Name)

	return tx.Commit()
}

// --- helpers ---

func (s *Service) allocateIPv4(ctx context.Context, device string) (netip.Addr, error) {
	peers, err := s.st.ListPeers(ctx, device)
	if err != nil {
		return netip.Addr{}, err
	}

	used := map[netip.Addr]bool{}
	for _, p := range peers {
		if !p.Enabled {
			continue
		}
		parts := strings.Split(p.AllowedIPs, ",")
		for _, c := range parts {
			c = strings.TrimSpace(c)
			if c == "" {
				continue
			}
			pfx, err := netip.ParsePrefix(c)
			if err != nil {
				continue
			}
			if pfx.Addr().Is4() {
				used[pfx.Addr()] = true
			}
		}
	}

	// iterate start..end
	for ip := s.cfg.PoolStart; ; ip = nextAddr(ip) {
		if !ip.IsValid() || !ip.Is4() {
			break
		}
		if ip.Compare(s.cfg.PoolEnd) > 0 {
			break
		}
		if !s.cfg.PoolCIDR.Contains(ip) {
			continue
		}
		if !used[ip] {
			return ip, nil
		}
	}

	return netip.Addr{}, errors.New("ip pool exhausted")
}

func (s *Service) ensureNoOverlap(ctx context.Context, device string, wanted []string) error {
	peers, err := s.st.ListPeers(ctx, device)
	if err != nil {
		return err
	}

	wset := map[string]bool{}
	for _, w := range wanted {
		w = strings.TrimSpace(w)
		if w == "" {
			continue
		}
		// normalize
		pfx, err := netip.ParsePrefix(w)
		if err != nil {
			return errors.New("invalid allowedIps")
		}
		wset[pfx.Masked().String()] = true
	}

	for _, p := range peers {
		if !p.Enabled {
			continue
		}
		for _, e := range strings.Split(p.AllowedIPs, ",") {
			e = strings.TrimSpace(e)
			if e == "" {
				continue
			}
			pfx, err := netip.ParsePrefix(e)
			if err != nil {
				continue
			}
			if wset[pfx.Masked().String()] {
				return errors.New("allowedIps overlap with existing enabled peer")
			}
		}
	}
	return nil
}
