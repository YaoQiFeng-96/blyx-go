package backstage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// TipsCode codes used by the player statistics modules.
const (
	tipsPlayerForbidFail        int32 = 400003
	tipsPlayerForcedOfflineFail int32 = 400004
	tipsConsumeTypeNotFound     int32 = 700001
)

// ---- player_remain ----

type dbPlayerRemain struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int64
	ChannelID  int64
	ServerUID  int64
	Born       string
	DayCount   int32
	Player     int32
}

func queryPlayerRemainRows(ctx context.Context, db *sql.DB, channelID, serverUID int64, startBorn string, endBorn string) ([]*dbPlayerRemain, error) {
	q := "SELECT insert_time, update_time, id, channel_id, server_uid, COALESCE(born,''), COALESCE(day_count,0), COALESCE(player,0) FROM player_remain WHERE channel_id = ?"
	args := []any{channelID}
	if serverUID > 0 {
		q += " AND server_uid = ?"
		args = append(args, serverUID)
	}
	q += " AND born >= ?"
	args = append(args, startBorn)
	if endBorn != "" {
		q += " AND born <= ?"
		args = append(args, endBorn)
	}
	q += " ORDER BY server_uid, born, day_count"
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbPlayerRemain, 0)
	for rows.Next() {
		r := &dbPlayerRemain{}
		var it, ut sql.NullTime
		if err := rows.Scan(&it, &ut, &r.ID, &r.ChannelID, &r.ServerUID, &r.Born, &r.DayCount, &r.Player); err != nil {
			return nil, err
		}
		r.InsertTime, r.UpdateTime = timeVal(it), timeVal(ut)
		out = append(out, r)
	}
	return out, rows.Err()
}

func upsertPlayerRemainRows(ctx context.Context, db *sql.DB, rows []*dbPlayerRemain) error {
	if len(rows) == 0 {
		return nil
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().Truncate(time.Second)
	for _, r := range rows {
		if _, err := tx.ExecContext(ctx, `INSERT INTO player_remain (insert_time, update_time, channel_id, server_uid, born, day_count, player)
			VALUES (?,?,?,?,?,?,?)
			ON DUPLICATE KEY UPDATE update_time=VALUES(update_time), player=VALUES(player)`,
			now, now, r.ChannelID, r.ServerUID, r.Born, r.DayCount, r.Player); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- player_pay_remain ----

type dbPlayerPayRemain struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int64
	ChannelID  int64
	ServerUID  int64
	Born       string
	DayCount   int32
	Player     int32
}

func queryPlayerPayRemainRows(ctx context.Context, db *sql.DB, channelID, serverUID int64, startBorn string, endBorn string) ([]*dbPlayerPayRemain, error) {
	q := "SELECT insert_time, update_time, id, channel_id, server_uid, COALESCE(born,''), COALESCE(day_count,0), COALESCE(player,0) FROM player_pay_remain WHERE channel_id = ?"
	args := []any{channelID}
	if serverUID > 0 {
		q += " AND server_uid = ?"
		args = append(args, serverUID)
	}
	q += " AND born >= ?"
	args = append(args, startBorn)
	if endBorn != "" {
		q += " AND born <= ?"
		args = append(args, endBorn)
	}
	q += " ORDER BY server_uid, born, day_count"
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbPlayerPayRemain, 0)
	for rows.Next() {
		r := &dbPlayerPayRemain{}
		var it, ut sql.NullTime
		if err := rows.Scan(&it, &ut, &r.ID, &r.ChannelID, &r.ServerUID, &r.Born, &r.DayCount, &r.Player); err != nil {
			return nil, err
		}
		r.InsertTime, r.UpdateTime = timeVal(it), timeVal(ut)
		out = append(out, r)
	}
	return out, rows.Err()
}

func upsertPlayerPayRemainRows(ctx context.Context, db *sql.DB, rows []*dbPlayerPayRemain) error {
	if len(rows) == 0 {
		return nil
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().Truncate(time.Second)
	for _, r := range rows {
		if _, err := tx.ExecContext(ctx, `INSERT INTO player_pay_remain (insert_time, update_time, channel_id, server_uid, born, day_count, player)
			VALUES (?,?,?,?,?,?,?)
			ON DUPLICATE KEY UPDATE update_time=VALUES(update_time), player=VALUES(player)`,
			now, now, r.ChannelID, r.ServerUID, r.Born, r.DayCount, r.Player); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- player_ltv ----

type dbPlayerLTV struct {
	InsertTime  time.Time
	UpdateTime  time.Time
	ID          int64
	ChannelID   int64
	ServerUID   int64
	Born        string
	DayCount    int32
	Money       int64
	PlayerCount int32
}

func queryPlayerLTVRows(ctx context.Context, db *sql.DB, channelID, serverUID int64, startBorn string, endBorn string) ([]*dbPlayerLTV, error) {
	q := "SELECT insert_time, update_time, id, channel_id, server_uid, COALESCE(born,''), COALESCE(day_count,0), COALESCE(money,0), COALESCE(player_count,0) FROM player_ltv WHERE channel_id = ?"
	args := []any{channelID}
	if serverUID > 0 {
		q += " AND server_uid = ?"
		args = append(args, serverUID)
	}
	q += " AND born >= ?"
	args = append(args, startBorn)
	if endBorn != "" {
		q += " AND born <= ?"
		args = append(args, endBorn)
	}
	q += " AND day_count <= ?"
	args = append(args, 90)
	q += " ORDER BY server_uid, born, day_count"
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbPlayerLTV, 0)
	for rows.Next() {
		r := &dbPlayerLTV{}
		var it, ut sql.NullTime
		if err := rows.Scan(&it, &ut, &r.ID, &r.ChannelID, &r.ServerUID, &r.Born, &r.DayCount, &r.Money, &r.PlayerCount); err != nil {
			return nil, err
		}
		r.InsertTime, r.UpdateTime = timeVal(it), timeVal(ut)
		out = append(out, r)
	}
	return out, rows.Err()
}

func upsertPlayerLTVRows(ctx context.Context, db *sql.DB, rows []*dbPlayerLTV) error {
	if len(rows) == 0 {
		return nil
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().Truncate(time.Second)
	for _, r := range rows {
		if _, err := tx.ExecContext(ctx, `INSERT INTO player_ltv (insert_time, update_time, channel_id, server_uid, born, day_count, money, player_count)
			VALUES (?,?,?,?,?,?,?,?)
			ON DUPLICATE KEY UPDATE update_time=VALUES(update_time), server_uid=VALUES(server_uid), money=VALUES(money), player_count=VALUES(player_count)`,
			now, now, r.ChannelID, r.ServerUID, r.Born, r.DayCount, r.Money, r.PlayerCount); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- game_db / log db connection ----

// logDBFor ports DataBaseManager.getLogDb: resolve game_server.db_log_name to
// a game_db row and open a cached connection. When game_db has no row (the
// local test fixture trims it) fall back to the configured log DSN.
func (s *Server) logDBFor(ctx context.Context, serverUID int32) (*sql.DB, error) {
	sv, err := getServerByID(ctx, s.store.db, serverUID)
	if err != nil {
		return nil, err
	}
	var dbName, ipPort, user, password string
	if sv != nil && sv.DBLogName != "" {
		err := s.store.db.QueryRowContext(ctx, "SELECT db_name, COALESCE(ip_port,''), COALESCE(`user`,''), COALESCE(password,'') FROM game_db WHERE db_name = ? LIMIT 1", sv.DBLogName).
			Scan(&dbName, &ipPort, &user, &password)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		if err == nil && ipPort != "" && dbName != "" {
			s.logDBMu.Lock()
			if s.logDBs == nil {
				s.logDBs = map[string]*sql.DB{}
			}
			if cached, ok := s.logDBs[dbName]; ok {
				s.logDBMu.Unlock()
				return cached, nil
			}
			dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=true&loc=Local", user, password, ipPort, dbName)
			ldb, err := store.Open(dsn)
			if err != nil {
				s.logDBMu.Unlock()
				return nil, err
			}
			s.logDBs[dbName] = ldb
			s.logDBMu.Unlock()
			return ldb, nil
		}
	}
	if s.logDB == nil {
		return nil, fmt.Errorf("log db not configured for server %d", serverUID)
	}
	return s.logDB, nil
}

func logTableExists(ctx context.Context, db *sql.DB, table string) (bool, error) {
	var n int
	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?", table).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// ---- log DB queries ----

type loginRemainRow struct {
	BornDate    string
	DayCount    int32
	PlayerCount int32
}

func queryLoginRemainRows(ctx context.Context, db *sql.DB, table string, channelID int64, currYMD, nextYMD string) ([]*loginRemainRow, error) {
	q := "SELECT DATE_FORMAT(born_time, '%Y%m%d') AS bornDate, DATEDIFF(login_time, born_time) AS dayCount, count(DISTINCT pid) AS playerCount FROM " + table +
		" WHERE channel_id = ? AND login_time >= ? AND login_time < ? GROUP BY DATE_FORMAT(born_time, '%Y%m%d'), DATEDIFF(login_time, born_time)"
	rows, err := db.QueryContext(ctx, q, channelID, currYMD, nextYMD)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*loginRemainRow, 0)
	for rows.Next() {
		r := &loginRemainRow{}
		var born sql.NullString
		if err := rows.Scan(&born, &r.DayCount, &r.PlayerCount); err != nil {
			return nil, err
		}
		r.BornDate = born.String
		out = append(out, r)
	}
	return out, rows.Err()
}

type bornPayCountRow struct {
	BornDate    string
	PlayerCount int32
}

func queryBornPayCountRows(ctx context.Context, db *sql.DB, channelID int64, currYMD, nextYMD string) ([]*bornPayCountRow, error) {
	q := "SELECT DATE_FORMAT(born_time,'%Y%m%d') AS bornDate, count(DISTINCT pid) AS playerCount FROM `player_recharge_log` WHERE channel_id = ? AND born_time >= ? AND born_time < ? GROUP BY DATE_FORMAT(born_time,'%Y%m%d')"
	rows, err := db.QueryContext(ctx, q, channelID, currYMD, nextYMD)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*bornPayCountRow, 0)
	for rows.Next() {
		r := &bornPayCountRow{}
		var born sql.NullString
		if err := rows.Scan(&born, &r.PlayerCount); err != nil {
			return nil, err
		}
		r.BornDate = born.String
		out = append(out, r)
	}
	return out, rows.Err()
}

type payRemainCountRow struct {
	BornDate    string
	DayCount    int32
	PlayerCount int32
}

func queryPayRemainCountRows(ctx context.Context, db *sql.DB, table string, channelID int64, currYMD, nextYMD string) ([]*payRemainCountRow, error) {
	q := "select DATE_FORMAT(born_time, '%Y%m%d') AS bornDate, DATEDIFF(login_time, born_time) AS dayCount, count(DISTINCT pid) AS playerCount FROM " + table +
		" WHERE channel_id = ? AND create_pay = 1 AND login_time >= ? and login_time < ? GROUP BY DATE_FORMAT(born_time, '%Y%m%d'), DATEDIFF(login_time, born_time)"
	rows, err := db.QueryContext(ctx, q, channelID, currYMD, nextYMD)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*payRemainCountRow, 0)
	for rows.Next() {
		r := &payRemainCountRow{}
		var born sql.NullString
		if err := rows.Scan(&born, &r.DayCount, &r.PlayerCount); err != nil {
			return nil, err
		}
		r.BornDate = born.String
		out = append(out, r)
	}
	return out, rows.Err()
}

func queryCreateCountRows(ctx context.Context, db *sql.DB, channelID int64, currYMD string) (map[string]int32, error) {
	q := "SELECT DATE_FORMAT(born_time, '%Y%m%d') AS bornDate, count(1) AS playerCount FROM player_create_log WHERE channel_id = ? AND born_time >= ? GROUP BY DATE_FORMAT(born_time, '%Y%m%d')"
	rows, err := db.QueryContext(ctx, q, channelID, currYMD)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int32{}
	for rows.Next() {
		var born sql.NullString
		var n int32
		if err := rows.Scan(&born, &n); err != nil {
			return nil, err
		}
		out[born.String] = n
	}
	return out, rows.Err()
}

type rechargeCountRow struct {
	BornDate string
	DayCount int32
	Money    int64
}

func queryRechargeCountRows(ctx context.Context, db *sql.DB, channelID int64, currYMD, nextYMD string) ([]*rechargeCountRow, error) {
	q := "SELECT DATE_FORMAT(born_time, '%Y%m%d') AS bornDate, DATEDIFF(recharge_time, born_time) AS dayCount, sum(money) AS money " +
		"FROM player_recharge_log WHERE channel_id = ? AND recharge_time >= ? AND recharge_time < ? GROUP BY DATE_FORMAT(born_time, '%Y%m%d'), DATEDIFF(recharge_time, born_time)"
	rows, err := db.QueryContext(ctx, q, channelID, currYMD, nextYMD)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*rechargeCountRow, 0)
	for rows.Next() {
		r := &rechargeCountRow{}
		var born sql.NullString
		if err := rows.Scan(&born, &r.DayCount, &r.Money); err != nil {
			return nil, err
		}
		r.BornDate = born.String
		out = append(out, r)
	}
	return out, rows.Err()
}

type gameCauseRow struct {
	ID   int64
	Name string
}

func listAllGameCauses(ctx context.Context, db *sql.DB) (map[int64]string, error) {
	rows, err := db.QueryContext(ctx, "SELECT id, COALESCE(name,'') FROM game_cause")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]string{}
	for rows.Next() {
		var g gameCauseRow
		if err := rows.Scan(&g.ID, &g.Name); err != nil {
			return nil, err
		}
		out[g.ID] = g.Name
	}
	return out, rows.Err()
}

// ---- log table row queries ----

type consumeRow struct {
	GameCause int64
	PlayerNum int32
	CountNum  int32
	Total     int64
}

func queryConsumeRows(ctx context.Context, db *sql.DB, table string, startStr, endStr string, consume bool) ([]*consumeRow, error) {
	cond := "delta > 0"
	if consume {
		cond = "delta < 0"
	}
	q := "select game_cause as gameCause, count(DISTINCT owner_id) as playerNum, count(1) as countNum, sum(delta) as total from (" +
		"select game_cause, owner_id, delta from " + table + " where insert_time >= ? and insert_time <= ? and " + cond +
		") t group by t.game_cause"
	rows, err := db.QueryContext(ctx, q, startStr, endStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*consumeRow, 0)
	for rows.Next() {
		r := &consumeRow{}
		if err := rows.Scan(&r.GameCause, &r.PlayerNum, &r.CountNum, &r.Total); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func queryConsumeUnionRows(ctx context.Context, db *sql.DB, tables []string, startStr, endStr string, consume bool) ([]*consumeRow, error) {
	if len(tables) == 0 {
		return nil, nil
	}
	cond := "delta > 0"
	if consume {
		cond = "delta < 0"
	}
	// Build a single query with one select per existing monthly table.
	q := ""
	args := make([]any, 0, len(tables)*2)
	for i, table := range tables {
		if i != 0 {
			q += " union all "
		}
		q += "select game_cause, owner_id, delta from " + table + " where insert_time >= ? and insert_time <= ? and " + cond
		args = append(args, startStr, endStr)
	}
	querySQL := "select t.game_cause as gameCause, count(DISTINCT t.owner_id) as playerNum, count(1) as countNum, sum(t.delta) as total from (" + q + ") t group by t.game_cause"
	rows, err := db.QueryContext(ctx, querySQL, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*consumeRow, 0)
	for rows.Next() {
		r := &consumeRow{}
		if err := rows.Scan(&r.GameCause, &r.PlayerNum, &r.CountNum, &r.Total); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type onlineLogRow struct {
	TimePeriod   int32
	OnlineNum    int32
	NewOnlineNum int32
}

func queryPlayerOnlineLogRows(ctx context.Context, db *sql.DB, dateStr string) ([]*onlineLogRow, error) {
	rows, err := db.QueryContext(ctx, "SELECT COALESCE(time_period,0), COALESCE(online_num,0), COALESCE(new_online_num,0) FROM player_online_log WHERE date_str = ?", dateStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*onlineLogRow, 0)
	for rows.Next() {
		r := &onlineLogRow{}
		if err := rows.Scan(&r.TimePeriod, &r.OnlineNum, &r.NewOnlineNum); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type timeLogRow struct {
	TimePeriod string
	MinOnline  int32
	MaxOnline  int32
	CreateNum  int32
	LoginNum   int32
}

func queryPlayerTimeLogRows(ctx context.Context, db *sql.DB, dateStr string) ([]*timeLogRow, error) {
	rows, err := db.QueryContext(ctx, "SELECT COALESCE(time_period,''), COALESCE(min_online,0), COALESCE(max_online,0), COALESCE(create_num,0), COALESCE(login_num,0) FROM player_time_log WHERE date_str = ?", dateStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*timeLogRow, 0)
	for rows.Next() {
		r := &timeLogRow{}
		if err := rows.Scan(&r.TimePeriod, &r.MinOnline, &r.MaxOnline, &r.CreateNum, &r.LoginNum); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type scatterLogRow struct {
	Date           int32
	TimePeriod     int32
	TimePeriodText string
	OnlineNum      int32
	OnlineBase     int32
}

func queryPlayerScatterLogRows(ctx context.Context, db *sql.DB, startDate, endDate string) ([]*scatterLogRow, error) {
	rows, err := db.QueryContext(ctx, "SELECT COALESCE(date,0), COALESCE(time_period,0), COALESCE(time_period_text,''), COALESCE(online_num,0), COALESCE(online_base,0) FROM player_scatter_log WHERE date >= ? AND date <= ?", startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*scatterLogRow, 0)
	for rows.Next() {
		r := &scatterLogRow{}
		if err := rows.Scan(&r.Date, &r.TimePeriod, &r.TimePeriodText, &r.OnlineNum, &r.OnlineBase); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type serverResumeRow struct {
	InsertTime         time.Time
	UpdateTime         time.Time
	ID                 int64
	DateStr            string
	PlayerNum          int64
	NewPlayerNum       int64
	LoginPlayerNum     int64
	LoginNum           int64
	OldLoginNum        int64
	RechargeNum        int64
	RechargePlayerNum  int64
	RechargeForDiamond int64
}

func queryServerResumeRows(ctx context.Context, db *sql.DB, startDate, endDate string) ([]*serverResumeRow, error) {
	q := "SELECT insert_time, update_time, id, COALESCE(date_str,''), COALESCE(player_num,0), COALESCE(new_player_num,0), COALESCE(login_player_num,0), COALESCE(login_num,0), COALESCE(old_login_num,0), COALESCE(recharge_num,0), COALESCE(recharge_player_num,0), COALESCE(recharge_for_diamond,0) FROM server_resume_log WHERE 1=1"
	args := []any{}
	if startDate != "" {
		q += " AND date_str >= ?"
		args = append(args, startDate)
	}
	if endDate != "" {
		q += " AND date_str <= ?"
		args = append(args, endDate)
	}
	q += " ORDER BY date_str desc"
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*serverResumeRow, 0)
	for rows.Next() {
		r := &serverResumeRow{}
		var it, ut sql.NullTime
		if err := rows.Scan(&it, &ut, &r.ID, &r.DateStr, &r.PlayerNum, &r.NewPlayerNum, &r.LoginPlayerNum, &r.LoginNum, &r.OldLoginNum, &r.RechargeNum, &r.RechargePlayerNum, &r.RechargeForDiamond); err != nil {
			return nil, err
		}
		r.InsertTime, r.UpdateTime = timeVal(it), timeVal(ut)
		out = append(out, r)
	}
	return out, rows.Err()
}
