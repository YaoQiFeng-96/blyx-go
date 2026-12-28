package backstage

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

func dbTime(t sql.NullTime) time.Time { return timeVal(t) }

func nullableTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t
}

// ---- game_platform ----

type dbPlatform struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int64
	Name       string
	UserID     int64
	UserName   string
}

type platformJSON struct {
	InsertTime *int64 `json:"insertTime"`
	UpdateTime *int64 `json:"updateTime"`
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	UserID     int64  `json:"userId"`
	UserName   string `json:"userName"`
}

func (p *dbPlatform) toJSON() platformJSON {
	return platformJSON{msPtr(p.InsertTime), msPtr(p.UpdateTime), p.ID, p.Name, p.UserID, p.UserName}
}

const platformCols = `insert_time, update_time, id, COALESCE(name,''), user_id, COALESCE(user_name,'')`

func scanPlatform(sc interface{ Scan(dest ...any) error }) (*dbPlatform, error) {
	p := &dbPlatform{}
	var it, ut sql.NullTime
	if err := sc.Scan(&it, &ut, &p.ID, &p.Name, &p.UserID, &p.UserName); err != nil {
		return nil, err
	}
	p.InsertTime, p.UpdateTime = timeVal(it), timeVal(ut)
	return p, nil
}

func listPlatforms(ctx context.Context, db *sql.DB) ([]*dbPlatform, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+platformCols+" FROM game_platform ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbPlatform, 0)
	for rows.Next() {
		p, err := scanPlatform(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func getPlatform(ctx context.Context, db *sql.DB, id int64) (*dbPlatform, error) {
	p, err := scanPlatform(db.QueryRowContext(ctx, "SELECT "+platformCols+" FROM game_platform WHERE id = ? LIMIT 1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return p, err
}

func insertPlatform(ctx context.Context, db *sql.DB, p *dbPlatform) error {
	now := time.Now().Truncate(time.Second)
	p.InsertTime, p.UpdateTime = now, now
	res, err := db.ExecContext(ctx, `INSERT INTO game_platform (insert_time, update_time, name, user_id, user_name) VALUES (?,?,?,?,?)`, now, now, p.Name, p.UserID, p.UserName)
	if err != nil {
		return err
	}
	p.ID, _ = res.LastInsertId()
	return nil
}

func updatePlatform(ctx context.Context, db *sql.DB, p *dbPlatform) error {
	now := time.Now().Truncate(time.Second)
	p.UpdateTime = now
	_, err := db.ExecContext(ctx, "UPDATE game_platform SET update_time=?, name=? WHERE id=?", now, p.Name, p.ID)
	return err
}

// ---- game_channel ----

type dbChannel struct {
	InsertTime      time.Time
	UpdateTime      time.Time
	ID              int64
	Name            string
	PlatformID      int64
	PlatformName    string
	UserID          int64
	UserName        string
	BulletinID      int64
	ProgramVersion  string
	ResourceVersion string
}

type channelJSON struct {
	InsertTime      *int64 `json:"insertTime"`
	UpdateTime      *int64 `json:"updateTime"`
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	PlatformID      int64  `json:"platformId"`
	PlatformName    string `json:"platformName"`
	UserID          int64  `json:"userId"`
	UserName        string `json:"userName"`
	BulletinID      int64  `json:"bulletinId"`
	ProgramVersion  string `json:"programVersion"`
	ResourceVersion string `json:"resourceVersion"`
}

func (c *dbChannel) toJSON() channelJSON {
	return channelJSON{msPtr(c.InsertTime), msPtr(c.UpdateTime), c.ID, c.Name, c.PlatformID, c.PlatformName, c.UserID, c.UserName, c.BulletinID, c.ProgramVersion, c.ResourceVersion}
}

const channelCols = `insert_time, update_time, id, COALESCE(name,''), platform_id, COALESCE(platform_name,''), user_id, COALESCE(user_name,''), bulletin_id, COALESCE(program_version,''), COALESCE(resource_version,'')`

func scanChannel(sc interface{ Scan(dest ...any) error }) (*dbChannel, error) {
	c := &dbChannel{}
	var it, ut sql.NullTime
	if err := sc.Scan(&it, &ut, &c.ID, &c.Name, &c.PlatformID, &c.PlatformName, &c.UserID, &c.UserName, &c.BulletinID, &c.ProgramVersion, &c.ResourceVersion); err != nil {
		return nil, err
	}
	c.InsertTime, c.UpdateTime = timeVal(it), timeVal(ut)
	return c, nil
}

func listChannels(ctx context.Context, db *sql.DB) ([]*dbChannel, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+channelCols+" FROM game_channel ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbChannel, 0)
	for rows.Next() {
		c, err := scanChannel(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func getChannel(ctx context.Context, db *sql.DB, id int64) (*dbChannel, error) {
	c, err := scanChannel(db.QueryRowContext(ctx, "SELECT "+channelCols+" FROM game_channel WHERE id = ? LIMIT 1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return c, err
}

func insertChannel(ctx context.Context, db *sql.DB, c *dbChannel) error {
	now := time.Now().Truncate(time.Second)
	c.InsertTime, c.UpdateTime = now, now
	res, err := db.ExecContext(ctx, `INSERT INTO game_channel (insert_time, update_time, name, platform_id, platform_name, user_id, user_name, bulletin_id, program_version, resource_version) VALUES (?,?,?,?,?,?,?,?,?,?)`,
		now, now, c.Name, c.PlatformID, c.PlatformName, c.UserID, c.UserName, c.BulletinID, c.ProgramVersion, c.ResourceVersion)
	if err != nil {
		return err
	}
	c.ID, _ = res.LastInsertId()
	return nil
}

func updateChannel(ctx context.Context, db *sql.DB, c *dbChannel) error {
	now := time.Now().Truncate(time.Second)
	c.UpdateTime = now
	_, err := db.ExecContext(ctx, `UPDATE game_channel SET update_time=?, name=?, bulletin_id=?, program_version=?, resource_version=? WHERE id=?`,
		now, c.Name, c.BulletinID, c.ProgramVersion, c.ResourceVersion, c.ID)
	return err
}

func deleteChannel(ctx context.Context, db *sql.DB, id int64) error {
	_, err := db.ExecContext(ctx, "DELETE FROM game_channel WHERE id = ?", id)
	return err
}

func updateChannelPlatformName(ctx context.Context, db *sql.DB, platformID int64, name string) error {
	now := time.Now().Truncate(time.Second)
	_, err := db.ExecContext(ctx, "UPDATE game_channel SET platform_name=?, update_time=? WHERE platform_id=?", name, now, platformID)
	return err
}

func updateChannelServerChannelName(ctx context.Context, db *sql.DB, channelID int64, name string) error {
	now := time.Now().Truncate(time.Second)
	_, err := db.ExecContext(ctx, "UPDATE game_channel_server SET channel_name=?, update_time=? WHERE channel_id=?", name, now, channelID)
	return err
}

func updateRegionChannelName(ctx context.Context, db *sql.DB, channelID int64, name string) error {
	now := time.Now().Truncate(time.Second)
	_, err := db.ExecContext(ctx, "UPDATE game_region SET channel_name=?, update_time=? WHERE channel_id=?", name, now, channelID)
	return err
}

// ---- game_region ----

type dbRegion struct {
	InsertTime  time.Time
	UpdateTime  time.Time
	ID          int64
	RegionID    int32
	Name        string
	ChannelID   int64
	ChannelName string
	ServerType  int32
}

type regionJSON struct {
	InsertTime  *int64 `json:"insertTime"`
	UpdateTime  *int64 `json:"updateTime"`
	ID          int64  `json:"id"`
	RegionID    int32  `json:"regionId"`
	Name        string `json:"name"`
	ChannelID   int64  `json:"channelId"`
	ChannelName string `json:"channelName"`
	ServerType  int32  `json:"serverType"`
}

func (r *dbRegion) toJSON() regionJSON {
	return regionJSON{msPtr(r.InsertTime), msPtr(r.UpdateTime), r.ID, r.RegionID, r.Name, r.ChannelID, r.ChannelName, r.ServerType}
}

const regionCols = `insert_time, update_time, id, region_id, COALESCE(name,''), channel_id, COALESCE(channel_name,''), server_type`

func scanRegion(sc interface{ Scan(dest ...any) error }) (*dbRegion, error) {
	r := &dbRegion{}
	var it, ut sql.NullTime
	if err := sc.Scan(&it, &ut, &r.ID, &r.RegionID, &r.Name, &r.ChannelID, &r.ChannelName, &r.ServerType); err != nil {
		return nil, err
	}
	r.InsertTime, r.UpdateTime = timeVal(it), timeVal(ut)
	return r, nil
}

func listRegionsByChannel(ctx context.Context, db *sql.DB, channelID int64) ([]*dbRegion, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+regionCols+" FROM game_region WHERE channel_id = ? ORDER BY region_id", channelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbRegion, 0)
	for rows.Next() {
		r, err := scanRegion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func queryRegionsPage(ctx context.Context, db *sql.DB, page, pageSize int) (int64, []*dbRegion, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	var count int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM game_region").Scan(&count); err != nil {
		return 0, nil, err
	}
	rows, err := db.QueryContext(ctx, "SELECT "+regionCols+" FROM game_region ORDER BY channel_id, region_id LIMIT ?, ?", (page-1)*pageSize, pageSize)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*dbRegion, 0)
	for rows.Next() {
		r, err := scanRegion(rows)
		if err != nil {
			return 0, nil, err
		}
		out = append(out, r)
	}
	return count, out, rows.Err()
}

func getRegionByChannelRegion(ctx context.Context, db *sql.DB, channelID int64, regionID int32) (*dbRegion, error) {
	r, err := scanRegion(db.QueryRowContext(ctx, "SELECT "+regionCols+" FROM game_region WHERE channel_id = ? AND region_id = ? LIMIT 1", channelID, regionID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return r, err
}

func getRegionByID(ctx context.Context, db *sql.DB, id int64) (*dbRegion, error) {
	r, err := scanRegion(db.QueryRowContext(ctx, "SELECT "+regionCols+" FROM game_region WHERE id = ? LIMIT 1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return r, err
}

func insertRegion(ctx context.Context, db *sql.DB, r *dbRegion) error {
	now := time.Now().Truncate(time.Second)
	r.InsertTime, r.UpdateTime = now, now
	res, err := db.ExecContext(ctx, `INSERT INTO game_region (insert_time, update_time, region_id, name, channel_id, channel_name, server_type) VALUES (?,?,?,?,?,?,?)`,
		now, now, r.RegionID, r.Name, r.ChannelID, r.ChannelName, r.ServerType)
	if err != nil {
		return err
	}
	r.ID, _ = res.LastInsertId()
	return nil
}

func updateRegion(ctx context.Context, db *sql.DB, r *dbRegion) error {
	now := time.Now().Truncate(time.Second)
	r.UpdateTime = now
	_, err := db.ExecContext(ctx, "UPDATE game_region SET update_time=?, name=?, server_type=? WHERE id=?", now, r.Name, r.ServerType, r.ID)
	return err
}

func deleteRegion(ctx context.Context, db *sql.DB, id int64) error {
	_, err := db.ExecContext(ctx, "DELETE FROM game_region WHERE id = ?", id)
	return err
}

// ---- game_channel_server ----

type dbChannelServer struct {
	InsertTime  time.Time
	UpdateTime  time.Time
	ID          int64
	ChannelID   int64
	ChannelName string
	ServerUID   int32
	ServerID    int32
	ServerName  string
	RegionID    int32
	RegionName  string
	UserID      int64
	UserName    string
	Recommend   bool
}

type channelServerJSON struct {
	InsertTime  *int64 `json:"insertTime"`
	UpdateTime  *int64 `json:"updateTime"`
	ID          int64  `json:"id"`
	ChannelID   int64  `json:"channelId"`
	ChannelName string `json:"channelName"`
	ServerUID   int32  `json:"serverUid"`
	ServerID    int32  `json:"serverId"`
	ServerName  string `json:"serverName"`
	RegionID    int32  `json:"regionId"`
	RegionName  string `json:"regionName"`
	UserID      int64  `json:"userId"`
	UserName    string `json:"userName"`
	Recommend   bool   `json:"recommend"`
}

func (r *dbChannelServer) toJSON() channelServerJSON {
	return channelServerJSON{msPtr(r.InsertTime), msPtr(r.UpdateTime), r.ID, r.ChannelID, r.ChannelName, r.ServerUID, r.ServerID, r.ServerName, r.RegionID, r.RegionName, r.UserID, r.UserName, r.Recommend}
}

const channelServerCols = `insert_time, update_time, id, channel_id, COALESCE(channel_name,''), server_uid, server_id, COALESCE(server_name,''), region_id, COALESCE(region_name,''), user_id, COALESCE(user_name,''), COALESCE(recommend,'false')`

func scanChannelServer(sc interface{ Scan(dest ...any) error }) (*dbChannelServer, error) {
	r := &dbChannelServer{}
	var it, ut sql.NullTime
	var recommend string
	if err := sc.Scan(&it, &ut, &r.ID, &r.ChannelID, &r.ChannelName, &r.ServerUID, &r.ServerID, &r.ServerName, &r.RegionID, &r.RegionName, &r.UserID, &r.UserName, &recommend); err != nil {
		return nil, err
	}
	r.InsertTime, r.UpdateTime = timeVal(it), timeVal(ut)
	r.Recommend = scanBool(recommend)
	return r, nil
}

func listChannelServersByChannel(ctx context.Context, db *sql.DB, channelID int64) ([]*dbChannelServer, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+channelServerCols+" FROM game_channel_server WHERE channel_id = ?", channelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbChannelServer, 0)
	for rows.Next() {
		r, err := scanChannelServer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func queryChannelServersPage(ctx context.Context, db *sql.DB, page, pageSize int) (int64, []*dbChannelServer, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	var count int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM game_channel_server").Scan(&count); err != nil {
		return 0, nil, err
	}
	rows, err := db.QueryContext(ctx, "SELECT "+channelServerCols+" FROM game_channel_server ORDER BY id DESC LIMIT ?, ?", (page-1)*pageSize, pageSize)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*dbChannelServer, 0)
	for rows.Next() {
		r, err := scanChannelServer(rows)
		if err != nil {
			return 0, nil, err
		}
		out = append(out, r)
	}
	return count, out, rows.Err()
}

func getChannelServer(ctx context.Context, db *sql.DB, channelID int64, serverID int32) (*dbChannelServer, error) {
	r, err := scanChannelServer(db.QueryRowContext(ctx, "SELECT "+channelServerCols+" FROM game_channel_server WHERE channel_id = ? AND server_id = ? LIMIT 1", channelID, serverID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return r, err
}

func listChannelServersByServerUID(ctx context.Context, db *sql.DB, serverUID int32) ([]*dbChannelServer, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+channelServerCols+" FROM game_channel_server WHERE server_uid = ?", serverUID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbChannelServer, 0)
	for rows.Next() {
		r, err := scanChannelServer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func insertChannelServer(ctx context.Context, db *sql.DB, r *dbChannelServer) error {
	now := time.Now().Truncate(time.Second)
	r.InsertTime, r.UpdateTime = now, now
	res, err := db.ExecContext(ctx, `INSERT INTO game_channel_server (insert_time, update_time, channel_id, channel_name, server_uid, server_id, server_name, region_id, region_name, user_id, user_name, recommend) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		now, now, r.ChannelID, r.ChannelName, r.ServerUID, r.ServerID, r.ServerName, r.RegionID, r.RegionName, r.UserID, r.UserName, boolStr(r.Recommend))
	if err != nil {
		return err
	}
	r.ID, _ = res.LastInsertId()
	return nil
}

func updateChannelServer(ctx context.Context, db *sql.DB, r *dbChannelServer) error {
	now := time.Now().Truncate(time.Second)
	r.UpdateTime = now
	_, err := db.ExecContext(ctx, `UPDATE game_channel_server SET update_time=?, channel_name=?, server_name=?, region_id=?, region_name=?, recommend=? WHERE id=?`,
		now, r.ChannelName, r.ServerName, r.RegionID, r.RegionName, boolStr(r.Recommend), r.ID)
	return err
}

func deleteChannelServerByID(ctx context.Context, db *sql.DB, id int64) error {
	_, err := db.ExecContext(ctx, "DELETE FROM game_channel_server WHERE id = ?", id)
	return err
}

func deleteChannelServersByChannel(ctx context.Context, db *sql.DB, channelID int64) error {
	_, err := db.ExecContext(ctx, "DELETE FROM game_channel_server WHERE channel_id = ?", channelID)
	return err
}

// clearRegionFromChannelServers mirrors GameRegionController.delete: rows of
// the same channel whose region_id equals the deleted region.
func clearRegionFromChannelServers(ctx context.Context, db *sql.DB, channelID int64, regionID int32) error {
	now := time.Now().Truncate(time.Second)
	_, err := db.ExecContext(ctx, "UPDATE game_channel_server SET region_id=0, region_name='', update_time=? WHERE channel_id=? AND region_id=?", now, channelID, regionID)
	return err
}

// ---- game_server ----

type dbServer struct {
	InsertTime       time.Time
	UpdateTime       time.Time
	ID               int32
	PlatformID       int64
	PlatformName     string
	ServerID         int32
	Name             string
	ServerType       int32
	SocketType       string
	ExternalIP       string
	InternalIP       string
	TCPPort          int32
	HTTPPort         int32
	DBGameName       string
	DBLogName        string
	Status           int32
	Recommend        bool
	OpenTime         time.Time
	RealOpenTime     time.Time
	SendOpenStatus   int32
	Maintain         bool
	MaintainResponse bool
	Merge            bool
	Hide             bool
}

const serverCols = `insert_time, update_time, id, platform_id, COALESCE(platform_name,''), server_id, COALESCE(name,''), server_type, COALESCE(socket_type,''),
	COALESCE(external_ip,''), COALESCE(internal_ip,''), tcp_port, http_port, COALESCE(db_game_name,''), COALESCE(db_log_name,''), status,
	COALESCE(recommend,'false'), open_time, real_open_time, send_open_status, COALESCE(maintain,'false'), COALESCE(maintain_response,'false'),
	COALESCE(merge,'false'), COALESCE(hide,'false')`

func scanServer(sc interface{ Scan(dest ...any) error }) (*dbServer, error) {
	s := &dbServer{}
	var it, ut, ot, rot sql.NullTime
	var recommend, maintain, maintainResponse, merge, hide string
	err := sc.Scan(&it, &ut, &s.ID, &s.PlatformID, &s.PlatformName, &s.ServerID, &s.Name, &s.ServerType, &s.SocketType,
		&s.ExternalIP, &s.InternalIP, &s.TCPPort, &s.HTTPPort, &s.DBGameName, &s.DBLogName, &s.Status,
		&recommend, &ot, &rot, &s.SendOpenStatus, &maintain, &maintainResponse, &merge, &hide)
	if err != nil {
		return nil, err
	}
	s.InsertTime, s.UpdateTime = timeVal(it), timeVal(ut)
	s.OpenTime, s.RealOpenTime = timeVal(ot), timeVal(rot)
	s.Recommend, s.Maintain, s.MaintainResponse, s.Merge, s.Hide = scanBool(recommend), scanBool(maintain), scanBool(maintainResponse), scanBool(merge), scanBool(hide)
	return s, nil
}

func listServers(ctx context.Context, db *sql.DB) ([]*dbServer, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+serverCols+" FROM game_server ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbServer, 0)
	for rows.Next() {
		s, err := scanServer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func getServerByID(ctx context.Context, db *sql.DB, id int32) (*dbServer, error) {
	s, err := scanServer(db.QueryRowContext(ctx, "SELECT "+serverCols+" FROM game_server WHERE id = ? LIMIT 1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return s, err
}

func getServerByPlatformAndServer(ctx context.Context, db *sql.DB, platformID int64, serverID int32) (*dbServer, error) {
	s, err := scanServer(db.QueryRowContext(ctx, "SELECT "+serverCols+" FROM game_server WHERE platform_id = ? AND server_id = ? LIMIT 1", platformID, serverID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return s, err
}

func insertServer(ctx context.Context, db *sql.DB, s *dbServer) error {
	now := time.Now().Truncate(time.Second)
	s.InsertTime, s.UpdateTime = now, now
	res, err := db.ExecContext(ctx, `INSERT INTO game_server (insert_time, update_time, platform_id, platform_name, server_id, name, server_type, socket_type, external_ip, internal_ip, tcp_port, http_port, db_game_name, db_log_name, status, recommend, open_time, real_open_time, send_open_status, maintain, maintain_response, merge, hide)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		now, now, s.PlatformID, s.PlatformName, s.ServerID, s.Name, s.ServerType, s.SocketType, s.ExternalIP, s.InternalIP, s.TCPPort, s.HTTPPort, s.DBGameName, s.DBLogName, s.Status, boolStr(s.Recommend), s.OpenTime, s.RealOpenTime, s.SendOpenStatus, boolStr(s.Maintain), boolStr(s.MaintainResponse), boolStr(s.Merge), boolStr(s.Hide))
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	s.ID = int32(id)
	return nil
}

func updateServer(ctx context.Context, db *sql.DB, s *dbServer) error {
	now := time.Now().Truncate(time.Second)
	s.UpdateTime = now
	_, err := db.ExecContext(ctx, `UPDATE game_server SET update_time=?, name=?, server_type=?, socket_type=?, external_ip=?, internal_ip=?, tcp_port=?, http_port=?, db_game_name=?, db_log_name=?, status=?, recommend=?, open_time=?, real_open_time=?, send_open_status=?, maintain=?, maintain_response=?, hide=? WHERE id=?`,
		now, s.Name, s.ServerType, s.SocketType, s.ExternalIP, s.InternalIP, s.TCPPort, s.HTTPPort, s.DBGameName, s.DBLogName, s.Status, boolStr(s.Recommend), s.OpenTime, s.RealOpenTime, s.SendOpenStatus, boolStr(s.Maintain), boolStr(s.MaintainResponse), boolStr(s.Hide), s.ID)
	return err
}

// ---- game_server_runtime ----

type dbServerRuntime struct {
	InsertTime    time.Time
	UpdateTime    time.Time
	ServerUID     int32
	RegisterNum   int32
	CreateNum     int32
	OnlineNum     int32
	BattleNum     int32
	CurrBattleNum int32
	Running       bool
	HeartTime     time.Time
	MaxMemory     string
	FreeMemory    string
	TotalMemory   string
	UsedMemory    string
	LeftMemory    string
}

const runtimeCols = `insert_time, update_time, server_uid, register_num, create_num, online_num, battle_num, curr_battle_num, COALESCE(running,'false'), heart_time, COALESCE(max_memory,''), COALESCE(free_memory,''), COALESCE(total_memory,''), COALESCE(used_memory,''), COALESCE(left_memory,'')`

func scanRuntime(sc interface{ Scan(dest ...any) error }) (*dbServerRuntime, error) {
	r := &dbServerRuntime{}
	var it, ut, ht sql.NullTime
	var running string
	err := sc.Scan(&it, &ut, &r.ServerUID, &r.RegisterNum, &r.CreateNum, &r.OnlineNum, &r.BattleNum, &r.CurrBattleNum, &running, &ht, &r.MaxMemory, &r.FreeMemory, &r.TotalMemory, &r.UsedMemory, &r.LeftMemory)
	if err != nil {
		return nil, err
	}
	r.InsertTime, r.UpdateTime, r.HeartTime = timeVal(it), timeVal(ut), timeVal(ht)
	r.Running = scanBool(running)
	return r, nil
}

func listRuntimes(ctx context.Context, db *sql.DB) ([]*dbServerRuntime, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+runtimeCols+" FROM game_server_runtime")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbServerRuntime, 0)
	for rows.Next() {
		r, err := scanRuntime(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func getRuntime(ctx context.Context, db *sql.DB, serverUID int32) (*dbServerRuntime, error) {
	r, err := scanRuntime(db.QueryRowContext(ctx, "SELECT "+runtimeCols+" FROM game_server_runtime WHERE server_uid = ? LIMIT 1", serverUID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return r, err
}

func insertRuntime(ctx context.Context, db *sql.DB, r *dbServerRuntime) error {
	now := time.Now().Truncate(time.Second)
	r.InsertTime, r.UpdateTime = now, now
	_, err := db.ExecContext(ctx, `INSERT INTO game_server_runtime (insert_time, update_time, server_uid, register_num, create_num, online_num, battle_num, curr_battle_num, running, heart_time, max_memory, free_memory, total_memory, used_memory, left_memory) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		now, now, r.ServerUID, r.RegisterNum, r.CreateNum, r.OnlineNum, r.BattleNum, r.CurrBattleNum, boolStr(r.Running), nullableTime(r.HeartTime), r.MaxMemory, r.FreeMemory, r.TotalMemory, r.UsedMemory, r.LeftMemory)
	return err
}

func updateRuntime(ctx context.Context, db *sql.DB, r *dbServerRuntime) error {
	now := time.Now().Truncate(time.Second)
	r.UpdateTime = now
	_, err := db.ExecContext(ctx, `UPDATE game_server_runtime SET update_time=?, register_num=?, create_num=?, online_num=?, battle_num=?, curr_battle_num=?, running=?, heart_time=?, max_memory=?, free_memory=?, total_memory=?, used_memory=?, left_memory=? WHERE server_uid=?`,
		now, r.RegisterNum, r.CreateNum, r.OnlineNum, r.BattleNum, r.CurrBattleNum, boolStr(r.Running), nullableTime(r.HeartTime), r.MaxMemory, r.FreeMemory, r.TotalMemory, r.UsedMemory, r.LeftMemory, r.ServerUID)
	return err
}

// ---- bulletin ----

type dbBulletin struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int64
	Title      string
	Content    string
}

type bulletinJSON struct {
	InsertTime *int64 `json:"insertTime"`
	UpdateTime *int64 `json:"updateTime"`
	ID         int64  `json:"id"`
	Title      string `json:"title"`
	Content    string `json:"content"`
}

func (b *dbBulletin) toJSON() bulletinJSON {
	return bulletinJSON{msPtr(b.InsertTime), msPtr(b.UpdateTime), b.ID, b.Title, b.Content}
}

const bulletinCols = `insert_time, update_time, id, COALESCE(title,''), COALESCE(content,'')`

func scanBulletin(sc interface{ Scan(dest ...any) error }) (*dbBulletin, error) {
	b := &dbBulletin{}
	var it, ut sql.NullTime
	if err := sc.Scan(&it, &ut, &b.ID, &b.Title, &b.Content); err != nil {
		return nil, err
	}
	b.InsertTime, b.UpdateTime = timeVal(it), timeVal(ut)
	return b, nil
}

func listBulletins(ctx context.Context, db *sql.DB) ([]*dbBulletin, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+bulletinCols+" FROM bulletin ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbBulletin, 0)
	for rows.Next() {
		b, err := scanBulletin(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func getBulletin(ctx context.Context, db *sql.DB, id int64) (*dbBulletin, error) {
	b, err := scanBulletin(db.QueryRowContext(ctx, "SELECT "+bulletinCols+" FROM bulletin WHERE id = ? LIMIT 1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return b, err
}

func insertBulletin(ctx context.Context, db *sql.DB, b *dbBulletin) error {
	now := time.Now().Truncate(time.Second)
	b.InsertTime, b.UpdateTime = now, now
	res, err := db.ExecContext(ctx, "INSERT INTO bulletin (insert_time, update_time, title, content) VALUES (?,?,?,?)", now, now, b.Title, b.Content)
	if err != nil {
		return err
	}
	b.ID, _ = res.LastInsertId()
	return nil
}

func updateBulletin(ctx context.Context, db *sql.DB, b *dbBulletin) error {
	now := time.Now().Truncate(time.Second)
	b.UpdateTime = now
	_, err := db.ExecContext(ctx, "UPDATE bulletin SET update_time=?, title=?, content=? WHERE id=?", now, b.Title, b.Content, b.ID)
	return err
}

func deleteBulletin(ctx context.Context, db *sql.DB, id int64) error {
	_, err := db.ExecContext(ctx, "DELETE FROM bulletin WHERE id = ?", id)
	return err
}

// ---- client_version ----

type dbClientVersion struct {
	InsertTime        time.Time
	UpdateTime        time.Time
	ID                int64
	ChannelID         int64
	ChannelName       string
	VersionCode       int32
	ServerType        int32
	RemoteURL         string
	ResourceVersion   string
	Remark            string
	PcResourceVersion string
	QuickURL          string
}

type clientVersionJSON struct {
	InsertTime        *int64 `json:"insertTime"`
	UpdateTime        *int64 `json:"updateTime"`
	ID                int64  `json:"id"`
	ChannelID         int64  `json:"channelId"`
	ChannelName       string `json:"channelName"`
	VersionCode       int32  `json:"versionCode"`
	ServerType        int32  `json:"serverType"`
	RemoteURL         string `json:"remoteUrl"`
	ResourceVersion   string `json:"resourceVersion"`
	Remark            string `json:"remark"`
	PcResourceVersion string `json:"pcResourceVersion"`
	QuickURL          string `json:"quickUrl"`
}

func (v *dbClientVersion) toJSON() clientVersionJSON {
	return clientVersionJSON{msPtr(v.InsertTime), msPtr(v.UpdateTime), v.ID, v.ChannelID, v.ChannelName, v.VersionCode, v.ServerType, v.RemoteURL, v.ResourceVersion, v.Remark, v.PcResourceVersion, v.QuickURL}
}

const clientVersionCols = `insert_time, update_time, id, channel_id, COALESCE(channel_name,''), version_code, server_type, COALESCE(remote_url,''), COALESCE(resource_version,''), COALESCE(remark,''), COALESCE(pc_resource_version,''), COALESCE(quick_url,'')`

func scanClientVersion(sc interface{ Scan(dest ...any) error }) (*dbClientVersion, error) {
	v := &dbClientVersion{}
	var it, ut sql.NullTime
	if err := sc.Scan(&it, &ut, &v.ID, &v.ChannelID, &v.ChannelName, &v.VersionCode, &v.ServerType, &v.RemoteURL, &v.ResourceVersion, &v.Remark, &v.PcResourceVersion, &v.QuickURL); err != nil {
		return nil, err
	}
	v.InsertTime, v.UpdateTime = timeVal(it), timeVal(ut)
	return v, nil
}

func queryClientVersions(ctx context.Context, db *sql.DB, channelID int64, page, pageSize int) (int64, []*dbClientVersion, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	where := ""
	args := []any{}
	if channelID > 0 {
		where = " WHERE channel_id = ?"
		args = append(args, channelID)
	}
	var count int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM client_version"+where, args...).Scan(&count); err != nil {
		return 0, nil, err
	}
	qargs := append(append([]any{}, args...), (page-1)*pageSize, pageSize)
	rows, err := db.QueryContext(ctx, "SELECT "+clientVersionCols+" FROM client_version"+where+" ORDER BY id LIMIT ?, ?", qargs...)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*dbClientVersion, 0)
	for rows.Next() {
		v, err := scanClientVersion(rows)
		if err != nil {
			return 0, nil, err
		}
		out = append(out, v)
	}
	return count, out, rows.Err()
}

func getClientVersionByID(ctx context.Context, db *sql.DB, id int64) (*dbClientVersion, error) {
	v, err := scanClientVersion(db.QueryRowContext(ctx, "SELECT "+clientVersionCols+" FROM client_version WHERE id = ? LIMIT 1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return v, err
}

func getClientVersionByChannelVersion(ctx context.Context, db *sql.DB, channelID int64, versionCode int32) (*dbClientVersion, error) {
	v, err := scanClientVersion(db.QueryRowContext(ctx, "SELECT "+clientVersionCols+" FROM client_version WHERE channel_id = ? AND version_code = ? LIMIT 1", channelID, versionCode))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return v, err
}

func insertClientVersion(ctx context.Context, db *sql.DB, v *dbClientVersion) error {
	now := time.Now().Truncate(time.Second)
	v.InsertTime, v.UpdateTime = now, now
	res, err := db.ExecContext(ctx, `INSERT INTO client_version (insert_time, update_time, channel_id, channel_name, version_code, server_type, remote_url, resource_version, remark, pc_resource_version, quick_url) VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		now, now, v.ChannelID, v.ChannelName, v.VersionCode, v.ServerType, v.RemoteURL, v.ResourceVersion, v.Remark, v.PcResourceVersion, v.QuickURL)
	if err != nil {
		return err
	}
	v.ID, _ = res.LastInsertId()
	return nil
}

func updateClientVersion(ctx context.Context, db *sql.DB, v *dbClientVersion) error {
	now := time.Now().Truncate(time.Second)
	v.UpdateTime = now
	_, err := db.ExecContext(ctx, `UPDATE client_version SET update_time=?, server_type=?, remote_url=?, resource_version=?, remark=?, pc_resource_version=?, quick_url=? WHERE id=?`,
		now, v.ServerType, v.RemoteURL, v.ResourceVersion, v.Remark, v.PcResourceVersion, v.QuickURL, v.ID)
	return err
}

func deleteClientVersion(ctx context.Context, db *sql.DB, id int64) error {
	_, err := db.ExecContext(ctx, "DELETE FROM client_version WHERE id = ?", id)
	return err
}

// ---- user_channel ----

type dbUserChannel struct {
	InsertTime    time.Time
	UpdateTime    time.Time
	ID            int64
	UserID        int64
	UserName      string
	ChannelID     int64
	ChannelName   string
	GrantUserID   int64
	GrantUserName string
}

const userChannelCols = `insert_time, update_time, id, user_id, COALESCE(user_name,''), channel_id, COALESCE(channel_name,''), grant_user_id, COALESCE(grant_user_name,'')`

func scanUserChannel(sc interface{ Scan(dest ...any) error }) (*dbUserChannel, error) {
	u := &dbUserChannel{}
	var it, ut sql.NullTime
	if err := sc.Scan(&it, &ut, &u.ID, &u.UserID, &u.UserName, &u.ChannelID, &u.ChannelName, &u.GrantUserID, &u.GrantUserName); err != nil {
		return nil, err
	}
	u.InsertTime, u.UpdateTime = timeVal(it), timeVal(ut)
	return u, nil
}

func listUserChannels(ctx context.Context, db *sql.DB, userID int64) ([]*dbUserChannel, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+userChannelCols+" FROM user_channel WHERE user_id = ? ORDER BY channel_id", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbUserChannel, 0)
	for rows.Next() {
		u, err := scanUserChannel(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func insertUserChannel(ctx context.Context, db *sql.DB, u *dbUserChannel) error {
	now := time.Now().Truncate(time.Second)
	u.InsertTime, u.UpdateTime = now, now
	res, err := db.ExecContext(ctx, `INSERT INTO user_channel (insert_time, update_time, user_id, user_name, channel_id, channel_name, grant_user_id, grant_user_name) VALUES (?,?,?,?,?,?,?,?)`,
		now, now, u.UserID, u.UserName, u.ChannelID, u.ChannelName, u.GrantUserID, u.GrantUserName)
	if err != nil {
		return err
	}
	u.ID, _ = res.LastInsertId()
	return nil
}

func deleteUserChannelsByIDs(ctx context.Context, db *sql.DB, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	q := "DELETE FROM user_channel WHERE id IN ("
	args := make([]any, 0, len(ids))
	for i, id := range ids {
		if i > 0 {
			q += ","
		}
		q += "?"
		args = append(args, id)
	}
	q += ")"
	_, err := db.ExecContext(ctx, q, args...)
	return err
}
