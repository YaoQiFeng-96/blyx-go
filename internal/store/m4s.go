package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---------- p1007_qi_ri_mu_biao (Java QiRiMuBiao) ----------

// QiRiMuBiaoEntity mirrors p1007_qi_ri_mu_biao.
type QiRiMuBiaoEntity struct {
	Pid              int64
	Opened           bool
	Day              int32
	DailyTime        time.Time
	TasksJSON        string
	EndTime          time.Time
	StageRewardsJSON string
}

// QiRiMuBiaoRepo provides CRUD for p1007_qi_ri_mu_biao.
type QiRiMuBiaoRepo struct{ db *sql.DB }

func NewQiRiMuBiaoRepo(db *sql.DB) *QiRiMuBiaoRepo { return &QiRiMuBiaoRepo{db: db} }

func (r *QiRiMuBiaoRepo) Get(ctx context.Context, pid int64) (*QiRiMuBiaoEntity, error) {
	row := &QiRiMuBiaoEntity{}
	var opened string
	var daily, end sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, COALESCE(opened,'false'), COALESCE(day,0), daily_time, COALESCE(task_map,'{}'), end_time, COALESCE(stage_rewards,'') FROM p1007_qi_ri_mu_biao WHERE pid = ? LIMIT 1",
		pid).Scan(&row.Pid, &opened, &row.Day, &daily, &row.TasksJSON, &end, &row.StageRewardsJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row.Opened = parseBool(opened)
	row.DailyTime = timeVal(daily)
	row.EndTime = timeVal(end)
	return row, nil
}

func (r *QiRiMuBiaoRepo) Insert(ctx context.Context, row *QiRiMuBiaoEntity) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO p1007_qi_ri_mu_biao (insert_time, update_time, pid, opened, day, daily_time, task_map, end_time, stage_rewards) VALUES (?,?,?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, boolStr(row.Opened), row.Day, nullTime(row.DailyTime), row.TasksJSON, nullTime(row.EndTime), row.StageRewardsJSON)
	return err
}

func (r *QiRiMuBiaoRepo) Update(ctx context.Context, row *QiRiMuBiaoEntity) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE p1007_qi_ri_mu_biao SET update_time=?, opened=?, day=?, daily_time=?, task_map=?, end_time=?, stage_rewards=? WHERE pid=?",
		nullTime(time.Now()), boolStr(row.Opened), row.Day, nullTime(row.DailyTime), row.TasksJSON, nullTime(row.EndTime), row.StageRewardsJSON, row.Pid)
	return err
}

// ---------- p1008_chong_bang (Java ChongBang) ----------

// ChongBangEntity mirrors p1008_chong_bang.
type ChongBangEntity struct {
	ID       int64
	Pid      int64
	TypeID   int32
	TypeName string
	Turns    int32
	Score    int64
}

// ChongBangRepo provides CRUD for p1008_chong_bang.
type ChongBangRepo struct{ db *sql.DB }

func NewChongBangRepo(db *sql.DB) *ChongBangRepo { return &ChongBangRepo{db: db} }

const chongBangCols = "id, pid, type_id, COALESCE(type_name,''), turns, COALESCE(score,0)"

func scanChongBang(scan func(dest ...any) error) (*ChongBangEntity, error) {
	row := &ChongBangEntity{}
	if err := scan(&row.ID, &row.Pid, &row.TypeID, &row.TypeName, &row.Turns, &row.Score); err != nil {
		return nil, err
	}
	return row, nil
}

func (r *ChongBangRepo) GetByKeys(ctx context.Context, pid int64, typeID int32) (*ChongBangEntity, error) {
	row, err := scanChongBang(r.db.QueryRowContext(ctx,
		"SELECT "+chongBangCols+" FROM p1008_chong_bang WHERE pid = ? AND type_id = ? ORDER BY id ASC LIMIT 1",
		pid, typeID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return row, err
}

func (r *ChongBangRepo) Insert(ctx context.Context, row *ChongBangEntity) error {
	now := time.Now()
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO p1008_chong_bang (insert_time, update_time, pid, type_id, type_name, turns, score) VALUES (?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, row.TypeID, row.TypeName, row.Turns, row.Score)
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		row.ID = id
	}
	return nil
}

func (r *ChongBangRepo) Update(ctx context.Context, row *ChongBangEntity) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE p1008_chong_bang SET update_time=?, turns=?, score=? WHERE id=?",
		nullTime(time.Now()), row.Turns, row.Score, row.ID)
	return err
}

// ---------- p1010_huo_dong_mu_biao (Java HuoDongMuBiao) ----------

// HuoDongMuBiaoEntity mirrors p1010_huo_dong_mu_biao.
type HuoDongMuBiaoEntity struct {
	ID          int64
	Pid         int64
	TypeID      int32
	TypeName    string
	Turns       int32
	TasksJSON   string
	RewardRound int32
}

// HuoDongMuBiaoRepo provides CRUD for p1010_huo_dong_mu_biao.
type HuoDongMuBiaoRepo struct{ db *sql.DB }

func NewHuoDongMuBiaoRepo(db *sql.DB) *HuoDongMuBiaoRepo { return &HuoDongMuBiaoRepo{db: db} }

const huoDongMuBiaoCols = "id, pid, type_id, COALESCE(type_name,''), turns, COALESCE(tasks,'[]'), COALESCE(reward_round,0)"

func scanHuoDongMuBiao(scan func(dest ...any) error) (*HuoDongMuBiaoEntity, error) {
	row := &HuoDongMuBiaoEntity{}
	if err := scan(&row.ID, &row.Pid, &row.TypeID, &row.TypeName, &row.Turns, &row.TasksJSON, &row.RewardRound); err != nil {
		return nil, err
	}
	return row, nil
}

func (r *HuoDongMuBiaoRepo) GetByKeys(ctx context.Context, pid int64, typeID int32) (*HuoDongMuBiaoEntity, error) {
	row, err := scanHuoDongMuBiao(r.db.QueryRowContext(ctx,
		"SELECT "+huoDongMuBiaoCols+" FROM p1010_huo_dong_mu_biao WHERE pid = ? AND type_id = ? ORDER BY id ASC LIMIT 1",
		pid, typeID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return row, err
}

func (r *HuoDongMuBiaoRepo) Insert(ctx context.Context, row *HuoDongMuBiaoEntity) error {
	now := time.Now()
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO p1010_huo_dong_mu_biao (insert_time, update_time, pid, type_id, type_name, turns, tasks, reward_round) VALUES (?,?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, row.TypeID, row.TypeName, row.Turns, row.TasksJSON, row.RewardRound)
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		row.ID = id
	}
	return nil
}

func (r *HuoDongMuBiaoRepo) Update(ctx context.Context, row *HuoDongMuBiaoEntity) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE p1010_huo_dong_mu_biao SET update_time=?, turns=?, tasks=?, reward_round=? WHERE id=?",
		nullTime(time.Now()), row.Turns, row.TasksJSON, row.RewardRound, row.ID)
	return err
}

// ---------- p1011_mei_ri_chong_zhi (Java MeiRiChongZhi) ----------

// MeiRiChongZhiEntity mirrors p1011_mei_ri_chong_zhi.
type MeiRiChongZhiEntity struct {
	ID              int64
	Pid             int64
	TypeID          int32
	TypeName        string
	Turns           int32
	RechargeValue   int64
	CanRewardID     int32
	TakeRewardsJSON string
	DailyTime       time.Time
	RewardSettle    bool
}

// MeiRiChongZhiRepo provides CRUD for p1011_mei_ri_chong_zhi.
type MeiRiChongZhiRepo struct{ db *sql.DB }

func NewMeiRiChongZhiRepo(db *sql.DB) *MeiRiChongZhiRepo { return &MeiRiChongZhiRepo{db: db} }

const meiRiChongZhiCols = "id, pid, type_id, COALESCE(type_name,''), turns, COALESCE(recharge_value,0), COALESCE(can_reward_id,0), COALESCE(take_rewards,'[]'), daily_time, COALESCE(reward_settle,'false')"

func scanMeiRiChongZhi(scan func(dest ...any) error) (*MeiRiChongZhiEntity, error) {
	row := &MeiRiChongZhiEntity{}
	var settle string
	var daily sql.NullTime
	if err := scan(&row.ID, &row.Pid, &row.TypeID, &row.TypeName, &row.Turns, &row.RechargeValue, &row.CanRewardID,
		&row.TakeRewardsJSON, &daily, &settle); err != nil {
		return nil, err
	}
	row.DailyTime = timeVal(daily)
	row.RewardSettle = parseBool(settle)
	return row, nil
}

func (r *MeiRiChongZhiRepo) GetByKeys(ctx context.Context, pid int64, typeID int32) (*MeiRiChongZhiEntity, error) {
	row, err := scanMeiRiChongZhi(r.db.QueryRowContext(ctx,
		"SELECT "+meiRiChongZhiCols+" FROM p1011_mei_ri_chong_zhi WHERE pid = ? AND type_id = ? ORDER BY id ASC LIMIT 1",
		pid, typeID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return row, err
}

func (r *MeiRiChongZhiRepo) Insert(ctx context.Context, row *MeiRiChongZhiEntity) error {
	now := time.Now()
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO p1011_mei_ri_chong_zhi (insert_time, update_time, pid, type_id, type_name, turns, recharge_value, can_reward_id, take_rewards, daily_time, reward_settle) VALUES (?,?,?,?,?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, row.TypeID, row.TypeName, row.Turns, row.RechargeValue, row.CanRewardID,
		row.TakeRewardsJSON, nullTime(row.DailyTime), boolStr(row.RewardSettle))
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		row.ID = id
	}
	return nil
}

func (r *MeiRiChongZhiRepo) Update(ctx context.Context, row *MeiRiChongZhiEntity) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE p1011_mei_ri_chong_zhi SET update_time=?, turns=?, recharge_value=?, can_reward_id=?, take_rewards=?, daily_time=?, reward_settle=? WHERE id=?",
		nullTime(time.Now()), row.Turns, row.RechargeValue, row.CanRewardID, row.TakeRewardsJSON, nullTime(row.DailyTime), boolStr(row.RewardSettle), row.ID)
	return err
}
