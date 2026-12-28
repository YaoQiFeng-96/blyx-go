package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ServerInfo mirrors the `server_info` table of x1_4_game.
type ServerInfo struct {
	ID                int32
	Opened            bool
	Maintain          bool
	OpenTime          time.Time
	HeartBeatTime     time.Time
	OnlineCountTime   time.Time
	OnlineScatterTime time.Time
	Online5minuteTime time.Time
	ResumeCountTime   time.Time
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
	var openTime, heartBeatTime, onlineCountTime, onlineScatterTime, online5minuteTime, resumeCountTime sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT id, COALESCE(opened,'false'), COALESCE(maintain,'false'), open_time, heart_beat_time, online_count_time, online_scatter_time, online_5minute_time, resume_count_time FROM server_info WHERE id = ? LIMIT 1",
		id,
	).Scan(&si.ID, &opened, &maintain, &openTime, &heartBeatTime, &onlineCountTime, &onlineScatterTime, &online5minuteTime, &resumeCountTime)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	si.Opened = parseBool(opened)
	si.Maintain = parseBool(maintain)
	si.OpenTime = timeVal(openTime)
	si.HeartBeatTime = timeVal(heartBeatTime)
	si.OnlineCountTime = timeVal(onlineCountTime)
	si.OnlineScatterTime = timeVal(onlineScatterTime)
	si.Online5minuteTime = timeVal(online5minuteTime)
	si.ResumeCountTime = timeVal(resumeCountTime)
	return si, nil
}

// Insert inserts a server_info row.
func (r *ServerInfoRepo) Insert(ctx context.Context, si *ServerInfo) error {
	now := time.Now()
	var hb any
	if !si.HeartBeatTime.IsZero() {
		hb = si.HeartBeatTime
	}
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO server_info (insert_time, update_time, id, opened, maintain, open_time, heart_beat_time) VALUES (?,?,?,?,?,?,?)",
		now, now, si.ID, boolStr(si.Opened), boolStr(si.Maintain), nullTime(si.OpenTime), hb,
	)
	return err
}

// Update persists opened/maintain/open_time/heart_beat_time for the row.
func (r *ServerInfoRepo) Update(ctx context.Context, si *ServerInfo) error {
	var hb any
	if !si.HeartBeatTime.IsZero() {
		hb = si.HeartBeatTime
	}
	_, err := r.db.ExecContext(ctx,
		"UPDATE server_info SET update_time=?, opened=?, maintain=?, open_time=?, heart_beat_time=?, online_count_time=?, online_scatter_time=?, online_5minute_time=?, resume_count_time=? WHERE id=?",
		time.Now(), boolStr(si.Opened), boolStr(si.Maintain), nullTime(si.OpenTime), hb,
		nullTime(si.OnlineCountTime), nullTime(si.OnlineScatterTime), nullTime(si.Online5minuteTime), nullTime(si.ResumeCountTime), si.ID,
	)
	return err
}
