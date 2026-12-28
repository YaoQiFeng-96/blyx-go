package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---------- privilege_normal (Java module.privilegenormal.model.PrivilegeNormal) ----------
//
// One row per pid (primary key pid). datas is a JSON object
// {privilegeId: {id, rewarded, endTime}} (Java Gson
// Map<Integer, PrivilegeNormalData>).

// PrivilegeNormal mirrors the `privilege_normal` table.
type PrivilegeNormal struct {
	Pid       int64
	DailyTime time.Time
	ExpPool   int64
	DatasJSON string
}

// PrivilegeNormalRepo provides CRUD for the privilege_normal table.
type PrivilegeNormalRepo struct{ db *sql.DB }

func NewPrivilegeNormalRepo(db *sql.DB) *PrivilegeNormalRepo { return &PrivilegeNormalRepo{db: db} }

// Get returns the privilege_normal row of a player or (nil, nil).
func (r *PrivilegeNormalRepo) Get(ctx context.Context, pid int64) (*PrivilegeNormal, error) {
	row := &PrivilegeNormal{}
	var daily sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, daily_time, COALESCE(exp_pool,0), COALESCE(datas,'') FROM privilege_normal WHERE pid = ? LIMIT 1",
		pid).
		Scan(&row.Pid, &daily, &row.ExpPool, &row.DatasJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row.DailyTime = timeVal(daily)
	return row, nil
}

// Insert inserts a privilege_normal row (Java createWhenNull + insert).
func (r *PrivilegeNormalRepo) Insert(ctx context.Context, row *PrivilegeNormal) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO privilege_normal (insert_time, update_time, pid, daily_time, exp_pool, datas) VALUES (?,?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, nullTime(row.DailyTime), row.ExpPool, row.DatasJSON)
	return err
}

// Update persists the mutable fields of a privilege_normal row.
func (r *PrivilegeNormalRepo) Update(ctx context.Context, row *PrivilegeNormal) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE privilege_normal SET update_time=?, daily_time=?, exp_pool=?, datas=? WHERE pid=?",
		nullTime(time.Now()), nullTime(row.DailyTime), row.ExpPool, row.DatasJSON, row.Pid)
	return err
}
