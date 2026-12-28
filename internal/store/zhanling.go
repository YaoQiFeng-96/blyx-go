package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---------- p1001_zhan_ling_exp (Java ZhanLingExp) ----------

// ZhanLingExpEntity mirrors p1001_zhan_ling_exp.
type ZhanLingExpEntity struct {
	ID              int64
	Pid             int64
	TypeID          int32
	TypeName        string
	Turns           int32
	Level           int32
	Exp             int64
	FreeRewardLv    int32
	PremiumRewardLv int32
	BuyPremium      bool
}

// ZhanLingExpRepo provides CRUD for p1001_zhan_ling_exp.
type ZhanLingExpRepo struct{ db *sql.DB }

func NewZhanLingExpRepo(db *sql.DB) *ZhanLingExpRepo {
	return &ZhanLingExpRepo{db: db}
}

const zhanLingExpCols = "id, pid, type_id, COALESCE(type_name,''), turns, level, exp, free_reward_lv, premium_reward_lv, COALESCE(buy_premium,'false')"

func scanZhanLingExp(scan func(dest ...any) error) (*ZhanLingExpEntity, error) {
	row := &ZhanLingExpEntity{}
	var buy string
	if err := scan(&row.ID, &row.Pid, &row.TypeID, &row.TypeName, &row.Turns, &row.Level, &row.Exp,
		&row.FreeRewardLv, &row.PremiumRewardLv, &buy); err != nil {
		return nil, err
	}
	row.BuyPremium = parseBool(buy)
	return row, nil
}

func (r *ZhanLingExpRepo) GetByKeys(ctx context.Context, pid int64, typeID int32) (*ZhanLingExpEntity, error) {
	row, err := scanZhanLingExp(r.db.QueryRowContext(ctx,
		"SELECT "+zhanLingExpCols+" FROM p1001_zhan_ling_exp WHERE pid = ? AND type_id = ? ORDER BY id ASC LIMIT 1",
		pid, typeID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return row, err
}

// ListByPid returns all battle-pass exp rows of a player in id order.
func (r *ZhanLingExpRepo) ListByPid(ctx context.Context, pid int64) ([]*ZhanLingExpEntity, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT "+zhanLingExpCols+" FROM p1001_zhan_ling_exp WHERE pid = ? ORDER BY id ASC", pid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*ZhanLingExpEntity
	for rows.Next() {
		row, err := scanZhanLingExp(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *ZhanLingExpRepo) Insert(ctx context.Context, row *ZhanLingExpEntity) error {
	now := time.Now()
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO p1001_zhan_ling_exp (insert_time, update_time, pid, type_id, type_name, turns, level, exp, free_reward_lv, premium_reward_lv, buy_premium) VALUES (?,?,?,?,?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, row.TypeID, row.TypeName, row.Turns, row.Level, row.Exp,
		row.FreeRewardLv, row.PremiumRewardLv, boolStr(row.BuyPremium))
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		row.ID = id
	}
	return nil
}

func (r *ZhanLingExpRepo) Update(ctx context.Context, row *ZhanLingExpEntity) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE p1001_zhan_ling_exp SET update_time=?, turns=?, level=?, exp=?, free_reward_lv=?, premium_reward_lv=?, buy_premium=? WHERE id=?",
		nullTime(time.Now()), row.Turns, row.Level, row.Exp, row.FreeRewardLv, row.PremiumRewardLv,
		boolStr(row.BuyPremium), row.ID)
	return err
}

// ---------- p1002_zhan_ling_goal (Java ZhanLingGoal) ----------

// ZhanLingGoalEntity mirrors p1002_zhan_ling_goal.
type ZhanLingGoalEntity struct {
	ID               int64
	Pid              int64
	TypeID           int32
	TypeName         string
	Turns            int32
	TasksJSON        string
	PremiumTasksJSON string
	BuyPremium       bool
}

// ZhanLingGoalRepo provides CRUD for p1002_zhan_ling_goal.
type ZhanLingGoalRepo struct{ db *sql.DB }

func NewZhanLingGoalRepo(db *sql.DB) *ZhanLingGoalRepo {
	return &ZhanLingGoalRepo{db: db}
}

const zhanLingGoalCols = "id, pid, type_id, COALESCE(type_name,''), turns, COALESCE(tasks,'[]'), COALESCE(premium_tasks,'[]'), COALESCE(buy_premium,'false')"

func scanZhanLingGoal(scan func(dest ...any) error) (*ZhanLingGoalEntity, error) {
	row := &ZhanLingGoalEntity{}
	var buy string
	if err := scan(&row.ID, &row.Pid, &row.TypeID, &row.TypeName, &row.Turns,
		&row.TasksJSON, &row.PremiumTasksJSON, &buy); err != nil {
		return nil, err
	}
	row.BuyPremium = parseBool(buy)
	return row, nil
}

func (r *ZhanLingGoalRepo) GetByKeys(ctx context.Context, pid int64, typeID int32) (*ZhanLingGoalEntity, error) {
	row, err := scanZhanLingGoal(r.db.QueryRowContext(ctx,
		"SELECT "+zhanLingGoalCols+" FROM p1002_zhan_ling_goal WHERE pid = ? AND type_id = ? ORDER BY id ASC LIMIT 1",
		pid, typeID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return row, err
}

func (r *ZhanLingGoalRepo) Insert(ctx context.Context, row *ZhanLingGoalEntity) error {
	now := time.Now()
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO p1002_zhan_ling_goal (insert_time, update_time, pid, type_id, type_name, turns, tasks, premium_tasks, buy_premium) VALUES (?,?,?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, row.TypeID, row.TypeName, row.Turns, row.TasksJSON, row.PremiumTasksJSON,
		boolStr(row.BuyPremium))
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		row.ID = id
	}
	return nil
}

func (r *ZhanLingGoalRepo) Update(ctx context.Context, row *ZhanLingGoalEntity) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE p1002_zhan_ling_goal SET update_time=?, turns=?, tasks=?, premium_tasks=?, buy_premium=? WHERE id=?",
		nullTime(time.Now()), row.Turns, row.TasksJSON, row.PremiumTasksJSON, boolStr(row.BuyPremium), row.ID)
	return err
}
