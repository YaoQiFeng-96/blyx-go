package backstage

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"
)

// ---- recharge_callback ----

type dbRechargeCallback struct {
	InsertTime     time.Time
	UpdateTime     time.Time
	ID             int64
	PlatformID     int64
	ChannelID      int64
	ServerID       int32
	PlayerID       int64
	Nick           string
	OpenID         string
	Level          int32
	SdkOrderID     string
	GameOrderID    string
	Money          int64
	ProductID      int32
	ProductName    string
	Give           int32
	Remark         string
	RemarkIdx      int32
	Test           int32
	AllCheck       bool
	Sign           string
	LocalSign      string
	ExtraSign      string
	LocalExtraSign string
	RemoteIP       string
	CallbackData   string
	GameResponse   string
}

type rechargeCallbackJSON struct {
	InsertTime     *int64 `json:"insertTime"`
	UpdateTime     *int64 `json:"updateTime"`
	ID             int64  `json:"id"`
	PlatformID     int64  `json:"platformId"`
	ChannelID      int64  `json:"channelId"`
	ServerID       int32  `json:"serverId"`
	PlayerID       int64  `json:"playerId"`
	Nick           string `json:"nick"`
	OpenID         string `json:"openId"`
	Level          int32  `json:"level"`
	SdkOrderID     string `json:"sdkOrderId"`
	GameOrderID    string `json:"gameOrderId"`
	Money          int64  `json:"money"`
	ProductID      int32  `json:"productId"`
	ProductName    string `json:"productName"`
	Give           int32  `json:"give"`
	Remark         string `json:"remark"`
	RemarkIdx      int32  `json:"remarkIdx"`
	Test           int32  `json:"test"`
	AllCheck       bool   `json:"allCheck"`
	Sign           string `json:"sign"`
	LocalSign      string `json:"localSign"`
	ExtraSign      string `json:"extraSign"`
	LocalExtraSign string `json:"localExtraSign"`
	RemoteIP       string `json:"remoteIp"`
	CallbackData   string `json:"callbackData"`
	GameResponse   string `json:"gameResponse"`
}

func (c *dbRechargeCallback) toJSON() rechargeCallbackJSON {
	return rechargeCallbackJSON{
		InsertTime: msPtr(c.InsertTime), UpdateTime: msPtr(c.UpdateTime), ID: c.ID,
		PlatformID: c.PlatformID, ChannelID: c.ChannelID, ServerID: c.ServerID, PlayerID: c.PlayerID,
		Nick: c.Nick, OpenID: c.OpenID, Level: c.Level, SdkOrderID: c.SdkOrderID, GameOrderID: c.GameOrderID,
		Money: c.Money, ProductID: c.ProductID, ProductName: c.ProductName, Give: c.Give,
		Remark: c.Remark, RemarkIdx: c.RemarkIdx, Test: c.Test, AllCheck: c.AllCheck,
		Sign: c.Sign, LocalSign: c.LocalSign, ExtraSign: c.ExtraSign, LocalExtraSign: c.LocalExtraSign,
		RemoteIP: c.RemoteIP, CallbackData: c.CallbackData, GameResponse: c.GameResponse,
	}
}

const rechargeCallbackCols = "insert_time, update_time, id, platform_id, channel_id, server_id, player_id, COALESCE(nick,''), COALESCE(open_id,''), " +
	"level, COALESCE(sdk_order_id,''), COALESCE(game_order_id,''), money, product_id, COALESCE(product_name,''), give, " +
	"COALESCE(remark,''), remark_idx, `test`, COALESCE(all_check,'false'), COALESCE(sign,''), COALESCE(local_sign,''), " +
	"COALESCE(extra_sign,''), COALESCE(local_extra_sign,''), COALESCE(remote_ip,''), COALESCE(callback_data,''), COALESCE(game_response,'')"

func scanRechargeCallback(sc interface{ Scan(dest ...any) error }) (*dbRechargeCallback, error) {
	c := &dbRechargeCallback{}
	var it, ut sql.NullTime
	var allCheck string
	if err := sc.Scan(&it, &ut, &c.ID, &c.PlatformID, &c.ChannelID, &c.ServerID, &c.PlayerID, &c.Nick, &c.OpenID,
		&c.Level, &c.SdkOrderID, &c.GameOrderID, &c.Money, &c.ProductID, &c.ProductName, &c.Give,
		&c.Remark, &c.RemarkIdx, &c.Test, &allCheck, &c.Sign, &c.LocalSign,
		&c.ExtraSign, &c.LocalExtraSign, &c.RemoteIP, &c.CallbackData, &c.GameResponse); err != nil {
		return nil, err
	}
	c.InsertTime, c.UpdateTime = timeVal(it), timeVal(ut)
	c.AllCheck = scanBool(allCheck)
	return c, nil
}

type rechargeCallbackFilter struct {
	ChannelID   int64
	PlayerID    int64
	Nick        string
	OpenID      string
	SdkOrderID  string
	StartSecond int64
	EndSecond   int64
	Status      int32
	Page        int
	Limit       int
}

func queryRechargeCallbacksPage(ctx context.Context, db *sql.DB, f rechargeCallbackFilter) (int64, []*dbRechargeCallback, error) {
	page, pageSize := f.Page, f.Limit
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	where := " WHERE channel_id = ?"
	args := []any{f.ChannelID}
	if f.PlayerID > 0 {
		where += " AND player_id = ?"
		args = append(args, f.PlayerID)
	}
	if f.Nick != "" {
		where += " AND nick LIKE ?"
		args = append(args, "%"+f.Nick+"%")
	}
	if f.OpenID != "" {
		where += " AND open_id LIKE ?"
		args = append(args, "%"+f.OpenID+"%")
	}
	if f.SdkOrderID != "" {
		where += " AND sdk_order_id LIKE ?"
		args = append(args, "%"+f.SdkOrderID+"%")
	}
	startMs := f.StartSecond * 1000
	if startMs > 0 {
		where += " AND insert_time >= ?"
		args = append(args, formatMs(startMs, "20060102"))
	}
	endMs := f.EndSecond * 1000
	if endMs > 0 {
		endMs += millisPerDay
		where += " AND insert_time <= ?"
		args = append(args, formatMs(endMs, "20060102"))
	}
	if f.Status >= 0 {
		where += " AND give = ?"
		args = append(args, f.Status)
	}
	var count int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM recharge_callback"+where, args...).Scan(&count); err != nil {
		return 0, nil, err
	}
	qargs := append(append([]any{}, args...), (page-1)*pageSize, pageSize)
	rows, err := db.QueryContext(ctx, "SELECT "+rechargeCallbackCols+" FROM recharge_callback"+where+" ORDER BY id DESC LIMIT ?, ?", qargs...)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*dbRechargeCallback, 0)
	for rows.Next() {
		c, err := scanRechargeCallback(rows)
		if err != nil {
			return 0, nil, err
		}
		out = append(out, c)
	}
	return count, out, rows.Err()
}

func getRechargeCallbackByID(ctx context.Context, db *sql.DB, id int64) (*dbRechargeCallback, error) {
	c, err := scanRechargeCallback(db.QueryRowContext(ctx, "SELECT "+rechargeCallbackCols+" FROM recharge_callback WHERE id = ? LIMIT 1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return c, err
}

func updateRechargeCallback(ctx context.Context, db *sql.DB, c *dbRechargeCallback) error {
	now := time.Now().Truncate(time.Second)
	c.UpdateTime = now
	_, err := db.ExecContext(ctx, "UPDATE recharge_callback SET update_time=?, give=?, remark=?, remark_idx=?, game_response=? WHERE id=?",
		now, c.Give, c.Remark, c.RemarkIdx, c.GameResponse, c.ID)
	return err
}

func insertRechargeToday(ctx context.Context, db *sql.DB, channelID, playerID, money int64, productID int32, productName string) error {
	now := time.Now().Truncate(time.Second)
	_, err := db.ExecContext(ctx, "INSERT INTO recharge_today (insert_time, update_time, channel_id, player_id, money, product_id, product_name) VALUES (?,?,?,?,?,?,?)",
		now, now, channelID, playerID, money, productID, productName)
	return err
}

func insertRechargeProductCount(ctx context.Context, db *sql.DB, channelID int64, productID int32, productName string, playerID, payMoney, callbackID int64, serverUID int32) error {
	now := time.Now().Truncate(time.Second)
	_, err := db.ExecContext(ctx, "INSERT INTO recharge_product_count (insert_time, update_time, channel_id, product_id, product_name, player_id, pay_money, callback_id, server_uid) VALUES (?,?,?,?,?,?,?,?,?)",
		now, now, channelID, productID, productName, playerID, payMoney, callbackID, serverUID)
	return err
}

// ---- recharge_virtual ----

type dbRechargeVirtual struct {
	InsertTime  time.Time
	UpdateTime  time.Time
	ID          int64
	ChannelID   int64
	ServerUID   int64
	ServerID    int32
	ServerName  string
	PlayerID    int64
	Nick        string
	OpenID      string
	ProductID   int32
	ProductName string
	Money       int64
	UserID      int64
	UserName    string
	Status      int32
	Remark      string
}

type rechargeVirtualJSON struct {
	InsertTime  *int64 `json:"insertTime"`
	UpdateTime  *int64 `json:"updateTime"`
	ID          int64  `json:"id"`
	ChannelID   int64  `json:"channelId"`
	ServerUID   int64  `json:"serverUid"`
	ServerID    int32  `json:"serverId"`
	ServerName  string `json:"serverName"`
	PlayerID    int64  `json:"playerId"`
	Nick        string `json:"nick"`
	OpenID      string `json:"openId"`
	ProductID   int32  `json:"productId"`
	ProductName string `json:"productName"`
	Money       int64  `json:"money"`
	UserID      int64  `json:"userId"`
	UserName    string `json:"userName"`
	Status      int32  `json:"status"`
	Remark      string `json:"remark"`
}

func (v *dbRechargeVirtual) toJSON() rechargeVirtualJSON {
	return rechargeVirtualJSON{
		InsertTime: msPtr(v.InsertTime), UpdateTime: msPtr(v.UpdateTime), ID: v.ID,
		ChannelID: v.ChannelID, ServerUID: v.ServerUID, ServerID: v.ServerID, ServerName: v.ServerName,
		PlayerID: v.PlayerID, Nick: v.Nick, OpenID: v.OpenID, ProductID: v.ProductID, ProductName: v.ProductName,
		Money: v.Money, UserID: v.UserID, UserName: v.UserName, Status: v.Status, Remark: v.Remark,
	}
}

const rechargeVirtualCols = "insert_time, update_time, id, channel_id, server_uid, server_id, COALESCE(server_name,''), player_id, " +
	"COALESCE(nick,''), COALESCE(open_id,''), product_id, COALESCE(product_name,''), money, user_id, COALESCE(user_name,''), status, COALESCE(remark,'')"

func scanRechargeVirtual(sc interface{ Scan(dest ...any) error }) (*dbRechargeVirtual, error) {
	v := &dbRechargeVirtual{}
	var it, ut sql.NullTime
	if err := sc.Scan(&it, &ut, &v.ID, &v.ChannelID, &v.ServerUID, &v.ServerID, &v.ServerName, &v.PlayerID,
		&v.Nick, &v.OpenID, &v.ProductID, &v.ProductName, &v.Money, &v.UserID, &v.UserName, &v.Status, &v.Remark); err != nil {
		return nil, err
	}
	v.InsertTime, v.UpdateTime = timeVal(it), timeVal(ut)
	return v, nil
}

func queryRechargeVirtualsPage(ctx context.Context, db *sql.DB, openID string, playerID int64, nick string, page, pageSize int) (int64, []*dbRechargeVirtual, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	where := " WHERE 1=1"
	args := make([]any, 0)
	if openID != "" {
		where += " AND open_id LIKE ?"
		args = append(args, "%"+openID+"%")
	}
	if playerID > 0 {
		where += " AND player_id = ?"
		args = append(args, playerID)
	}
	if nick != "" {
		where += " AND nick LIKE ?"
		args = append(args, "%"+nick+"%")
	}
	var count int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM recharge_virtual"+where, args...).Scan(&count); err != nil {
		return 0, nil, err
	}
	qargs := append(append([]any{}, args...), (page-1)*pageSize, pageSize)
	rows, err := db.QueryContext(ctx, "SELECT "+rechargeVirtualCols+" FROM recharge_virtual"+where+" ORDER BY id DESC LIMIT ?, ?", qargs...)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*dbRechargeVirtual, 0)
	for rows.Next() {
		v, err := scanRechargeVirtual(rows)
		if err != nil {
			return 0, nil, err
		}
		out = append(out, v)
	}
	return count, out, rows.Err()
}

func insertRechargeVirtual(ctx context.Context, db *sql.DB, v *dbRechargeVirtual) error {
	now := time.Now().Truncate(time.Second)
	v.InsertTime, v.UpdateTime = now, now
	res, err := db.ExecContext(ctx, `INSERT INTO recharge_virtual (insert_time, update_time, channel_id, server_uid, server_id, server_name, player_id, nick, open_id, product_id, product_name, money, user_id, user_name, status, remark)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		now, now, v.ChannelID, v.ServerUID, v.ServerID, v.ServerName, v.PlayerID, v.Nick, v.OpenID, v.ProductID, v.ProductName, v.Money, v.UserID, v.UserName, v.Status, v.Remark)
	if err != nil {
		return err
	}
	v.ID, _ = res.LastInsertId()
	return nil
}

func updateRechargeVirtualStatus(ctx context.Context, db *sql.DB, id int64, status int32) error {
	now := time.Now().Truncate(time.Second)
	_, err := db.ExecContext(ctx, "UPDATE recharge_virtual SET update_time=?, status=? WHERE id=?", now, status, id)
	return err
}

// ---- recharge_product_count ----

type rechargeProductCountVoJSON struct {
	ProductID   int32  `json:"productId"`
	ProductName string `json:"productName"`
	PlayerCount int32  `json:"playerCount"`
	BuyCount    int32  `json:"buyCount"`
	TotalPay    int64  `json:"totalPay"`
	Rate        int32  `json:"rate"`
}

func queryRechargeProductCounts(ctx context.Context, db *sql.DB, channelID int64, startStr, endStr string) ([]*rechargeProductCountVoJSON, error) {
	rows, err := db.QueryContext(ctx, `SELECT product_id, count(distinct player_id), count(1), COALESCE(sum(pay_money),0)
		FROM recharge_product_count WHERE channel_id = ? AND insert_time >= ? AND insert_time <= ? GROUP BY product_id`,
		channelID, startStr, endStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*rechargeProductCountVoJSON, 0)
	for rows.Next() {
		vo := &rechargeProductCountVoJSON{}
		var pc, bc int64
		if err := rows.Scan(&vo.ProductID, &pc, &bc, &vo.TotalPay); err != nil {
			return nil, err
		}
		vo.PlayerCount, vo.BuyCount = int32(pc), int32(bc)
		out = append(out, vo)
	}
	return out, rows.Err()
}

func queryRechargeProductCfgNames(ctx context.Context, db *sql.DB) (map[int32]string, error) {
	rows, err := db.QueryContext(ctx, "SELECT id, COALESCE(name,'') FROM recharge_product_cfg")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int32]string)
	for rows.Next() {
		var id int32
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[id] = name
	}
	return out, rows.Err()
}

// ---- recharge_one_date ----

type dbRechargeOneDate struct {
	InsertTime       time.Time
	UpdateTime       time.Time
	ID               int64
	ChannelID        int64
	ChannelName      string
	ServerUID        int64
	ServerID         int32
	ServerName       string
	PlayerID         int64
	Nick             string
	DateStr          string
	TotalPay         int64
	LastRechargeTime time.Time
}

type rechargeRankVoJSON struct {
	ChannelID        int64  `json:"channelId"`
	ChannelName      string `json:"channelName"`
	ServerUID        int64  `json:"serverUid"`
	ServerID         int32  `json:"serverId"`
	ServerName       string `json:"serverName"`
	PlayerID         int64  `json:"playerId"`
	Nick             string `json:"nick"`
	Level            int32  `json:"level"`
	Fighting         int64  `json:"fighting"`
	Diamond          int64  `json:"diamond"`
	Gold             int64  `json:"gold"`
	Money            int64  `json:"money"`
	LastLoginTime    *int64 `json:"lastLoginTime"`
	BornTime         *int64 `json:"bornTime"`
	LastRechargeTime *int64 `json:"lastRechargeTime"`
}

type rechargeRankRow struct {
	PlayerID         int64
	Money            int64
	LastRechargeTime time.Time
}

func queryRechargeRank(ctx context.Context, db *sql.DB, channelID int64, startStr, endStr string, serverUids []int32, limit int) ([]*rechargeRankRow, error) {
	if limit <= 0 {
		limit = 50
	}
	where := " WHERE channel_id = ? AND date_str >= ? AND date_str <= ?"
	args := []any{channelID, startStr, endStr}
	if len(serverUids) > 0 {
		parts := make([]string, 0, len(serverUids))
		for _, uid := range serverUids {
			parts = append(parts, strconv.Itoa(int(uid)))
		}
		where += " AND FIND_IN_SET(server_uid, ?)"
		args = append(args, strings.Join(parts, ","))
	}
	args = append(args, 0, limit)
	rows, err := db.QueryContext(ctx, "SELECT player_id, sum(total_pay) AS money, max(last_recharge_time) AS last_recharge_time FROM recharge_one_date"+where+" GROUP BY player_id ORDER BY money DESC LIMIT ?, ?", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*rechargeRankRow, 0)
	for rows.Next() {
		r := &rechargeRankRow{}
		var lrt sql.NullTime
		if err := rows.Scan(&r.PlayerID, &r.Money, &lrt); err != nil {
			return nil, err
		}
		r.LastRechargeTime = timeVal(lrt)
		out = append(out, r)
	}
	return out, rows.Err()
}

// ---- recharge_today ----

type dbRechargeToday struct {
	InsertTime  time.Time
	UpdateTime  time.Time
	ID          int64
	ChannelID   int64
	PlayerID    int64
	Money       int64
	ProductID   int32
	ProductName string
}

func queryRechargeTodayAll(ctx context.Context, db *sql.DB) ([]*dbRechargeToday, error) {
	rows, err := db.QueryContext(ctx, "SELECT insert_time, update_time, id, channel_id, player_id, money, product_id, COALESCE(product_name,'') FROM recharge_today")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbRechargeToday, 0)
	for rows.Next() {
		r := &dbRechargeToday{}
		var it, ut sql.NullTime
		if err := rows.Scan(&it, &ut, &r.ID, &r.ChannelID, &r.PlayerID, &r.Money, &r.ProductID, &r.ProductName); err != nil {
			return nil, err
		}
		r.InsertTime, r.UpdateTime = timeVal(it), timeVal(ut)
		out = append(out, r)
	}
	return out, rows.Err()
}

const rechargeOneDateCols = "insert_time, update_time, id, channel_id, COALESCE(channel_name,''), server_uid, server_id, COALESCE(server_name,''), player_id, COALESCE(nick,''), COALESCE(date_str,''), total_pay, last_recharge_time"

func scanRechargeOneDate(sc interface{ Scan(dest ...any) error }) (*dbRechargeOneDate, error) {
	r := &dbRechargeOneDate{}
	var it, ut, lrt sql.NullTime
	if err := sc.Scan(&it, &ut, &r.ID, &r.ChannelID, &r.ChannelName, &r.ServerUID, &r.ServerID, &r.ServerName, &r.PlayerID, &r.Nick, &r.DateStr, &r.TotalPay, &lrt); err != nil {
		return nil, err
	}
	r.InsertTime, r.UpdateTime, r.LastRechargeTime = timeVal(it), timeVal(ut), timeVal(lrt)
	return r, nil
}

func upsertRechargeOneDate(ctx context.Context, db *sql.DB, r *dbRechargeOneDate) error {
	now := time.Now().Truncate(time.Second)
	if r.InsertTime.IsZero() {
		r.InsertTime = now
	}
	_, err := db.ExecContext(ctx, `INSERT INTO recharge_one_date (insert_time, update_time, channel_id, channel_name, server_uid, server_id, server_name, player_id, nick, date_str, total_pay, last_recharge_time)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)
		ON DUPLICATE KEY UPDATE update_time=VALUES(update_time), total_pay=VALUES(total_pay), last_recharge_time=VALUES(last_recharge_time)`,
		r.InsertTime, now, r.ChannelID, r.ChannelName, r.ServerUID, r.ServerID, r.ServerName, r.PlayerID, r.Nick, r.DateStr, r.TotalPay, nullTime(r.LastRechargeTime))
	return err
}

type rechargeTodayPlayerCount struct {
	PlayerID     int64
	Money        int64
	RechargeTime time.Time
}

// updateRechargeOneDate ports RechargeOneDateService.updateInOneDate.
func updateRechargeOneDate(ctx context.Context, db *sql.DB, channelID int64, dateStr string, list []*dbRechargeToday) error {
	playerCounts := make(map[int64]*rechargeTodayPlayerCount)
	for _, row := range list {
		pc, ok := playerCounts[row.PlayerID]
		if !ok {
			pc = &rechargeTodayPlayerCount{PlayerID: row.PlayerID}
			playerCounts[row.PlayerID] = pc
		}
		pc.Money += row.Money
		if pc.RechargeTime.IsZero() || row.InsertTime.After(pc.RechargeTime) {
			pc.RechargeTime = row.InsertTime
		}
	}
	ids := make([]string, 0, len(playerCounts))
	for id := range playerCounts {
		ids = append(ids, strconv.FormatInt(id, 10))
	}
	rows, err := db.QueryContext(ctx, "SELECT "+rechargeOneDateCols+" FROM recharge_one_date WHERE channel_id = ? AND date_str = ? AND FIND_IN_SET(player_id, ?)",
		channelID, dateStr, strings.Join(ids, ","))
	if err != nil {
		return err
	}
	oneDateMap := make(map[int64]*dbRechargeOneDate)
	for rows.Next() {
		r, err := scanRechargeOneDate(rows)
		if err != nil {
			rows.Close()
			return err
		}
		oneDateMap[r.PlayerID] = r
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	for id, pc := range playerCounts {
		r, ok := oneDateMap[id]
		if !ok {
			r = &dbRechargeOneDate{PlayerID: pc.PlayerID, ChannelID: channelID, DateStr: dateStr}
			oneDateMap[id] = r
		}
		player, err := getBackstagePlayerByID(ctx, db, pc.PlayerID)
		if err != nil {
			return err
		}
		if player != nil {
			r.Nick = player.Nick
			rel, err := getChannelServer(ctx, db, channelID, player.ServerID)
			if err != nil {
				return err
			}
			if rel != nil {
				r.ServerUID = int64(rel.ServerUID)
				r.ServerID = rel.ServerID
				r.ServerName = rel.ServerName
			}
		}
		r.TotalPay += pc.Money
		r.LastRechargeTime = pc.RechargeTime
	}
	for _, r := range oneDateMap {
		if err := upsertRechargeOneDate(ctx, db, r); err != nil {
			return err
		}
	}
	return nil
}
