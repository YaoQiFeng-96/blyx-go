package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---------- golden_pig (Java module.goldenpig.model.GoldenPig) ----------
//
// One row per pid (primary key pid).

// GoldenPig mirrors the `golden_pig` table.
type GoldenPig struct {
	Pid          int64
	MaxStage     int32
	ChallengeNum int32
	DailyTime    time.Time
	InitTicket   bool
}

// GoldenPigRepo provides CRUD for the golden_pig table.
type GoldenPigRepo struct{ db *sql.DB }

func NewGoldenPigRepo(db *sql.DB) *GoldenPigRepo { return &GoldenPigRepo{db: db} }

// Get returns the golden_pig row of a player or (nil, nil).
func (r *GoldenPigRepo) Get(ctx context.Context, pid int64) (*GoldenPig, error) {
	row := &GoldenPig{}
	var daily sql.NullTime
	var initTicket string
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, COALESCE(max_stage,0), COALESCE(challenge_num,0), daily_time, COALESCE(init_ticket,'false') FROM golden_pig WHERE pid = ? LIMIT 1",
		pid).
		Scan(&row.Pid, &row.MaxStage, &row.ChallengeNum, &daily, &initTicket)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row.DailyTime = timeVal(daily)
	row.InitTicket = parseBool(initTicket)
	return row, nil
}

// Insert inserts a golden_pig row (Java createWhenNull + insert).
func (r *GoldenPigRepo) Insert(ctx context.Context, row *GoldenPig) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO golden_pig (insert_time, update_time, pid, max_stage, challenge_num, daily_time, init_ticket) VALUES (?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, row.MaxStage, row.ChallengeNum, nullTime(row.DailyTime), boolStr(row.InitTicket))
	return err
}

// Update persists the mutable fields of a golden_pig row.
func (r *GoldenPigRepo) Update(ctx context.Context, row *GoldenPig) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE golden_pig SET update_time=?, max_stage=?, challenge_num=?, daily_time=?, init_ticket=? WHERE pid=?",
		nullTime(time.Now()), row.MaxStage, row.ChallengeNum, nullTime(row.DailyTime), boolStr(row.InitTicket), row.Pid)
	return err
}
