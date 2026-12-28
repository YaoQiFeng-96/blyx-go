package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ServerInfo mirrors the `server_info` table of x1_4_game.
type ServerInfo struct {
	ID       int32
	Opened   bool
	Maintain bool
	OpenTime time.Time
}

// ServerInfoRepo provides access to the server_info table.
type ServerInfoRepo struct {
	db *sql.DB
}

func NewServerInfoRepo(db *sql.DB) *ServerInfoRepo { return &ServerInfoRepo{db: db} }

// Get returns the server info row or (nil, nil) if not found.
func (r *ServerInfoRepo) Get(ctx context.Context, id int32) (*ServerInfo, error) {
	si := &ServerInfo{}
	var opened, maintain string
	var openTime sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT id, COALESCE(opened,'false'), COALESCE(maintain,'false'), open_time FROM server_info WHERE id = ? LIMIT 1",
		id,
	).Scan(&si.ID, &opened, &maintain, &openTime)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	si.Opened = parseBool(opened)
	si.Maintain = parseBool(maintain)
	si.OpenTime = timeVal(openTime)
	return si, nil
}

// Insert inserts a server_info row.
func (r *ServerInfoRepo) Insert(ctx context.Context, si *ServerInfo) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO server_info (insert_time, update_time, id, opened, maintain, open_time) VALUES (?,?,?,?,?,?)",
		now, now, si.ID, boolStr(si.Opened), boolStr(si.Maintain), nullTime(si.OpenTime),
	)
	return err
}
