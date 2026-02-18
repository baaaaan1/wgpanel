PRAGMA journal_mode = WAL;

CREATE TABLE IF NOT EXISTS peers (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  device TEXT NOT NULL,
  name TEXT NOT NULL,
  public_key TEXT NOT NULL,
  allowed_ips TEXT NOT NULL,
  endpoint TEXT,
  keepalive INTEGER,
  enabled INTEGER NOT NULL DEFAULT 1,
  revoked_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  UNIQUE(device, public_key)
);

CREATE INDEX IF NOT EXISTS idx_peers_device ON peers(device);
CREATE INDEX IF NOT EXISTS idx_peers_device_enabled ON peers(device, enabled);

CREATE TABLE IF NOT EXISTS audit_logs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  actor TEXT NOT NULL,
  action TEXT NOT NULL,
  device TEXT NOT NULL,
  peer_public_key TEXT,
  detail TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_audit_created ON audit_logs(created_at);
