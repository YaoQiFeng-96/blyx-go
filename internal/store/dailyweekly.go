package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---------- daily_task / weekly_task (Java module.dailyWeekly.model) ----------
//
// Both tables are one-to-one player rows with JSON list columns kept as raw
// strings here: day_point_reward/week_point_reward are JSON int arrays (Java
// List<Integer>), daily_tasks/weekly_tasks are JSON lists of Task
// {id, process, status}.

// DailyTask mirrors the `daily_task` table.
type DailyTask struct {
	Pid                int64
	DayPoints          int64
	DayPointRewardJSON string
	DailyTasksJSON     string
	DailyTime          time.Time
}

// DailyTaskRepo provides CRUD for the daily_task table.
type DailyTaskRepo struct{ db *sql.DB }

func NewDailyTaskRepo(db *sql.DB) *DailyTaskRepo { return &DailyTaskRepo{db: db} }

// Get returns the daily_task row of a player or (nil, nil).
func (r *DailyTaskRepo) Get(ctx context.Context, pid int64) (*DailyTask, error) {
	d := &DailyTask{}
	var daily sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, COALESCE(day_points,0), COALESCE(day_point_reward,'[]'), COALESCE(daily_tasks,'[]'), daily_time FROM daily_task WHERE pid = ? LIMIT 1", pid).
		Scan(&d.Pid, &d.DayPoints, &d.DayPointRewardJSON, &d.DailyTasksJSON, &daily)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d.DailyTime = timeVal(daily)
	return d, nil
}

// Insert inserts a daily_task row.
func (r *DailyTaskRepo) Insert(ctx context.Context, d *DailyTask) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO daily_task (insert_time, update_time, pid, day_points, day_point_reward, daily_tasks, daily_time) VALUES (?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), d.Pid, d.DayPoints, d.DayPointRewardJSON, d.DailyTasksJSON, nullTime(d.DailyTime))
	return err
}

// Update persists the mutable fields of a daily_task row.
func (r *DailyTaskRepo) Update(ctx context.Context, d *DailyTask) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE daily_task SET update_time=?, day_points=?, day_point_reward=?, daily_tasks=?, daily_time=? WHERE pid=?",
		nullTime(time.Now()), d.DayPoints, d.DayPointRewardJSON, d.DailyTasksJSON, nullTime(d.DailyTime), d.Pid)
	return err
}

// WeeklyTask mirrors the `weekly_task` table.
type WeeklyTask struct {
	Pid                 int64
	WeekPoints          int64
	WeekPointRewardJSON string
	WeeklyTasksJSON     string
	WeeklyTime          time.Time
}

// WeeklyTaskRepo provides CRUD for the weekly_task table.
type WeeklyTaskRepo struct{ db *sql.DB }

func NewWeeklyTaskRepo(db *sql.DB) *WeeklyTaskRepo { return &WeeklyTaskRepo{db: db} }

// Get returns the weekly_task row of a player or (nil, nil).
func (r *WeeklyTaskRepo) Get(ctx context.Context, pid int64) (*WeeklyTask, error) {
	w := &WeeklyTask{}
	var weekly sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, COALESCE(week_points,0), COALESCE(week_point_reward,'[]'), COALESCE(weekly_tasks,'[]'), weekly_time FROM weekly_task WHERE pid = ? LIMIT 1", pid).
		Scan(&w.Pid, &w.WeekPoints, &w.WeekPointRewardJSON, &w.WeeklyTasksJSON, &weekly)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	w.WeeklyTime = timeVal(weekly)
	return w, nil
}

// Insert inserts a weekly_task row.
func (r *WeeklyTaskRepo) Insert(ctx context.Context, w *WeeklyTask) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO weekly_task (insert_time, update_time, pid, week_points, week_point_reward, weekly_tasks, weekly_time) VALUES (?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), w.Pid, w.WeekPoints, w.WeekPointRewardJSON, w.WeeklyTasksJSON, nullTime(w.WeeklyTime))
	return err
}

// Update persists the mutable fields of a weekly_task row.
func (r *WeeklyTaskRepo) Update(ctx context.Context, w *WeeklyTask) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE weekly_task SET update_time=?, week_points=?, week_point_reward=?, weekly_tasks=?, weekly_time=? WHERE pid=?",
		nullTime(time.Now()), w.WeekPoints, w.WeekPointRewardJSON, w.WeeklyTasksJSON, nullTime(w.WeeklyTime), w.Pid)
	return err
}
