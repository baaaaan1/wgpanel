package store

import (
	"context"
	"database/sql"
	_ "modernc.org/sqlite"
	"time"

	_ "embed"

	"wgpanel/internal/model"
)

//go:embed migrations.sql
var migrationsSQL string

type SQLiteStore struct {
	db *sql.DB
}

func NewSQLite(path string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // simplest for SQLite
	return &SQLiteStore{db: db}, nil
}

func (s *SQLiteStore) Close() error { return s.db.Close() }

func (s *SQLiteStore) DB() *sql.DB { return s.db }

func (s *SQLiteStore) Migrate() error {
	_, err := s.db.Exec(migrationsSQL)
	return err
}

func (s *SQLiteStore) ListPeers(ctx context.Context, device string) ([]model.Peer, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, device, name, public_key, allowed_ips, COALESCE(endpoint,''), keepalive,
		       enabled, revoked_at, created_at, updated_at
		FROM peers
		WHERE device = ?
		ORDER BY id ASC
	`, device)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Peer
	for rows.Next() {
		var p model.Peer
		var endpoint string
		var keepalive sql.NullInt64
		var enabled int
		var revoked sql.NullString
		var created, updated string

		if err := rows.Scan(&p.ID, &p.Device, &p.Name, &p.PublicKey, &p.AllowedIPs, &endpoint, &keepalive,
			&enabled, &revoked, &created, &updated); err != nil {
			return nil, err
		}

		if endpoint != "" {
			p.Endpoint = endpoint
		}
		if keepalive.Valid {
			v := int(keepalive.Int64)
			p.Keepalive = &v
		}
		p.Enabled = enabled == 1
		if revoked.Valid && revoked.String != "" {
			t, _ := time.Parse(time.RFC3339Nano, revoked.String)
			p.RevokedAt = &t
		}
		p.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
		p.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updated)

		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) GetPeer(ctx context.Context, device, pubKey string) (*model.Peer, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, device, name, public_key, allowed_ips, COALESCE(endpoint,''), keepalive,
		       enabled, revoked_at, created_at, updated_at
		FROM peers
		WHERE device = ? AND public_key = ?
		LIMIT 1
	`, device, pubKey)

	var p model.Peer
	var endpoint string
	var keepalive sql.NullInt64
	var enabled int
	var revoked sql.NullString
	var created, updated string

	if err := row.Scan(&p.ID, &p.Device, &p.Name, &p.PublicKey, &p.AllowedIPs, &endpoint, &keepalive,
		&enabled, &revoked, &created, &updated); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	if endpoint != "" {
		p.Endpoint = endpoint
	}
	if keepalive.Valid {
		v := int(keepalive.Int64)
		p.Keepalive = &v
	}
	p.Enabled = enabled == 1
	if revoked.Valid && revoked.String != "" {
		t, _ := time.Parse(time.RFC3339Nano, revoked.String)
		p.RevokedAt = &t
	}
	p.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	p.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updated)
	return &p, nil
}

func (s *SQLiteStore) InsertPeerTx(ctx context.Context, tx *sql.Tx, p model.Peer) (int64, error) {
	res, err := tx.ExecContext(ctx, `
		INSERT INTO peers(device,name,public_key,allowed_ips,endpoint,keepalive,enabled,created_at,updated_at)
		VALUES(?,?,?,?,?,?,1,?,?)
	`, p.Device, p.Name, p.PublicKey, p.AllowedIPs, nullIfEmpty(p.Endpoint), nullIfNilInt(p.Keepalive),
		p.CreatedAt.Format(time.RFC3339Nano), p.UpdatedAt.Format(time.RFC3339Nano))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *SQLiteStore) UpdatePeerTx(ctx context.Context, tx *sql.Tx, device, pubKey string, upd model.Peer) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE peers
		SET name=?, allowed_ips=?, endpoint=?, keepalive=?, enabled=?, revoked_at=?, updated_at=?
		WHERE device=? AND public_key=?
	`, upd.Name, upd.AllowedIPs, nullIfEmpty(upd.Endpoint), nullIfNilInt(upd.Keepalive),
		boolToInt(upd.Enabled), nullIfTime(upd.RevokedAt), upd.UpdatedAt.Format(time.RFC3339Nano),
		device, pubKey)
	return err
}

func (s *SQLiteStore) InsertAuditTx(ctx context.Context, tx *sql.Tx, actor, action, device, peerPub, detail string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO audit_logs(actor,action,device,peer_public_key,detail,created_at)
		VALUES(?,?,?,?,?,?)
	`, actor, action, device, nullIfEmpty(peerPub), detail, time.Now().UTC().Format(time.RFC3339Nano))
	return err
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nullIfNilInt(v *int) any {
	if v == nil {
		return nil
	}
	return *v
}

func nullIfTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.Format(time.RFC3339Nano)
}
