package httpapi

type CreatePeerPayload struct {
	Name       string   `json:"name"`
	PublicKey  string   `json:"publicKey"`
	AllowedIPs []string `json:"allowedIps,omitempty"` // optional; kalau kosong auto IP /32
	Endpoint   string   `json:"endpoint,omitempty"`
	Keepalive  *int     `json:"keepalive,omitempty"`
}

type UpdatePeerPayload struct {
	Name       *string   `json:"name,omitempty"`
	AllowedIPs *[]string `json:"allowedIps,omitempty"`
	Endpoint   *string   `json:"endpoint,omitempty"`
	Keepalive  *int      `json:"keepalive,omitempty"` // set value
	ClearKA    *bool     `json:"clearKeepalive,omitempty"`
	Enabled    *bool     `json:"enabled,omitempty"`
}
