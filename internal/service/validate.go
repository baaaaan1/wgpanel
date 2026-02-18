package service

import (
	"errors"
	"net"
	"net/netip"
	"strings"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func parsePublicKey(s string) (wgtypes.Key, error) {
	return wgtypes.ParseKey(strings.TrimSpace(s))
}

func parseEndpoint(s string) (*net.UDPAddr, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	ep, err := net.ResolveUDPAddr("udp", s)
	if err != nil {
		return nil, errors.New("invalid endpoint")
	}
	return ep, nil
}

func parsePrefixes(cidrs []string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, s := range cidrs {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		p, err := netip.ParsePrefix(s)
		if err != nil {
			return nil, errors.New("invalid allowedIps")
		}
		out = append(out, p.Masked())
	}
	return out, nil
}
