package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---------- promotion_control (Java module.promotion.model.PromotionControl) ----------

// PromotionControl mirrors the `promotion_control` table (AbstractPromotionControl
// + serverId/turns/configId/settleTurns/terminate).
type PromotionControl struct {
	ID          int64
	LogicType   int32
	TypeID      int32
	Name        string
	Stage       string // IDLE / RUNNING / STILL / END / STOP
	StartTime   time.Time
	StillTime   time.Time
	EndTime     time.Time
	NextTime    time.Time // column idle_time
	Settled     bool
	ServerID    int32
	Turns       int32
	ConfigID    int32
	SettleTurns int32
	Terminate   bool
}

// PromotionControlRepo provides CRUD for promotion_control.
type PromotionControlRepo struct{ db *sql.DB }

func NewPromotionControlRepo(db *sql.DB) *PromotionControlRepo {
	return &PromotionControlRepo{db: db}
}

func scanPromotionControl(scan func(dest ...any) error) (*PromotionControl, error) {
	row := &PromotionControl{}
	var start, still, end, next sql.NullTime
	var settled, terminate string
	err := scan(&row.ID, &row.LogicType, &row.TypeID, &row.Name, &row.Stage,
		&start, &still, &end, &next, &settled, &row.ServerID, &row.Turns,
		&row.ConfigID, &row.SettleTurns, &terminate)
	if err != nil {
		return nil, err
	}
	row.StartTime = timeVal(start)
	row.StillTime = timeVal(still)
	row.EndTime = timeVal(end)
	row.NextTime = timeVal(next)
	row.Settled = parseBool(settled)
	row.Terminate = parseBool(terminate)
	return row, nil
}

const promotionControlCols = "id, logic_type, type_id, COALESCE(name,''), COALESCE(stage,''), start_time, still_time, end_time, idle_time, COALESCE(settled,'false'), server_id, turns, config_id, settle_turns, COALESCE(terminate,'false')"

// GetAll returns every promotion_control row in id order (Java getAllInCache).
func (r *PromotionControlRepo) GetAll(ctx context.Context) ([]*PromotionControl, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT "+promotionControlCols+" FROM promotion_control ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*PromotionControl
	for rows.Next() {
		row, err := scanPromotionControl(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// ListByServerID returns the controls of one server in id order (Java getEntities(serverId)).
func (r *PromotionControlRepo) ListByServerID(ctx context.Context, serverID int32) ([]*PromotionControl, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT "+promotionControlCols+" FROM promotion_control WHERE server_id = ? ORDER BY id ASC", serverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*PromotionControl
	for rows.Next() {
		row, err := scanPromotionControl(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// GetByServerType returns the control of (serverID, typeID) or (nil, nil).
func (r *PromotionControlRepo) GetByServerType(ctx context.Context, serverID, typeID int32) (*PromotionControl, error) {
	row, err := scanPromotionControl(r.db.QueryRowContext(ctx,
		"SELECT "+promotionControlCols+" FROM promotion_control WHERE server_id = ? AND type_id = ? LIMIT 1",
		serverID, typeID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return row, err
}

// Insert inserts a promotion_control row and fills row.ID.
func (r *PromotionControlRepo) Insert(ctx context.Context, row *PromotionControl) error {
	now := time.Now()
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO promotion_control (insert_time, update_time, logic_type, type_id, name, stage, start_time, still_time, end_time, idle_time, settled, server_id, turns, config_id, settle_turns, terminate) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), row.LogicType, row.TypeID, row.Name, row.Stage,
		nullTime(row.StartTime), nullTime(row.StillTime), nullTime(row.EndTime), nullTime(row.NextTime),
		boolStr(row.Settled), row.ServerID, row.Turns, row.ConfigID, row.SettleTurns, boolStr(row.Terminate))
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		row.ID = id
	}
	return nil
}

// Update persists the mutable fields of a promotion_control row.
func (r *PromotionControlRepo) Update(ctx context.Context, row *PromotionControl) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE promotion_control SET update_time=?, stage=?, start_time=?, still_time=?, end_time=?, idle_time=?, settled=?, turns=?, config_id=?, settle_turns=?, terminate=? WHERE id=?",
		nullTime(time.Now()), row.Stage,
		nullTime(row.StartTime), nullTime(row.StillTime), nullTime(row.EndTime), nullTime(row.NextTime),
		boolStr(row.Settled), row.Turns, row.ConfigID, row.SettleTurns, boolStr(row.Terminate), row.ID)
	return err
}

// ---------- p1004_tong_tian_ta_te_quan (Java TongTianTaTeQuan) ----------

// TongTianTaTeQuanRow mirrors p1004_tong_tian_ta_te_quan.
type TongTianTaTeQuanRow struct {
	ID               int64
	Pid              int64
	TypeID           int32
	TowerDetailsJSON string
}

// TongTianTaTeQuanRepo provides CRUD for p1004_tong_tian_ta_te_quan.
type TongTianTaTeQuanRepo struct{ db *sql.DB }

func NewTongTianTaTeQuanRepo(db *sql.DB) *TongTianTaTeQuanRepo {
	return &TongTianTaTeQuanRepo{db: db}
}

func (r *TongTianTaTeQuanRepo) GetByKeys(ctx context.Context, pid int64, typeID int32) (*TongTianTaTeQuanRow, error) {
	row := &TongTianTaTeQuanRow{}
	err := r.db.QueryRowContext(ctx,
		"SELECT id, pid, type_id, COALESCE(tower_details,'{}') FROM p1004_tong_tian_ta_te_quan WHERE pid = ? AND type_id = ? ORDER BY id ASC LIMIT 1",
		pid, typeID).Scan(&row.ID, &row.Pid, &row.TypeID, &row.TowerDetailsJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (r *TongTianTaTeQuanRepo) Insert(ctx context.Context, row *TongTianTaTeQuanRow) error {
	now := time.Now()
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO p1004_tong_tian_ta_te_quan (insert_time, update_time, pid, type_id, tower_details) VALUES (?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, row.TypeID, row.TowerDetailsJSON)
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		row.ID = id
	}
	return nil
}

func (r *TongTianTaTeQuanRepo) Update(ctx context.Context, row *TongTianTaTeQuanRow) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE p1004_tong_tian_ta_te_quan SET update_time=?, tower_details=? WHERE id=?",
		nullTime(time.Now()), row.TowerDetailsJSON, row.ID)
	return err
}

// ---------- p1006_cheng_zhang_ji_jin (Java ChengZhangJiJin) ----------

// ChengZhangJiJinEntity mirrors p1006_cheng_zhang_ji_jin.
type ChengZhangJiJinEntity struct {
	ID            int64
	Pid           int64
	TypeID        int32
	Round         int32
	Open          bool
	RewardIDsJSON string
}

// ChengZhangJiJinRepo provides CRUD for p1006_cheng_zhang_ji_jin.
type ChengZhangJiJinRepo struct{ db *sql.DB }

func NewChengZhangJiJinRepo(db *sql.DB) *ChengZhangJiJinRepo {
	return &ChengZhangJiJinRepo{db: db}
}

func (r *ChengZhangJiJinRepo) GetByKeys(ctx context.Context, pid int64, typeID int32) (*ChengZhangJiJinEntity, error) {
	row := &ChengZhangJiJinEntity{}
	var open string
	err := r.db.QueryRowContext(ctx,
		"SELECT id, pid, type_id, round, COALESCE(`open`,'false'), COALESCE(reward_ids,'[]') FROM p1006_cheng_zhang_ji_jin WHERE pid = ? AND type_id = ? ORDER BY id ASC LIMIT 1",
		pid, typeID).Scan(&row.ID, &row.Pid, &row.TypeID, &row.Round, &open, &row.RewardIDsJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row.Open = parseBool(open)
	return row, nil
}

func (r *ChengZhangJiJinRepo) Insert(ctx context.Context, row *ChengZhangJiJinEntity) error {
	now := time.Now()
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO p1006_cheng_zhang_ji_jin (insert_time, update_time, pid, type_id, round, `open`, reward_ids) VALUES (?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, row.TypeID, row.Round, boolStr(row.Open), row.RewardIDsJSON)
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		row.ID = id
	}
	return nil
}

func (r *ChengZhangJiJinRepo) Update(ctx context.Context, row *ChengZhangJiJinEntity) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE p1006_cheng_zhang_ji_jin SET update_time=?, round=?, `open`=?, reward_ids=? WHERE id=?",
		nullTime(time.Now()), row.Round, boolStr(row.Open), row.RewardIDsJSON, row.ID)
	return err
}

// ---------- p1009_zhi_gou (Java ZhiGou) ----------

// ZhiGouEntity mirrors p1009_zhi_gou.
type ZhiGouEntity struct {
	ID            int64
	Pid           int64
	TypeID        int32
	Turns         int32
	LimitBuysJSON string
	DailyTime     time.Time
	WeeklyTime    time.Time
	MonthlyTime   time.Time
}

// ZhiGouRepo provides CRUD for p1009_zhi_gou.
type ZhiGouRepo struct{ db *sql.DB }

func NewZhiGouRepo(db *sql.DB) *ZhiGouRepo { return &ZhiGouRepo{db: db} }

func (r *ZhiGouRepo) GetByKeys(ctx context.Context, pid int64, typeID int32) (*ZhiGouEntity, error) {
	row := &ZhiGouEntity{}
	var daily, weekly, monthly sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT id, pid, type_id, turns, COALESCE(limit_buys,'{}'), daily_time, weekly_time, monthly_time FROM p1009_zhi_gou WHERE pid = ? AND type_id = ? ORDER BY id ASC LIMIT 1",
		pid, typeID).Scan(&row.ID, &row.Pid, &row.TypeID, &row.Turns, &row.LimitBuysJSON, &daily, &weekly, &monthly)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row.DailyTime = timeVal(daily)
	row.WeeklyTime = timeVal(weekly)
	row.MonthlyTime = timeVal(monthly)
	return row, nil
}

func (r *ZhiGouRepo) Insert(ctx context.Context, row *ZhiGouEntity) error {
	now := time.Now()
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO p1009_zhi_gou (insert_time, update_time, pid, type_id, turns, limit_buys, daily_time, weekly_time, monthly_time) VALUES (?,?,?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, row.TypeID, row.Turns, row.LimitBuysJSON,
		nullTime(row.DailyTime), nullTime(row.WeeklyTime), nullTime(row.MonthlyTime))
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		row.ID = id
	}
	return nil
}

func (r *ZhiGouRepo) Update(ctx context.Context, row *ZhiGouEntity) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE p1009_zhi_gou SET update_time=?, turns=?, limit_buys=?, daily_time=?, weekly_time=?, monthly_time=? WHERE id=?",
		nullTime(time.Now()), row.Turns, row.LimitBuysJSON,
		nullTime(row.DailyTime), nullTime(row.WeeklyTime), nullTime(row.MonthlyTime), row.ID)
	return err
}
