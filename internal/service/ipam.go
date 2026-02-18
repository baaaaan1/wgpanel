package service

import (
	"net/netip"
)

func nextAddr(a netip.Addr) netip.Addr {
	// netip has Next() in newer Go, tapi aman pakai Add(1) via As4/As16 manual.
	// Untuk pool kecil IPv4, kita fokus IPv4 saja.
	if !a.Is4() {
		return a
	}
	v := a.As4()
	x := uint32(v[0])<<24 | uint32(v[1])<<16 | uint32(v[2])<<8 | uint32(v[3])
	x++
	return netip.AddrFrom4([4]byte{byte(x >> 24), byte(x >> 16), byte(x >> 8), byte(x)})
}
