package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---------- tower (Java module.tower.model.Tower) ----------

// Tower mirrors the `tower` table.
type Tower struct {
	Pid           int64
	NormalLayer   int32
	StrengthLayer int32
	AgilityLayer  int32
	WisdomLayer   int32
	DailyTime     time.Time
}

// TowerRepo provides CRUD for the tower table.
type TowerRepo struct{ db *sql.DB }

func NewTowerRepo(db *sql.DB) *TowerRepo { return &TowerRepo{db: db} }

// Get returns the tower row of a player or (nil, nil).
func (r *TowerRepo) Get(ctx context.Context, pid int64) (*Tower, error) {
	row := &Tower{}
	var daily sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, COALESCE(normal_layer,0), COALESCE(strength_layer,0), COALESCE(agility_layer,0), "+
			"COALESCE(wisdom_layer,0), daily_time FROM tower WHERE pid = ? LIMIT 1",
		pid).
		Scan(&row.Pid, &row.NormalLayer, &row.StrengthLayer, &row.AgilityLayer, &row.WisdomLayer, &daily)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row.DailyTime = timeVal(daily)
	return row, nil
}

// Insert inserts a tower row (Java createWhenNull + insert).
func (r *TowerRepo) Insert(ctx context.Context, row *Tower) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO tower (insert_time, update_time, pid, normal_layer, strength_layer, agility_layer, wisdom_layer, daily_time) "+
			"VALUES (?,?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, row.NormalLayer, row.StrengthLayer, row.AgilityLayer,
		row.WisdomLayer, nullTime(row.DailyTime))
	return err
}

// Update persists the mutable fields of a tower row.
func (r *TowerRepo) Update(ctx context.Context, row *Tower) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE tower SET update_time=?, normal_layer=?, strength_layer=?, agility_layer=?, wisdom_layer=?, daily_time=? WHERE pid=?",
		nullTime(time.Now()), row.NormalLayer, row.StrengthLayer, row.AgilityLayer, row.WisdomLayer,
		nullTime(row.DailyTime), row.Pid)
	return err
}
