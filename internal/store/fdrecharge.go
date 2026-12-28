package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---------- first_recharge (Java module.firstRecharge.model.FirstRecharge) ----------
//
// One row per pid (primary key pid). recharge_datas is a JSON object
// {"rechargeId": {"rechargeId", "rewardDay", "canTakeDay"}} (Java Gson
// Map<Integer, FirstRechargeData>).

// FirstRecharge mirrors the `first_recharge` table.
type FirstRecharge struct {
	Pid               int64
	DailyTime         time.Time
	RechargeDatasJSON string
}

// FirstRechargeRepo provides CRUD for the first_recharge table.
type FirstRechargeRepo struct{ db *sql.DB }

func NewFirstRechargeRepo(db *sql.DB) *FirstRechargeRepo { return &FirstRechargeRepo{db: db} }

// Get returns the first_recharge row of a player or (nil, nil).
func (r *FirstRechargeRepo) Get(ctx context.Context, pid int64) (*FirstRecharge, error) {
	row := &FirstRecharge{}
	var daily sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, daily_time, COALESCE(recharge_datas,'') FROM first_recharge WHERE pid = ? LIMIT 1",
		pid).
		Scan(&row.Pid, &daily, &row.RechargeDatasJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row.DailyTime = timeVal(daily)
	return row, nil
}

// Insert inserts a first_recharge row (Java createWhenNull + insert).
func (r *FirstRechargeRepo) Insert(ctx context.Context, row *FirstRecharge) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO first_recharge (insert_time, update_time, pid, daily_time, recharge_datas) VALUES (?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, nullTime(row.DailyTime), row.RechargeDatasJSON)
	return err
}

// Update persists the mutable fields of a first_recharge row.
func (r *FirstRechargeRepo) Update(ctx context.Context, row *FirstRecharge) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE first_recharge SET update_time=?, daily_time=?, recharge_datas=? WHERE pid=?",
		nullTime(time.Now()), nullTime(row.DailyTime), row.RechargeDatasJSON, row.Pid)
	return err
}

// ---------- day_recharge (Java module.dayRecharge.model.DayRecharge) ----------
//
// One row per pid (primary key pid). buy_all/free_reward are char(5)
// "true"/"false"; day_recharge is a JSON int array (Java Gson List<Integer>).

// DayRecharge mirrors the `day_recharge` table.
type DayRecharge struct {
	Pid             int64
	BuyAll          bool
	FreeReward      bool
	DayRechargeJSON string
	DailyTime       time.Time
	BuyRound        int32
}

// DayRechargeRepo provides CRUD for the day_recharge table.
type DayRechargeRepo struct{ db *sql.DB }

func NewDayRechargeRepo(db *sql.DB) *DayRechargeRepo { return &DayRechargeRepo{db: db} }

// Get returns the day_recharge row of a player or (nil, nil).
func (r *DayRechargeRepo) Get(ctx context.Context, pid int64) (*DayRecharge, error) {
	row := &DayRecharge{}
	var buyAll, freeReward string
	var daily sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, COALESCE(buy_all,'false'), COALESCE(free_reward,'false'), COALESCE(day_recharge,''), daily_time, COALESCE(buy_round,0) FROM day_recharge WHERE pid = ? LIMIT 1",
		pid).
		Scan(&row.Pid, &buyAll, &freeReward, &row.DayRechargeJSON, &daily, &row.BuyRound)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row.BuyAll = parseBool(buyAll)
	row.FreeReward = parseBool(freeReward)
	row.DailyTime = timeVal(daily)
	return row, nil
}

// Insert inserts a day_recharge row (Java createWhenNull + insert).
func (r *DayRechargeRepo) Insert(ctx context.Context, row *DayRecharge) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO day_recharge (insert_time, update_time, pid, buy_all, free_reward, day_recharge, daily_time, buy_round) VALUES (?,?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, boolStr(row.BuyAll), boolStr(row.FreeReward),
		row.DayRechargeJSON, nullTime(row.DailyTime), row.BuyRound)
	return err
}

// Update persists the mutable fields of a day_recharge row.
func (r *DayRechargeRepo) Update(ctx context.Context, row *DayRecharge) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE day_recharge SET update_time=?, buy_all=?, free_reward=?, day_recharge=?, daily_time=?, buy_round=? WHERE pid=?",
		nullTime(time.Now()), boolStr(row.BuyAll), boolStr(row.FreeReward), row.DayRechargeJSON,
		nullTime(row.DailyTime), row.BuyRound, row.Pid)
	return err
}
