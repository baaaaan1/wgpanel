package model

import "time"

type Peer struct {
	ID         int64      `json:"id"`
	Device     string     `json:"device"`
	Name       string     `json:"name"`
	PublicKey  string     `json:"publicKey"`
	AllowedIPs string     `json:"allowedIps"` // comma-separated CIDR(s)
	Endpoint   string     `json:"endpoint,omitempty"`
	Keepalive  *int       `json:"keepalive,omitempty"`
	Enabled    bool       `json:"enabled"`
	RevokedAt  *time.Time `json:"revokedAt,omitempty"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}

type PeerRuntime struct {
	PublicKey     string `json:"publicKey"`
	LastHandshake int64  `json:"lastHandshakeUnix,omitempty"`
	RxBytes       int64  `json:"rxBytes,omitempty"`
	TxBytes       int64  `json:"txBytes,omitempty"`
	Endpoint      string `json:"endpoint,omitempty"`
}

type PeerView struct {
	Peer
	Runtime *PeerRuntime `json:"runtime,omitempty"`
}
