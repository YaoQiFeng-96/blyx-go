package backstage

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---- gift_code_cfg ----

type dbGiftCodeCfg struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int32
	Name       string
}

type giftCodeCfgJSON struct {
	InsertTime *int64 `json:"insertTime"`
	UpdateTime *int64 `json:"updateTime"`
	ID         int32  `json:"id"`
	Name       string `json:"name"`
}

func (g *dbGiftCodeCfg) toJSON() giftCodeCfgJSON {
	return giftCodeCfgJSON{msPtr(g.InsertTime), msPtr(g.UpdateTime), g.ID, g.Name}
}

func getGiftCodeCfgByID(ctx context.Context, db *sql.DB, id int32) (*dbGiftCodeCfg, error) {
	row := &dbGiftCodeCfg{}
	var it, ut sql.NullTime
	err := db.QueryRowContext(ctx, "SELECT insert_time, update_time, id, COALESCE(name,'') FROM gift_code_cfg WHERE id = ? LIMIT 1", id).
		Scan(&it, &ut, &row.ID, &row.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row.InsertTime, row.UpdateTime = timeVal(it), timeVal(ut)
	return row, nil
}

func queryGiftCodeCfgs(ctx context.Context, db *sql.DB, page, limit int) (int64, []*dbGiftCodeCfg, error) {
	var count int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(1) FROM gift_code_cfg").Scan(&count); err != nil {
		return 0, nil, err
	}
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 50
	}
	offset := (page - 1) * limit
	rows, err := db.QueryContext(ctx, "SELECT insert_time, update_time, id, COALESCE(name,'') FROM gift_code_cfg ORDER BY id LIMIT ?, ?", offset, limit)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*dbGiftCodeCfg, 0)
	for rows.Next() {
		row := &dbGiftCodeCfg{}
		var it, ut sql.NullTime
		if err := rows.Scan(&it, &ut, &row.ID, &row.Name); err != nil {
			return 0, nil, err
		}
		row.InsertTime, row.UpdateTime = timeVal(it), timeVal(ut)
		out = append(out, row)
	}
	return count, out, rows.Err()
}

func listAllGiftCodeCfgs(ctx context.Context, db *sql.DB) ([]*dbGiftCodeCfg, error) {
	rows, err := db.QueryContext(ctx, "SELECT insert_time, update_time, id, COALESCE(name,'') FROM gift_code_cfg ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbGiftCodeCfg, 0)
	for rows.Next() {
		row := &dbGiftCodeCfg{}
		var it, ut sql.NullTime
		if err := rows.Scan(&it, &ut, &row.ID, &row.Name); err != nil {
			return nil, err
		}
		row.InsertTime, row.UpdateTime = timeVal(it), timeVal(ut)
		out = append(out, row)
	}
	return out, rows.Err()
}

func replaceGiftCodeCfgs(ctx context.Context, db *sql.DB, list []*dbGiftCodeCfg) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, "DELETE FROM gift_code_cfg"); err != nil {
		return err
	}
	now := time.Now().Truncate(time.Second)
	for _, r := range list {
		if _, err := tx.ExecContext(ctx, "INSERT INTO gift_code_cfg (insert_time, update_time, id, name) VALUES (?,?,?,?)", now, now, r.ID, r.Name); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- gift_code ----

type dbGiftCode struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int64
	Code       string
	ChannelID  int64
	Type       int32
	ConfigID   int32
	ConfigName string
	UserID     int64
	UserName   string
	PlayerID   int64
	PlayerName string
}

type giftCodeJSON struct {
	InsertTime *int64 `json:"insertTime"`
	UpdateTime *int64 `json:"updateTime"`
	ID         int64  `json:"id"`
	Code       string `json:"code"`
	ChannelID  int64  `json:"channelId"`
	Type       int32  `json:"type"`
	ConfigID   int32  `json:"configId"`
	ConfigName string `json:"configName"`
	UserID     int64  `json:"userId"`
	UserName   string `json:"userName"`
	PlayerID   int64  `json:"playerId"`
	PlayerName string `json:"playerName"`
}

func (g *dbGiftCode) toJSON() giftCodeJSON {
	return giftCodeJSON{msPtr(g.InsertTime), msPtr(g.UpdateTime), g.ID, g.Code, g.ChannelID, g.Type, g.ConfigID, g.ConfigName, g.UserID, g.UserName, g.PlayerID, g.PlayerName}
}

const giftCodeCols = "insert_time, update_time, id, COALESCE(code,''), channel_id, `type`, config_id, COALESCE(config_name,''), user_id, COALESCE(user_name,''), player_id, COALESCE(player_name,'')"

func scanGiftCode(sc interface{ Scan(...any) error }) (*dbGiftCode, error) {
	row := &dbGiftCode{}
	var it, ut sql.NullTime
	if err := sc.Scan(&it, &ut, &row.ID, &row.Code, &row.ChannelID, &row.Type, &row.ConfigID, &row.ConfigName, &row.UserID, &row.UserName, &row.PlayerID, &row.PlayerName); err != nil {
		return nil, err
	}
	row.InsertTime, row.UpdateTime = timeVal(it), timeVal(ut)
	return row, nil
}

type giftCodeFilter struct {
	ConfigID   int32
	Code       string
	PlayerID   int64
	PlayerName string
	Page       int
	Limit      int
}

func queryGiftCodes(ctx context.Context, db *sql.DB, f giftCodeFilter) (int64, []*dbGiftCode, error) {
	where := "WHERE 1=1"
	args := make([]any, 0)
	if f.ConfigID != 0 {
		where += " AND config_id = ?"
		args = append(args, f.ConfigID)
	}
	if f.Code != "" {
		where += " AND code = ?"
		args = append(args, f.Code)
	}
	if f.PlayerID != 0 {
		where += " AND player_id = ?"
		args = append(args, f.PlayerID)
	}
	if f.PlayerName != "" {
		where += " AND player_name LIKE ?"
		args = append(args, "%"+f.PlayerName+"%")
	}
	var count int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(1) FROM gift_code "+where, args...).Scan(&count); err != nil {
		return 0, nil, err
	}
	page, limit := f.Page, f.Limit
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 50
	}
	qargs := append(append([]any{}, args...), (page-1)*limit, limit)
	rows, err := db.QueryContext(ctx, "SELECT "+giftCodeCols+" FROM gift_code "+where+" ORDER BY id LIMIT ?, ?", qargs...)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*dbGiftCode, 0)
	for rows.Next() {
		row, err := scanGiftCode(rows)
		if err != nil {
			return 0, nil, err
		}
		out = append(out, row)
	}
	return count, out, rows.Err()
}

func insertGiftCode(ctx context.Context, db *sql.DB, r *dbGiftCode) error {
	now := time.Now().Truncate(time.Second)
	res, err := db.ExecContext(ctx, "INSERT INTO gift_code (insert_time, update_time, code, channel_id, `type`, config_id, config_name, user_id, user_name, player_id, player_name) VALUES (?,?,?,?,?,?,?,?,?,?,?)",
		now, now, r.Code, r.ChannelID, r.Type, r.ConfigID, r.ConfigName, r.UserID, r.UserName, r.PlayerID, r.PlayerName)
	if err != nil {
		return err
	}
	r.ID, _ = res.LastInsertId()
	r.InsertTime, r.UpdateTime = now, now
	return nil
}

func insertGiftCodesBatch(ctx context.Context, db *sql.DB, list []*dbGiftCode) error {
	if len(list) == 0 {
		return nil
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().Truncate(time.Second)
	for _, r := range list {
		if _, err := tx.ExecContext(ctx, "INSERT INTO gift_code (insert_time, update_time, code, channel_id, `type`, config_id, config_name, user_id, user_name, player_id, player_name) VALUES (?,?,?,?,?,?,?,?,?,?,?)",
			now, now, r.Code, r.ChannelID, r.Type, r.ConfigID, r.ConfigName, r.UserID, r.UserName, r.PlayerID, r.PlayerName); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func getGiftCodeByChannelCode(ctx context.Context, db *sql.DB, channelID int64, code string) (*dbGiftCode, error) {
	row, err := scanGiftCode(db.QueryRowContext(ctx, "SELECT "+giftCodeCols+" FROM gift_code WHERE channel_id = ? AND code = ? LIMIT 1", channelID, code))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return row, err
}

func giftCodeUsedByPlayer(ctx context.Context, db *sql.DB, channelID int64, configID int32, playerID int64) (bool, error) {
	var one int
	err := db.QueryRowContext(ctx, "SELECT 1 FROM gift_code WHERE channel_id = ? AND config_id = ? AND player_id = ? LIMIT 1", channelID, configID, playerID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func updateGiftCodeUnuse(ctx context.Context, db *sql.DB, id, playerID int64, playerName string) error {
	now := time.Now().Truncate(time.Second)
	_, err := db.ExecContext(ctx, "UPDATE gift_code SET player_id = ?, player_name = ?, update_time = ? WHERE id = ? AND player_id = 0", playerID, playerName, now, id)
	return err
}

// ---- gift_code_share_log ----

type dbGiftCodeShareLog struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int64
	Code       string
	PlayerID   int64
	PlayerName string
}

type giftCodeShareLogJSON struct {
	InsertTime *int64 `json:"insertTime"`
	UpdateTime *int64 `json:"updateTime"`
	ID         int64  `json:"id"`
	Code       string `json:"code"`
	PlayerID   int64  `json:"playerId"`
	PlayerName string `json:"playerName"`
}

func (g *dbGiftCodeShareLog) toJSON() giftCodeShareLogJSON {
	return giftCodeShareLogJSON{msPtr(g.InsertTime), msPtr(g.UpdateTime), g.ID, g.Code, g.PlayerID, g.PlayerName}
}

type giftCodeShareLogFilter struct {
	Code       string
	PlayerID   int64
	PlayerName string
	Page       int
	Limit      int
}

func queryGiftCodeShareLogs(ctx context.Context, db *sql.DB, f giftCodeShareLogFilter) (int64, []*dbGiftCodeShareLog, error) {
	where := "WHERE 1=1"
	args := make([]any, 0)
	if f.Code != "" {
		where += " AND code = ?"
		args = append(args, f.Code)
	}
	if f.PlayerID != 0 {
		where += " AND player_id = ?"
		args = append(args, f.PlayerID)
	}
	if f.PlayerName != "" {
		where += " AND player_name LIKE ?"
		args = append(args, "%"+f.PlayerName+"%")
	}
	var count int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(1) FROM gift_code_share_log "+where, args...).Scan(&count); err != nil {
		return 0, nil, err
	}
	page, limit := f.Page, f.Limit
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 50
	}
	qargs := append(append([]any{}, args...), (page-1)*limit, limit)
	rows, err := db.QueryContext(ctx, "SELECT insert_time, update_time, id, COALESCE(code,''), player_id, COALESCE(player_name,'') FROM gift_code_share_log "+where+" ORDER BY id LIMIT ?, ?", qargs...)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*dbGiftCodeShareLog, 0)
	for rows.Next() {
		row := &dbGiftCodeShareLog{}
		var it, ut sql.NullTime
		if err := rows.Scan(&it, &ut, &row.ID, &row.Code, &row.PlayerID, &row.PlayerName); err != nil {
			return 0, nil, err
		}
		row.InsertTime, row.UpdateTime = timeVal(it), timeVal(ut)
		out = append(out, row)
	}
	return count, out, rows.Err()
}

func shareLogExists(ctx context.Context, db *sql.DB, playerID int64, code string) (bool, error) {
	var one int
	err := db.QueryRowContext(ctx, "SELECT 1 FROM gift_code_share_log WHERE player_id = ? AND code = ? LIMIT 1", playerID, code).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func insertGiftCodeShareLog(ctx context.Context, db *sql.DB, code string, playerID int64, playerName string) error {
	now := time.Now().Truncate(time.Second)
	_, err := db.ExecContext(ctx, "INSERT INTO gift_code_share_log (insert_time, update_time, code, player_id, player_name) VALUES (?,?,?,?,?)", now, now, code, playerID, playerName)
	return err
}

// ---- game_cause ----

type dbGameCause struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int64
	Name       string
}

type gameCauseCfgJSON struct {
	InsertTime *int64 `json:"insertTime"`
	UpdateTime *int64 `json:"updateTime"`
	ID         int64  `json:"id"`
	Name       string `json:"name"`
}

func (g *dbGameCause) toJSON() gameCauseCfgJSON {
	return gameCauseCfgJSON{msPtr(g.InsertTime), msPtr(g.UpdateTime), g.ID, g.Name}
}

func queryGameCauses(ctx context.Context, db *sql.DB, page, limit int) (int64, []*dbGameCause, error) {
	var count int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(1) FROM game_cause").Scan(&count); err != nil {
		return 0, nil, err
	}
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 50
	}
	rows, err := db.QueryContext(ctx, "SELECT insert_time, update_time, id, COALESCE(name,'') FROM game_cause ORDER BY id LIMIT ?, ?", (page-1)*limit, limit)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*dbGameCause, 0)
	for rows.Next() {
		row := &dbGameCause{}
		var it, ut sql.NullTime
		if err := rows.Scan(&it, &ut, &row.ID, &row.Name); err != nil {
			return 0, nil, err
		}
		row.InsertTime, row.UpdateTime = timeVal(it), timeVal(ut)
		out = append(out, row)
	}
	return count, out, rows.Err()
}

func listGameCauseConfigs(ctx context.Context, db *sql.DB) ([]*dbGameCause, error) {
	rows, err := db.QueryContext(ctx, "SELECT insert_time, update_time, id, COALESCE(name,'') FROM game_cause ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbGameCause, 0)
	for rows.Next() {
		row := &dbGameCause{}
		var it, ut sql.NullTime
		if err := rows.Scan(&it, &ut, &row.ID, &row.Name); err != nil {
			return nil, err
		}
		row.InsertTime, row.UpdateTime = timeVal(it), timeVal(ut)
		out = append(out, row)
	}
	return out, rows.Err()
}

func upsertGameCauses(ctx context.Context, db *sql.DB, list []*dbGameCause) error {
	if len(list) == 0 {
		return nil
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().Truncate(time.Second)
	for _, r := range list {
		if _, err := tx.ExecContext(ctx, "INSERT INTO game_cause (insert_time, update_time, id, name) VALUES (?,?,?,?) ON DUPLICATE KEY UPDATE update_time=VALUES(update_time), name=VALUES(name)",
			now, now, r.ID, r.Name); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- item_cfg ----

type dbItemCfg struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int32
	Name       string
}

type itemCfgJSON struct {
	InsertTime *int64 `json:"insertTime"`
	UpdateTime *int64 `json:"updateTime"`
	ID         int32  `json:"id"`
	Name       string `json:"name"`
}

func (g *dbItemCfg) toJSON() itemCfgJSON {
	return itemCfgJSON{msPtr(g.InsertTime), msPtr(g.UpdateTime), g.ID, g.Name}
}

func queryItemCfgs(ctx context.Context, db *sql.DB, page, limit int) (int64, []*dbItemCfg, error) {
	var count int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(1) FROM item_cfg").Scan(&count); err != nil {
		return 0, nil, err
	}
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 50
	}
	rows, err := db.QueryContext(ctx, "SELECT insert_time, update_time, id, COALESCE(name,'') FROM item_cfg ORDER BY id LIMIT ?, ?", (page-1)*limit, limit)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*dbItemCfg, 0)
	for rows.Next() {
		row := &dbItemCfg{}
		var it, ut sql.NullTime
		if err := rows.Scan(&it, &ut, &row.ID, &row.Name); err != nil {
			return 0, nil, err
		}
		row.InsertTime, row.UpdateTime = timeVal(it), timeVal(ut)
		out = append(out, row)
	}
	return count, out, rows.Err()
}

func listAllItemCfgs(ctx context.Context, db *sql.DB) ([]*dbItemCfg, error) {
	rows, err := db.QueryContext(ctx, "SELECT insert_time, update_time, id, COALESCE(name,'') FROM item_cfg ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbItemCfg, 0)
	for rows.Next() {
		row := &dbItemCfg{}
		var it, ut sql.NullTime
		if err := rows.Scan(&it, &ut, &row.ID, &row.Name); err != nil {
			return nil, err
		}
		row.InsertTime, row.UpdateTime = timeVal(it), timeVal(ut)
		out = append(out, row)
	}
	return out, rows.Err()
}

func replaceItemCfgs(ctx context.Context, db *sql.DB, list []*dbItemCfg) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, "DELETE FROM item_cfg"); err != nil {
		return err
	}
	now := time.Now().Truncate(time.Second)
	for _, r := range list {
		if _, err := tx.ExecContext(ctx, "INSERT INTO item_cfg (insert_time, update_time, id, name) VALUES (?,?,?,?)", now, now, r.ID, r.Name); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- recharge_product_cfg ----

type dbRechargeProductCfg struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int32
	Name       string
	Describe   string
	Money      int64
}

type rechargeProductCfgJSON struct {
	InsertTime *int64 `json:"insertTime"`
	UpdateTime *int64 `json:"updateTime"`
	ID         int32  `json:"id"`
	Name       string `json:"name"`
	Describe   string `json:"describe"`
	Money      int64  `json:"money"`
}

func (g *dbRechargeProductCfg) toJSON() rechargeProductCfgJSON {
	return rechargeProductCfgJSON{msPtr(g.InsertTime), msPtr(g.UpdateTime), g.ID, g.Name, g.Describe, g.Money}
}

func queryRechargeProductCfgs(ctx context.Context, db *sql.DB, page, limit int) (int64, []*dbRechargeProductCfg, error) {
	var count int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(1) FROM recharge_product_cfg").Scan(&count); err != nil {
		return 0, nil, err
	}
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 50
	}
	rows, err := db.QueryContext(ctx, "SELECT insert_time, update_time, id, COALESCE(name,''), COALESCE(`describe`,''), money FROM recharge_product_cfg ORDER BY id LIMIT ?, ?", (page-1)*limit, limit)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*dbRechargeProductCfg, 0)
	for rows.Next() {
		row := &dbRechargeProductCfg{}
		var it, ut sql.NullTime
		if err := rows.Scan(&it, &ut, &row.ID, &row.Name, &row.Describe, &row.Money); err != nil {
			return 0, nil, err
		}
		row.InsertTime, row.UpdateTime = timeVal(it), timeVal(ut)
		out = append(out, row)
	}
	return count, out, rows.Err()
}

func replaceRechargeProductCfgs(ctx context.Context, db *sql.DB, list []*dbRechargeProductCfg) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, "DELETE FROM recharge_product_cfg"); err != nil {
		return err
	}
	now := time.Now().Truncate(time.Second)
	for _, r := range list {
		if _, err := tx.ExecContext(ctx, "INSERT INTO recharge_product_cfg (insert_time, update_time, id, name, `describe`, money) VALUES (?,?,?,?,?,?)", now, now, r.ID, r.Name, r.Describe, r.Money); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- client_log ----

type dbClientLog struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int64
	Level      string
	Title      string
	Content    string
	PlayerID   string
	Name       string
	Data       string
	Send       bool
}

type clientLogJSON struct {
	InsertTime *int64 `json:"insertTime"`
	UpdateTime *int64 `json:"updateTime"`
	ID         int64  `json:"id"`
	Level      string `json:"level"`
	Title      string `json:"title"`
	Content    string `json:"content"`
	PlayerID   string `json:"playerId"`
	Name       string `json:"name"`
	Data       string `json:"data"`
	Send       bool   `json:"send"`
}

func (c *dbClientLog) toJSON() clientLogJSON {
	return clientLogJSON{msPtr(c.InsertTime), msPtr(c.UpdateTime), c.ID, c.Level, c.Title, c.Content, c.PlayerID, c.Name, c.Data, c.Send}
}

func queryClientLogs(ctx context.Context, db *sql.DB, page, limit int) (int64, []*dbClientLog, error) {
	var count int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(1) FROM client_log").Scan(&count); err != nil {
		return 0, nil, err
	}
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 50
	}
	rows, err := db.QueryContext(ctx, "SELECT insert_time, update_time, id, COALESCE(level,''), COALESCE(title,''), COALESCE(content,''), COALESCE(player_id,''), COALESCE(name,''), COALESCE(data,''), COALESCE(send,'false') FROM client_log ORDER BY id DESC LIMIT ?, ?", (page-1)*limit, limit)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*dbClientLog, 0)
	for rows.Next() {
		row := &dbClientLog{}
		var it, ut sql.NullTime
		var send string
		if err := rows.Scan(&it, &ut, &row.ID, &row.Level, &row.Title, &row.Content, &row.PlayerID, &row.Name, &row.Data, &send); err != nil {
			return 0, nil, err
		}
		row.InsertTime, row.UpdateTime = timeVal(it), timeVal(ut)
		row.Send = send == "true" || send == "1"
		out = append(out, row)
	}
	return count, out, rows.Err()
}

// fixGiftCodeConfigNames mirrors GiftCodeService.start: fill empty
// config_name rows from gift_code_cfg.
func fixGiftCodeConfigNames(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, "SELECT id, config_id FROM gift_code WHERE config_name = ''")
	if err != nil {
		return err
	}
	type pair struct {
		id       int64
		configID int32
	}
	list := make([]pair, 0)
	for rows.Next() {
		var p pair
		if err := rows.Scan(&p.id, &p.configID); err != nil {
			rows.Close()
			return err
		}
		list = append(list, p)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	names := map[int32]string{}
	for _, p := range list {
		name, ok := names[p.configID]
		if !ok {
			cfg, err := getGiftCodeCfgByID(ctx, db, p.configID)
			if err != nil {
				return err
			}
			if cfg != nil {
				name = cfg.Name
			}
			names[p.configID] = name
		}
		if _, err := db.ExecContext(ctx, "UPDATE gift_code SET config_name = ?, update_time = ? WHERE id = ?", name, time.Now().Truncate(time.Second), p.id); err != nil {
			return err
		}
	}
	return nil
}
