package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---------- achievement (Java module.achievement.model.Achievement) ----------
//
// One-to-one player row: point is the achievement point total, task_map is a
// JSON object {taskId: Task{id, process, status}} (Java Map<Integer, Task>),
// over_tasks is a JSON int array of claimed task ids (Java Set<Integer>),
// point_reward_id is the last claimed AchievementPoints id.

// Achievement mirrors the `achievement` table.
type Achievement struct {
	Pid           int64
	Point         int64
	TaskMapJSON   string
	OverTasksJSON string
	PointRewardID int32
}

// AchievementRepo provides CRUD for the achievement table.
type AchievementRepo struct{ db *sql.DB }

func NewAchievementRepo(db *sql.DB) *AchievementRepo { return &AchievementRepo{db: db} }

// Get returns the achievement row of a player or (nil, nil).
func (r *AchievementRepo) Get(ctx context.Context, pid int64) (*Achievement, error) {
	a := &Achievement{}
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, COALESCE(point,0), COALESCE(task_map,'{}'), COALESCE(over_tasks,'[]'), COALESCE(point_reward_id,0) FROM achievement WHERE pid = ? LIMIT 1", pid).
		Scan(&a.Pid, &a.Point, &a.TaskMapJSON, &a.OverTasksJSON, &a.PointRewardID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return a, nil
}

// Insert inserts an achievement row.
func (r *AchievementRepo) Insert(ctx context.Context, a *Achievement) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO achievement (insert_time, update_time, pid, point, task_map, over_tasks, point_reward_id) VALUES (?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), a.Pid, a.Point, a.TaskMapJSON, a.OverTasksJSON, a.PointRewardID)
	return err
}

// Update persists the mutable fields of an achievement row.
func (r *AchievementRepo) Update(ctx context.Context, a *Achievement) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE achievement SET update_time=?, point=?, task_map=?, over_tasks=?, point_reward_id=? WHERE pid=?",
		nullTime(time.Now()), a.Point, a.TaskMapJSON, a.OverTasksJSON, a.PointRewardID, a.Pid)
	return err
}
