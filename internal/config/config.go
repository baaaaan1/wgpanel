package config

import (
	"net/netip"
	"os"
)

type Config struct {
	Listen      string
	DBPath      string
	AdminToken  string

	PoolCIDR   netip.Prefix
	PoolStart  netip.Addr
	PoolEnd    netip.Addr
}

func Load() Config {
	c := Config{
		Listen:     getenv("WGPANEL_LISTEN", "127.0.0.1:8080"),
		DBPath:     getenv("WGPANEL_DB", "./wgpanel.db"),
		AdminToken: os.Getenv("WGPANEL_ADMIN_TOKEN"),
	}

	// IP pool defaults (buat 1–5 device)
	// Default: 10.7.0.0/24, allocate 10.7.0.2..10.7.0.10
	poolCIDR := getenv("WGPANEL_POOL_CIDR", "10.7.0.0/24")
	start := getenv("WGPANEL_POOL_START", "10.7.0.2")
	end := getenv("WGPANEL_POOL_END", "10.7.0.10")

	c.PoolCIDR = mustPrefix(poolCIDR)
	c.PoolStart = mustAddr(start)
	c.PoolEnd = mustAddr(end)

	return c
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func mustPrefix(s string) netip.Prefix {
	p, err := netip.ParsePrefix(s)
	if err != nil {
		panic("invalid WGPANEL_POOL_CIDR: " + s)
	}
	return p.Masked()
}

func mustAddr(s string) netip.Addr {
	a, err := netip.ParseAddr(s)
	if err != nil {
		panic("invalid addr: " + s)
	}
	return a
}
