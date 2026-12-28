// Package backstage is the Go rewrite of the client-facing part of
// x1-backstage (Spring Boot) backed by the `x1_backstage` MySQL database.
package backstage

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ClientVersion mirrors table `client_version`.
type ClientVersion struct {
	ID                int64
	ChannelID         int64
	VersionCode       int32
	ServerType        int32
	RemoteURL         string
	ResourceVersion   string
	PcResourceVersion string
}

// GameChannel mirrors table `game_channel`.
type GameChannel struct {
	ID         int64
	Name       string
	PlatformID int64
	BulletinID int64
}

// GameServer mirrors table `game_server`.
type GameServer struct {
	ID         int32
	PlatformID int64
	ServerID   int32
	Name       string
	ServerType int32
	SocketType string
	ExternalIP string
	InternalIP string
	TCPPort    int32
	HTTPPort   int32
	Status     int32
	Recommend  bool
	Maintain   bool
	Merge      bool
	Hide       bool
}

// GameRegion mirrors table `game_region`.
type GameRegion struct {
	ID         int64
	RegionID   int32
	Name       string
	ChannelID  int64
	ServerType int32
}

// GameChannelServer mirrors table `game_channel_server`.
type GameChannelServer struct {
	ID         int64
	ChannelID  int64
	ServerUID  int32
	ServerID   int32
	ServerName string
	RegionID   int32
	RegionName string
	Recommend  bool
}

// Bulletin mirrors table `bulletin`.
type Bulletin struct {
	ID      int64
	Title   string
	Content string
}

// Player mirrors table `x1_backstage.player` (the report snapshot kept by the
// backstage, not the game database player table).
type Player struct {
	ID            int64
	PlatformID    int64
	ChannelID     int64
	OpenID        string
	ServerID      int32
	Nick          string
	Head          string
	Sex           int32
	Level         int32
	Gold          int64
	Diamond       int64
	Fighting      int64
	Recharge      int64
	Online        bool
	DailyOnline   int64
	BornTime      time.Time
	LastLoginTime time.Time
}

// Store wraps SQL access to x1_backstage.
type Store struct {
	db *sql.DB
}

// NewStore creates a backstage store.
func NewStore(db *sql.DB) *Store { return &Store{db: db} }

func parseBoolStr(s string) bool { return s == "true" || s == "1" || s == "TRUE" }

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func timeVal(t sql.NullTime) time.Time {
	if t.Valid {
		return t.Time
	}
	return time.Time{}
}

func nullTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t.Truncate(time.Second)
}

// GetClientVersion looks up client_version by (channel_id, version_code).
// The Java side keys the cache by redisOwnerKey=channelId and
// redisHashKey=versionCode.
func (s *Store) GetClientVersion(ctx context.Context, channelID int64, versionCode int32) (*ClientVersion, error) {
	cv := &ClientVersion{}
	err := s.db.QueryRowContext(ctx, `SELECT id, channel_id, version_code, server_type, COALESCE(remote_url,''), COALESCE(resource_version,''), COALESCE(pc_resource_version,'')
		FROM client_version WHERE channel_id = ? AND version_code = ? LIMIT 1`, channelID, versionCode).
		Scan(&cv.ID, &cv.ChannelID, &cv.VersionCode, &cv.ServerType, &cv.RemoteURL, &cv.ResourceVersion, &cv.PcResourceVersion)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return cv, nil
}

// GetGameChannel looks up game_channel by id.
func (s *Store) GetGameChannel(ctx context.Context, id int64) (*GameChannel, error) {
	c := &GameChannel{}
	err := s.db.QueryRowContext(ctx, `SELECT id, COALESCE(name,''), platform_id, bulletin_id FROM game_channel WHERE id = ? LIMIT 1`, id).
		Scan(&c.ID, &c.Name, &c.PlatformID, &c.BulletinID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

// GetBulletin looks up bulletin by id.
func (s *Store) GetBulletin(ctx context.Context, id int64) (*Bulletin, error) {
	b := &Bulletin{}
	err := s.db.QueryRowContext(ctx, `SELECT id, COALESCE(title,''), COALESCE(content,'') FROM bulletin WHERE id = ? LIMIT 1`, id).
		Scan(&b.ID, &b.Title, &b.Content)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return b, nil
}

const gameServerColumns = `id, platform_id, server_id, COALESCE(name,''), server_type, COALESCE(socket_type,''),
	COALESCE(external_ip,''), COALESCE(internal_ip,''), tcp_port, http_port, status,
	COALESCE(recommend,'false'), COALESCE(maintain,'false'), COALESCE(merge,'false'), COALESCE(hide,'false')`

func scanGameServer(sc interface{ Scan(dest ...any) error }) (*GameServer, error) {
	g := &GameServer{}
	var recommend, maintain, merge, hide string
	err := sc.Scan(&g.ID, &g.PlatformID, &g.ServerID, &g.Name, &g.ServerType, &g.SocketType,
		&g.ExternalIP, &g.InternalIP, &g.TCPPort, &g.HTTPPort, &g.Status,
		&recommend, &maintain, &merge, &hide)
	if err != nil {
		return nil, err
	}
	g.Recommend = parseBoolStr(recommend)
	g.Maintain = parseBoolStr(maintain)
	g.Merge = parseBoolStr(merge)
	g.Hide = parseBoolStr(hide)
	return g, nil
}

// GetGameServerByID looks up game_server by its unique id (server uid).
func (s *Store) GetGameServerByID(ctx context.Context, id int32) (*GameServer, error) {
	g, err := scanGameServer(s.db.QueryRowContext(ctx, "SELECT "+gameServerColumns+" FROM game_server WHERE id = ? LIMIT 1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return g, nil
}

// GetGameServerByPlatformAndServer looks up game_server by (platform_id, server_id).
func (s *Store) GetGameServerByPlatformAndServer(ctx context.Context, platformID int64, serverID int32) (*GameServer, error) {
	g, err := scanGameServer(s.db.QueryRowContext(ctx,
		"SELECT "+gameServerColumns+" FROM game_server WHERE platform_id = ? AND server_id = ? LIMIT 1", platformID, serverID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return g, nil
}

// GetGameRegionByID looks up game_region by its primary key id.
func (s *Store) GetGameRegionByID(ctx context.Context, id int64) (*GameRegion, error) {
	r := &GameRegion{}
	err := s.db.QueryRowContext(ctx, `SELECT id, region_id, COALESCE(name,''), channel_id, server_type FROM game_region WHERE id = ? LIMIT 1`, id).
		Scan(&r.ID, &r.RegionID, &r.Name, &r.ChannelID, &r.ServerType)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r, nil
}

// ListGameRegionsByChannel lists game_region rows of a channel.
func (s *Store) ListGameRegionsByChannel(ctx context.Context, channelID int64) ([]GameRegion, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, region_id, COALESCE(name,''), channel_id, server_type FROM game_region WHERE channel_id = ?`, channelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GameRegion
	for rows.Next() {
		var r GameRegion
		if err := rows.Scan(&r.ID, &r.RegionID, &r.Name, &r.ChannelID, &r.ServerType); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ListGameChannelServersByChannel lists game_channel_server rows of a channel.
func (s *Store) ListGameChannelServersByChannel(ctx context.Context, channelID int64) ([]GameChannelServer, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, channel_id, server_uid, server_id, COALESCE(server_name,''), region_id, COALESCE(region_name,''), COALESCE(recommend,'false')
		FROM game_channel_server WHERE channel_id = ?`, channelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GameChannelServer
	for rows.Next() {
		var g GameChannelServer
		var recommend string
		if err := rows.Scan(&g.ID, &g.ChannelID, &g.ServerUID, &g.ServerID, &g.ServerName, &g.RegionID, &g.RegionName, &recommend); err != nil {
			return nil, err
		}
		g.Recommend = parseBoolStr(recommend)
		out = append(out, g)
	}
	return out, rows.Err()
}

// ListPlayersByOpenID lists the backstage player snapshots of an account in a channel.
func (s *Store) ListPlayersByOpenID(ctx context.Context, channelID int64, openID string) ([]Player, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, platform_id, channel_id, COALESCE(open_id,''), server_id, COALESCE(nick,''), COALESCE(head,''), sex, level,
		gold, diamond, fighting, recharge, COALESCE(online,'false'), daily_online, born_time, last_login_time
		FROM player WHERE channel_id = ? AND open_id = ?`, channelID, openID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Player
	for rows.Next() {
		var p Player
		var online string
		var born, lastLogin sql.NullTime
		if err := rows.Scan(&p.ID, &p.PlatformID, &p.ChannelID, &p.OpenID, &p.ServerID, &p.Nick, &p.Head, &p.Sex, &p.Level,
			&p.Gold, &p.Diamond, &p.Fighting, &p.Recharge, &online, &p.DailyOnline, &born, &lastLogin); err != nil {
			return nil, err
		}
		p.Online = parseBoolStr(online)
		p.BornTime = timeVal(born)
		p.LastLoginTime = timeVal(lastLogin)
		out = append(out, p)
	}
	return out, rows.Err()
}

// InsertClientLog inserts a row into client_log (id is AUTO_INCREMENT).
func (s *Store) InsertClientLog(ctx context.Context, level, title, content, playerID, name, data string) error {
	now := time.Now().Truncate(time.Second)
	_, err := s.db.ExecContext(ctx, `INSERT INTO client_log (insert_time, update_time, level, title, content, player_id, name, data, send)
		VALUES (?,?,?,?,?,?,?,?,'false')`, now, now, level, title, content, playerID, name, data)
	return err
}

// UpsertPlayer inserts or updates a backstage player snapshot (mirrors the Java
// playerService.insertUpdate used by /api/playerReport).
func (s *Store) UpsertPlayer(ctx context.Context, p Player) error {
	now := time.Now().Truncate(time.Second)
	_, err := s.db.ExecContext(ctx, `INSERT INTO player (insert_time, update_time, id, platform_id, channel_id, open_id, server_id, nick, head, sex, level,
		gold, diamond, fighting, recharge, online, daily_online, born_time, last_login_time)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON DUPLICATE KEY UPDATE
		platform_id=VALUES(platform_id), channel_id=VALUES(channel_id), open_id=VALUES(open_id), server_id=VALUES(server_id),
		nick=VALUES(nick), head=VALUES(head), sex=VALUES(sex), level=VALUES(level), gold=VALUES(gold), diamond=VALUES(diamond),
		fighting=VALUES(fighting), recharge=VALUES(recharge), online=VALUES(online), daily_online=VALUES(daily_online),
		born_time=VALUES(born_time), last_login_time=VALUES(last_login_time), update_time=VALUES(update_time)`,
		now, now, p.ID, p.PlatformID, p.ChannelID, p.OpenID, p.ServerID, p.Nick, p.Head, p.Sex, p.Level,
		p.Gold, p.Diamond, p.Fighting, p.Recharge, boolStr(p.Online), p.DailyOnline, nullTime(p.BornTime), nullTime(p.LastLoginTime),
	)
	return err
}

// IncrementLoginDot bumps one timing counter of dot_data_login_statistic for
// (channel_id, date_str). col must come from dotColumns (whitelist).
func (s *Store) IncrementLoginDot(ctx context.Context, channelID int64, dateStr, col string) error {
	now := time.Now().Truncate(time.Second)
	q := "INSERT INTO dot_data_login_statistic (insert_time, update_time, id, channel_id, date_str, `" + col + "`) " +
		"SELECT ?, ?, COALESCE(MAX(id), 0) + 1, ?, ?, 1 FROM dot_data_login_statistic " +
		"ON DUPLICATE KEY UPDATE `" + col + "` = `" + col + "` + 1, update_time = VALUES(update_time)"
	_, err := s.db.ExecContext(ctx, q, now, now, channelID, dateStr)
	return err
}
