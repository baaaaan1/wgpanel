package wg

import (
	"net"
	"net/netip"
	"time"

	"golang.zx2c4.com/wireguard/wgctrl"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

type Manager struct {
	c *wgctrl.Client
}

func NewManager() (*Manager, error) {
	c, err := wgctrl.New()
	if err != nil {
		return nil, err
	}
	return &Manager{c: c}, nil
}

func (m *Manager) Close() error { return m.c.Close() }

func (m *Manager) GetDevice(name string) (*wgtypes.Device, error) {
	return m.c.Device(name)
}

type PeerApply struct {
	PublicKey         wgtypes.Key
	Remove            bool
	Endpoint          *net.UDPAddr
	AllowedIPs        []netip.Prefix
	PersistentKA      *int // seconds
	ReplaceAllowedIPs bool
}

func (m *Manager) ApplyPeer(device string, p PeerApply) error {
	var allowed []net.IPNet
	for _, pr := range p.AllowedIPs {
		ip := net.IP(pr.Addr().AsSlice())
		ones := pr.Bits()
		bits := 128
		if pr.Addr().Is4() {
			bits = 32
		}
		mask := net.CIDRMask(ones, bits)
		allowed = append(allowed, net.IPNet{IP: ip, Mask: mask})
	}

	pc := wgtypes.PeerConfig{
		PublicKey:         p.PublicKey,
		Remove:            p.Remove,
		Endpoint:          p.Endpoint,
		ReplaceAllowedIPs: p.ReplaceAllowedIPs,
		AllowedIPs:        allowed,
	}

	if p.PersistentKA != nil {
		d := time.Duration(*p.PersistentKA) * time.Second
		pc.PersistentKeepaliveInterval = &d
	}

	cfg := wgtypes.Config{Peers: []wgtypes.PeerConfig{pc}}
	return m.c.ConfigureDevice(device, cfg)
}
