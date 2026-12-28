package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---------- dungeon (Java module.dungeon.model.Dungeon) ----------

// Dungeon mirrors the `dungeon` table.
type Dungeon struct {
	Pid                int64
	NormalDungeonsJSON string
	DailyTime          time.Time
}

// DungeonRepo provides CRUD for the dungeon table.
type DungeonRepo struct{ db *sql.DB }

func NewDungeonRepo(db *sql.DB) *DungeonRepo { return &DungeonRepo{db: db} }

// Get returns the dungeon row of a player or (nil, nil).
func (r *DungeonRepo) Get(ctx context.Context, pid int64) (*Dungeon, error) {
	row := &Dungeon{}
	var daily sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, COALESCE(normal_dungeons,'[]'), daily_time FROM dungeon WHERE pid = ? LIMIT 1",
		pid).
		Scan(&row.Pid, &row.NormalDungeonsJSON, &daily)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row.DailyTime = timeVal(daily)
	return row, nil
}

// Insert inserts a dungeon row (Java createWhenNull + insert).
func (r *DungeonRepo) Insert(ctx context.Context, row *Dungeon) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO dungeon (insert_time, update_time, pid, normal_dungeons, daily_time) VALUES (?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, row.NormalDungeonsJSON, nullTime(row.DailyTime))
	return err
}

// Update persists the mutable fields of a dungeon row.
func (r *DungeonRepo) Update(ctx context.Context, row *Dungeon) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE dungeon SET update_time=?, normal_dungeons=?, daily_time=? WHERE pid=?",
		nullTime(time.Now()), row.NormalDungeonsJSON, nullTime(row.DailyTime), row.Pid)
	return err
}
