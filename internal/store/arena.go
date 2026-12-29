package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---------- arena_player (Java module.arena.model.ArenaPlayer) ----------

// ArenaPlayer mirrors the `arena_player` table.
type ArenaPlayer struct {
	Pid                 int64
	ChallengeNum        int32
	BuyNum              int32
	DailyTime           time.Time
	AutoRefreshTime     int64
	HandRefreshTime     int64
	CompetitorsJSON     string
	TemplateFighterJSON string // "" is stored as NULL like Java null
	Score               int64
}

// ArenaPlayerRepo provides CRUD for the arena_player table.
type ArenaPlayerRepo struct{ db *sql.DB }

func NewArenaPlayerRepo(db *sql.DB) *ArenaPlayerRepo { return &ArenaPlayerRepo{db: db} }

func (r *ArenaPlayerRepo) Get(ctx context.Context, pid int64) (*ArenaPlayer, error) {
	a := &ArenaPlayer{}
	var daily sql.NullTime
	err := r.db.QueryRowContext(ctx, `SELECT pid, COALESCE(challenge_num,0), COALESCE(buy_num,0),
		daily_time, COALESCE(auto_refresh_time,0), COALESCE(hand_refresh_time,0),
		COALESCE(competitors,'[]'), COALESCE(template_fighter,''), COALESCE(score,0)
		FROM arena_player WHERE pid = ? LIMIT 1`, pid).
		Scan(&a.Pid, &a.ChallengeNum, &a.BuyNum, &daily, &a.AutoRefreshTime, &a.HandRefreshTime,
			&a.CompetitorsJSON, &a.TemplateFighterJSON, &a.Score)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	a.DailyTime = timeVal(daily)
	if a.CompetitorsJSON == "" {
		a.CompetitorsJSON = "[]"
	}
	return a, nil
}

func (r *ArenaPlayerRepo) Insert(ctx context.Context, a *ArenaPlayer) error {
	now := time.Now()
	var tpl any
	if a.TemplateFighterJSON != "" {
		tpl = a.TemplateFighterJSON
	}
	if a.CompetitorsJSON == "" {
		a.CompetitorsJSON = "[]"
	}
	_, err := r.db.ExecContext(ctx, `INSERT INTO arena_player
		(insert_time, update_time, pid, challenge_num, buy_num, daily_time, auto_refresh_time,
		 hand_refresh_time, competitors, template_fighter, score)
		VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		nullTime(now), nullTime(now), a.Pid, a.ChallengeNum, a.BuyNum, nullTime(a.DailyTime),
		a.AutoRefreshTime, a.HandRefreshTime, a.CompetitorsJSON, tpl, a.Score)
	return err
}

func (r *ArenaPlayerRepo) Update(ctx context.Context, a *ArenaPlayer) error {
	var tpl any
	if a.TemplateFighterJSON != "" {
		tpl = a.TemplateFighterJSON
	}
	_, err := r.db.ExecContext(ctx, `UPDATE arena_player SET
		update_time=?, challenge_num=?, buy_num=?, daily_time=?, auto_refresh_time=?,
		hand_refresh_time=?, competitors=?, template_fighter=?, score=? WHERE pid=?`,
		nullTime(time.Now()), a.ChallengeNum, a.BuyNum, nullTime(a.DailyTime), a.AutoRefreshTime,
		a.HandRefreshTime, a.CompetitorsJSON, tpl, a.Score, a.Pid)
	return err
}

// ---------- arena_record (Java module.arena.model.ArenaRecord) ----------

// ArenaRecord mirrors the `arena_record` table.
type ArenaRecord struct {
	ID         int64
	Pid        int64
	OtherPid   int64
	OtherNick  string
	Head       string
	BattleTime int64
	Result     int32
	Score      int32
}

// ArenaRecordRepo reads/writes arena_record rows (OneToManyService).
type ArenaRecordRepo struct{ db *sql.DB }

func NewArenaRecordRepo(db *sql.DB) *ArenaRecordRepo { return &ArenaRecordRepo{db: db} }

func (r *ArenaRecordRepo) ListByPid(ctx context.Context, pid int64) ([]*ArenaRecord, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, pid, COALESCE(other_pid,0), COALESCE(other_nick,''),
		COALESCE(head,''), COALESCE(battle_time,0), COALESCE(result,0), COALESCE(score,0)
		FROM arena_record WHERE pid = ? ORDER BY id`, pid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*ArenaRecord
	for rows.Next() {
		a := &ArenaRecord{}
		if err := rows.Scan(&a.ID, &a.Pid, &a.OtherPid, &a.OtherNick, &a.Head, &a.BattleTime, &a.Result, &a.Score); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *ArenaRecordRepo) Insert(ctx context.Context, a *ArenaRecord) error {
	now := time.Now()
	res, err := r.db.ExecContext(ctx, `INSERT INTO arena_record
		(insert_time, update_time, pid, other_pid, other_nick, head, battle_time, result, score)
		VALUES (?,?,?,?,?,?,?,?,?)`,
		nullTime(now), nullTime(now), a.Pid, a.OtherPid, a.OtherNick, a.Head, a.BattleTime, a.Result, a.Score)
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		a.ID = id
	}
	return nil
}
