package backstage

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---- white_list ----

type dbWhiteList struct {
	InsertTime  time.Time
	UpdateTime  time.Time
	ID          int64
	ChannelID   int64
	ChannelName string
	OpenID      string
	UserID      int64
	UserName    string
	Remark      string
}

type whiteListJSON struct {
	InsertTime  *int64 `json:"insertTime"`
	UpdateTime  *int64 `json:"updateTime"`
	ID          int64  `json:"id"`
	ChannelID   int64  `json:"channelId"`
	ChannelName string `json:"channelName"`
	OpenID      string `json:"openId"`
	UserID      int64  `json:"userId"`
	UserName    string `json:"userName"`
	Remark      string `json:"remark"`
}

func (w *dbWhiteList) toJSON() whiteListJSON {
	return whiteListJSON{msPtr(w.InsertTime), msPtr(w.UpdateTime), w.ID, w.ChannelID, w.ChannelName, w.OpenID, w.UserID, w.UserName, w.Remark}
}

const whiteListCols = `insert_time, update_time, id, channel_id, COALESCE(channel_name,''), COALESCE(open_id,''), user_id, COALESCE(user_name,''), COALESCE(remark,'')`

func scanWhiteList(sc interface{ Scan(dest ...any) error }) (*dbWhiteList, error) {
	w := &dbWhiteList{}
	var it, ut sql.NullTime
	if err := sc.Scan(&it, &ut, &w.ID, &w.ChannelID, &w.ChannelName, &w.OpenID, &w.UserID, &w.UserName, &w.Remark); err != nil {
		return nil, err
	}
	w.InsertTime, w.UpdateTime = timeVal(it), timeVal(ut)
	return w, nil
}

func queryWhiteListsPage(ctx context.Context, db *sql.DB, channelID int64, openIDLike string, page, pageSize int) (int64, []*dbWhiteList, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	where := " WHERE channel_id = ?"
	args := []any{channelID}
	if openIDLike != "" {
		where += " AND open_id LIKE ?"
		args = append(args, "%"+openIDLike+"%")
	}
	var count int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM white_list"+where, args...).Scan(&count); err != nil {
		return 0, nil, err
	}
	qargs := append(append([]any{}, args...), (page-1)*pageSize, pageSize)
	rows, err := db.QueryContext(ctx, "SELECT "+whiteListCols+" FROM white_list"+where+" ORDER BY id DESC LIMIT ?, ?", qargs...)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*dbWhiteList, 0)
	for rows.Next() {
		w, err := scanWhiteList(rows)
		if err != nil {
			return 0, nil, err
		}
		out = append(out, w)
	}
	return count, out, rows.Err()
}

func getWhiteListByID(ctx context.Context, db *sql.DB, id int64) (*dbWhiteList, error) {
	w, err := scanWhiteList(db.QueryRowContext(ctx, "SELECT "+whiteListCols+" FROM white_list WHERE id = ? LIMIT 1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return w, err
}

func insertWhiteList(ctx context.Context, db *sql.DB, w *dbWhiteList) error {
	now := time.Now().Truncate(time.Second)
	w.InsertTime, w.UpdateTime = now, now
	res, err := db.ExecContext(ctx, `INSERT INTO white_list (insert_time, update_time, channel_id, channel_name, open_id, user_id, user_name, remark) VALUES (?,?,?,?,?,?,?,?)`,
		now, now, w.ChannelID, w.ChannelName, w.OpenID, w.UserID, w.UserName, w.Remark)
	if err != nil {
		return err
	}
	w.ID, _ = res.LastInsertId()
	return nil
}

func deleteWhiteListByID(ctx context.Context, db *sql.DB, id int64) error {
	_, err := db.ExecContext(ctx, "DELETE FROM white_list WHERE id = ?", id)
	return err
}

func isWhiteListExists(ctx context.Context, db *sql.DB, channelID int64, openID string) (bool, error) {
	var one int
	err := db.QueryRowContext(ctx, "SELECT 1 FROM white_list WHERE channel_id = ? AND open_id = ? LIMIT 1", channelID, openID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// ---- forbid_list (backstage) ----

type dbForbidList struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int64
	ChannelID  int64
	OpenID     string
	UserID     int64
	UserName   string
}

type forbidListJSON struct {
	InsertTime *int64 `json:"insertTime"`
	UpdateTime *int64 `json:"updateTime"`
	ID         int64  `json:"id"`
	ChannelID  int64  `json:"channelId"`
	OpenID     string `json:"openId"`
	UserID     int64  `json:"userId"`
	UserName   string `json:"userName"`
}

func (f *dbForbidList) toJSON() forbidListJSON {
	return forbidListJSON{msPtr(f.InsertTime), msPtr(f.UpdateTime), f.ID, f.ChannelID, f.OpenID, f.UserID, f.UserName}
}

const forbidListCols = `insert_time, update_time, id, channel_id, COALESCE(open_id,''), user_id, COALESCE(user_name,'')`

func scanForbidList(sc interface{ Scan(dest ...any) error }) (*dbForbidList, error) {
	f := &dbForbidList{}
	var it, ut sql.NullTime
	if err := sc.Scan(&it, &ut, &f.ID, &f.ChannelID, &f.OpenID, &f.UserID, &f.UserName); err != nil {
		return nil, err
	}
	f.InsertTime, f.UpdateTime = timeVal(it), timeVal(ut)
	return f, nil
}

func queryForbidListsPage(ctx context.Context, db *sql.DB, channelID int64, openIDLike string, page, pageSize int) (int64, []*dbForbidList, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	where := " WHERE channel_id = ?"
	args := []any{channelID}
	if openIDLike != "" {
		where += " AND open_id LIKE ?"
		args = append(args, "%"+openIDLike+"%")
	}
	var count int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM forbid_list"+where, args...).Scan(&count); err != nil {
		return 0, nil, err
	}
	qargs := append(append([]any{}, args...), (page-1)*pageSize, pageSize)
	rows, err := db.QueryContext(ctx, "SELECT "+forbidListCols+" FROM forbid_list"+where+" ORDER BY id DESC LIMIT ?, ?", qargs...)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*dbForbidList, 0)
	for rows.Next() {
		f, err := scanForbidList(rows)
		if err != nil {
			return 0, nil, err
		}
		out = append(out, f)
	}
	return count, out, rows.Err()
}

func listForbidListsByChannel(ctx context.Context, db *sql.DB, channelID int64) ([]*dbForbidList, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+forbidListCols+" FROM forbid_list WHERE channel_id = ?", channelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbForbidList, 0)
	for rows.Next() {
		f, err := scanForbidList(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func getForbidListByID(ctx context.Context, db *sql.DB, id int64) (*dbForbidList, error) {
	f, err := scanForbidList(db.QueryRowContext(ctx, "SELECT "+forbidListCols+" FROM forbid_list WHERE id = ? LIMIT 1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return f, err
}

// insertForbidList: the backstage forbid_list table has a NOT NULL id without
// AUTO_INCREMENT, so the next id is allocated from MAX(id)+1.
func insertForbidList(ctx context.Context, db *sql.DB, f *dbForbidList) error {
	now := time.Now().Truncate(time.Second)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var maxID int64
	if err := tx.QueryRowContext(ctx, "SELECT COALESCE(MAX(id),0) FROM forbid_list").Scan(&maxID); err != nil {
		return err
	}
	f.ID = maxID + 1
	if _, err := tx.ExecContext(ctx, `INSERT INTO forbid_list (insert_time, update_time, id, channel_id, open_id, user_id, user_name) VALUES (?,?,?,?,?,?,?)`,
		now, now, f.ID, f.ChannelID, f.OpenID, f.UserID, f.UserName); err != nil {
		return err
	}
	f.InsertTime, f.UpdateTime = now, now
	return tx.Commit()
}

func deleteForbidListByID(ctx context.Context, db *sql.DB, id int64) error {
	_, err := db.ExecContext(ctx, "DELETE FROM forbid_list WHERE id = ?", id)
	return err
}

// ---- god_finger ----

type dbGodFinger struct {
	InsertTime  time.Time
	UpdateTime  time.Time
	ID          int64
	ChannelID   int64
	ChannelName string
	ServerUid   int32
	ServerID    int32
	ServerName  string
	PlayerID    int64
	OpenID      string
	Nick        string
	Remark      string
	Money       int64
	UserID      int64
	UserName    string
}

type godFingerJSON struct {
	InsertTime  *int64 `json:"insertTime"`
	UpdateTime  *int64 `json:"updateTime"`
	ID          int64  `json:"id"`
	ChannelID   int64  `json:"channelId"`
	ChannelName string `json:"channelName"`
	ServerUid   int32  `json:"serverUid"`
	ServerID    int32  `json:"serverId"`
	ServerName  string `json:"serverName"`
	PlayerID    int64  `json:"playerId"`
	OpenID      string `json:"openId"`
	Nick        string `json:"nick"`
	Remark      string `json:"remark"`
	Money       int64  `json:"money"`
	UserID      int64  `json:"userId"`
	UserName    string `json:"userName"`
}

func (g *dbGodFinger) toJSON() godFingerJSON {
	return godFingerJSON{msPtr(g.InsertTime), msPtr(g.UpdateTime), g.ID, g.ChannelID, g.ChannelName, g.ServerUid, g.ServerID, g.ServerName, g.PlayerID, g.OpenID, g.Nick, g.Remark, g.Money, g.UserID, g.UserName}
}

const godFingerCols = `insert_time, update_time, id, channel_id, COALESCE(channel_name,''), server_uid, server_id, COALESCE(server_name,''), player_id, COALESCE(open_id,''), COALESCE(nick,''), COALESCE(remark,''), money, user_id, COALESCE(user_name,'')`

func scanGodFinger(sc interface{ Scan(dest ...any) error }) (*dbGodFinger, error) {
	g := &dbGodFinger{}
	var it, ut sql.NullTime
	if err := sc.Scan(&it, &ut, &g.ID, &g.ChannelID, &g.ChannelName, &g.ServerUid, &g.ServerID, &g.ServerName, &g.PlayerID, &g.OpenID, &g.Nick, &g.Remark, &g.Money, &g.UserID, &g.UserName); err != nil {
		return nil, err
	}
	g.InsertTime, g.UpdateTime = timeVal(it), timeVal(ut)
	return g, nil
}

func queryGodFingersPage(ctx context.Context, db *sql.DB, channelID int64, openIDLike, nickLike string, page, pageSize int) (int64, []*dbGodFinger, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	where := " WHERE channel_id = ?"
	args := []any{channelID}
	if openIDLike != "" {
		where += " AND open_id LIKE ?"
		args = append(args, "%"+openIDLike+"%")
	}
	if nickLike != "" {
		where += " AND nick LIKE ?"
		args = append(args, "%"+nickLike+"%")
	}
	var count int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM god_finger"+where, args...).Scan(&count); err != nil {
		return 0, nil, err
	}
	qargs := append(append([]any{}, args...), (page-1)*pageSize, pageSize)
	rows, err := db.QueryContext(ctx, "SELECT "+godFingerCols+" FROM god_finger"+where+" ORDER BY id LIMIT ?, ?", qargs...)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*dbGodFinger, 0)
	for rows.Next() {
		g, err := scanGodFinger(rows)
		if err != nil {
			return 0, nil, err
		}
		out = append(out, g)
	}
	return count, out, rows.Err()
}

func getGodFingerByID(ctx context.Context, db *sql.DB, id int64) (*dbGodFinger, error) {
	g, err := scanGodFinger(db.QueryRowContext(ctx, "SELECT "+godFingerCols+" FROM god_finger WHERE id = ? LIMIT 1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return g, err
}

func insertGodFinger(ctx context.Context, db *sql.DB, g *dbGodFinger) error {
	now := time.Now().Truncate(time.Second)
	g.InsertTime, g.UpdateTime = now, now
	res, err := db.ExecContext(ctx, `INSERT INTO god_finger (insert_time, update_time, channel_id, channel_name, server_uid, server_id, server_name, player_id, open_id, nick, remark, money, user_id, user_name) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		now, now, g.ChannelID, g.ChannelName, g.ServerUid, g.ServerID, g.ServerName, g.PlayerID, g.OpenID, g.Nick, g.Remark, g.Money, g.UserID, g.UserName)
	if err != nil {
		return err
	}
	g.ID, _ = res.LastInsertId()
	return nil
}

func updateGodFinger(ctx context.Context, db *sql.DB, g *dbGodFinger) error {
	now := time.Now().Truncate(time.Second)
	g.UpdateTime = now
	_, err := db.ExecContext(ctx, `UPDATE god_finger SET update_time=?, remark=?, money=? WHERE id=?`, now, g.Remark, g.Money, g.ID)
	return err
}

func deleteGodFingerByID(ctx context.Context, db *sql.DB, id int64) error {
	_, err := db.ExecContext(ctx, "DELETE FROM god_finger WHERE id = ?", id)
	return err
}

func listAllGodFingers(ctx context.Context, db *sql.DB) ([]*dbGodFinger, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+godFingerCols+" FROM god_finger")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbGodFinger, 0)
	for rows.Next() {
		g, err := scanGodFinger(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// ---- system_counter ----

type dbSystemCounter struct {
	InsertTime    time.Time
	UpdateTime    time.Time
	ID            int64
	RemainTime    int64
	PayRemainTime int64
	LtvTime       int64
	GodFingerTime int64
}

// getOrCreateSystemCounter ports SystemCounterService.instance(): row id=1,
// created with remain_time=now when missing (cached per process in Java; read
// from DB here so the scheduler stays authoritative).
func getOrCreateSystemCounter(ctx context.Context, db *sql.DB) (*dbSystemCounter, error) {
	row := &dbSystemCounter{}
	var it, ut sql.NullTime
	err := db.QueryRowContext(ctx, `SELECT insert_time, update_time, id, COALESCE(remain_time,0), COALESCE(pay_remain_time,0), COALESCE(ltv_time,0), COALESCE(god_finger_time,0) FROM system_counter WHERE id = 1 LIMIT 1`).
		Scan(&it, &ut, &row.ID, &row.RemainTime, &row.PayRemainTime, &row.LtvTime, &row.GodFingerTime)
	if errors.Is(err, sql.ErrNoRows) {
		now := time.Now()
		row = &dbSystemCounter{InsertTime: now.Truncate(time.Second), UpdateTime: now.Truncate(time.Second), ID: 1, RemainTime: now.UnixMilli()}
		_, err := db.ExecContext(ctx, `INSERT INTO system_counter (insert_time, update_time, id, remain_time, pay_remain_time, ltv_time, god_finger_time) VALUES (?,?,?,?,?,?,?)`,
			row.InsertTime, row.UpdateTime, row.ID, row.RemainTime, row.PayRemainTime, row.LtvTime, row.GodFingerTime)
		return row, err
	}
	if err != nil {
		return nil, err
	}
	row.InsertTime, row.UpdateTime = timeVal(it), timeVal(ut)
	return row, nil
}

func updateSystemCounter(ctx context.Context, db *sql.DB, row *dbSystemCounter) error {
	now := time.Now().Truncate(time.Second)
	row.UpdateTime = now
	_, err := db.ExecContext(ctx, `UPDATE system_counter SET update_time=?, remain_time=?, pay_remain_time=?, ltv_time=?, god_finger_time=? WHERE id=?`,
		now, row.RemainTime, row.PayRemainTime, row.LtvTime, row.GodFingerTime, row.ID)
	return err
}

// ---- player helpers ----

func listClientVersionsByChannel(ctx context.Context, db *sql.DB, channelID int64) ([]*dbClientVersion, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+clientVersionCols+" FROM client_version WHERE channel_id = ? ORDER BY id", channelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbClientVersion, 0)
	for rows.Next() {
		v, err := scanClientVersion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// isOldPlayer ports PlayerService.isOld: any backstage player with the same
// open_id on a smaller server_id.
func isOldPlayer(ctx context.Context, db *sql.DB, openID string, serverID int32) (bool, error) {
	var one int
	err := db.QueryRowContext(ctx, "SELECT 1 FROM player WHERE open_id = ? AND server_id < ? LIMIT 1", openID, serverID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func queryBackstagePlayersPage(ctx context.Context, db *sql.DB, channelID, playerID int64, name, openIDLike string, page, pageSize int) (int64, []*Player, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	where := " WHERE channel_id = ?"
	args := []any{channelID}
	if playerID > 0 {
		where += " AND id = ?"
		args = append(args, playerID)
	}
	if name != "" {
		where += " AND nick LIKE ?"
		args = append(args, "%"+name+"%")
	}
	if openIDLike != "" {
		where += " AND open_id LIKE ?"
		args = append(args, "%"+openIDLike+"%")
	}
	var count int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM player"+where, args...).Scan(&count); err != nil {
		return 0, nil, err
	}
	qargs := append(append([]any{}, args...), (page-1)*pageSize, pageSize)
	rows, err := db.QueryContext(ctx, `SELECT id, platform_id, channel_id, COALESCE(open_id,''), server_id, COALESCE(nick,''), COALESCE(head,''), sex, level,
		gold, diamond, fighting, recharge, COALESCE(online,'false'), daily_online, born_time, last_login_time
		FROM player`+where+" ORDER BY id DESC LIMIT ?, ?", qargs...)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*Player, 0)
	for rows.Next() {
		p := &Player{}
		var online string
		var born, lastLogin sql.NullTime
		if err := rows.Scan(&p.ID, &p.PlatformID, &p.ChannelID, &p.OpenID, &p.ServerID, &p.Nick, &p.Head, &p.Sex, &p.Level,
			&p.Gold, &p.Diamond, &p.Fighting, &p.Recharge, &online, &p.DailyOnline, &born, &lastLogin); err != nil {
			return 0, nil, err
		}
		p.Online = parseBoolStr(online)
		p.BornTime = timeVal(born)
		p.LastLoginTime = timeVal(lastLogin)
		out = append(out, p)
	}
	return count, out, rows.Err()
}
