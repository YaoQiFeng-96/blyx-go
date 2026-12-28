package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---------- ranker (Java module.rank.model.Ranker) ----------

// Ranker mirrors the `ranker` table (one row per rank type + entity).
type Ranker struct {
	ID        string
	RankType  int32
	RankDesc  string
	EntityID  int64
	Name      string
	Score     int64
	SubScore  int64
	Time      int64
	InsertAt  time.Time
	UpdateAt  time.Time
}

// RankerRepo provides CRUD for the ranker table.
type RankerRepo struct{ db *sql.DB }

func NewRankerRepo(db *sql.DB) *RankerRepo { return &RankerRepo{db: db} }

// GetByID returns the ranker row by id or (nil, nil).
func (r *RankerRepo) GetByID(ctx context.Context, id string) (*Ranker, error) {
	row := &Ranker{}
	err := r.db.QueryRowContext(ctx,
		"SELECT id, COALESCE(rank_type,0), COALESCE(rank_desc,''), COALESCE(entity_id,0), COALESCE(name,''), COALESCE(score,0), COALESCE(sub_score,0), COALESCE(time,0) FROM ranker WHERE id = ? LIMIT 1",
		id).Scan(&row.ID, &row.RankType, &row.RankDesc, &row.EntityID, &row.Name, &row.Score, &row.SubScore, &row.Time)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return row, nil
}

// ListByRankType returns all rankers of one rank type in DB order.
func (r *RankerRepo) ListByRankType(ctx context.Context, rankType int32) ([]*Ranker, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT id, COALESCE(rank_type,0), COALESCE(rank_desc,''), COALESCE(entity_id,0), COALESCE(name,''), COALESCE(score,0), COALESCE(sub_score,0), COALESCE(time,0) FROM ranker WHERE rank_type = ?",
		rankType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Ranker
	for rows.Next() {
		row := &Ranker{}
		if err := rows.Scan(&row.ID, &row.RankType, &row.RankDesc, &row.EntityID, &row.Name, &row.Score, &row.SubScore, &row.Time); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// Insert inserts a ranker row.
func (r *RankerRepo) Insert(ctx context.Context, row *Ranker) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO ranker (insert_time, update_time, id, rank_type, rank_desc, entity_id, name, score, sub_score, time) VALUES (?,?,?,?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), row.ID, row.RankType, row.RankDesc, row.EntityID, row.Name, row.Score, row.SubScore, row.Time)
	return err
}

// Update persists the mutable fields of a ranker row.
func (r *RankerRepo) Update(ctx context.Context, row *Ranker) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE ranker SET update_time=?, score=?, sub_score=?, time=? WHERE id=?",
		nullTime(time.Now()), row.Score, row.SubScore, row.Time, row.ID)
	return err
}

// DeleteByIDs deletes the given ranker rows.
func (r *RankerRepo) DeleteByIDs(ctx context.Context, ids []string) error {
	for _, id := range ids {
		if _, err := r.db.ExecContext(ctx, "DELETE FROM ranker WHERE id = ?", id); err != nil {
			return err
		}
	}
	return nil
}

// ---------- rank_reward (Java module.rank.model.RankReward) ----------

// RankReward mirrors the `rank_reward` table (one row per rank type).
type RankReward struct {
	Type            int32
	Name            string
	RewardID        int32
	MaxScore        int64
	FirstReachsJSON string
	InsertAt        time.Time
	UpdateAt        time.Time
}

// RankRewardRepo provides CRUD for the rank_reward table.
type RankRewardRepo struct{ db *sql.DB }

func NewRankRewardRepo(db *sql.DB) *RankRewardRepo { return &RankRewardRepo{db: db} }

// Get returns the rank_reward row of one rank type or (nil, nil).
func (r *RankRewardRepo) Get(ctx context.Context, typ int32) (*RankReward, error) {
	row := &RankReward{}
	err := r.db.QueryRowContext(ctx,
		"SELECT type, COALESCE(name,''), COALESCE(reward_id,0), COALESCE(max_score,0), COALESCE(first_reachs,'') FROM rank_reward WHERE type = ? LIMIT 1",
		typ).Scan(&row.Type, &row.Name, &row.RewardID, &row.MaxScore, &row.FirstReachsJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return row, nil
}

// Insert inserts a rank_reward row.
func (r *RankRewardRepo) Insert(ctx context.Context, row *RankReward) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO rank_reward (insert_time, update_time, type, name, reward_id, max_score, first_reachs) VALUES (?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Type, row.Name, row.RewardID, row.MaxScore, row.FirstReachsJSON)
	return err
}

// Update persists the mutable fields of a rank_reward row (name is readonly).
func (r *RankRewardRepo) Update(ctx context.Context, row *RankReward) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE rank_reward SET update_time=?, reward_id=?, max_score=?, first_reachs=? WHERE type=?",
		nullTime(time.Now()), row.RewardID, row.MaxScore, row.FirstReachsJSON, row.Type)
	return err
}

// ---------- rank_player (Java module.rank.model.RankPlayer) ----------

// RankPlayer mirrors the `rank_player` table (one row per player).
type RankPlayer struct {
	Pid             int64
	TypeRewardsJSON string
}

// RankPlayerRepo provides CRUD for the rank_player table.
type RankPlayerRepo struct{ db *sql.DB }

func NewRankPlayerRepo(db *sql.DB) *RankPlayerRepo { return &RankPlayerRepo{db: db} }

// Get returns the rank_player row of a player or (nil, nil).
func (r *RankPlayerRepo) Get(ctx context.Context, pid int64) (*RankPlayer, error) {
	row := &RankPlayer{}
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, COALESCE(type_rewards,'') FROM rank_player WHERE pid = ? LIMIT 1",
		pid).Scan(&row.Pid, &row.TypeRewardsJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return row, nil
}

// Insert inserts a rank_player row.
func (r *RankPlayerRepo) Insert(ctx context.Context, row *RankPlayer) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO rank_player (insert_time, update_time, pid, type_rewards) VALUES (?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, row.TypeRewardsJSON)
	return err
}

// Update persists type_rewards of a rank_player row.
func (r *RankPlayerRepo) Update(ctx context.Context, row *RankPlayer) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE rank_player SET update_time=?, type_rewards=? WHERE pid=?",
		nullTime(time.Now()), row.TypeRewardsJSON, row.Pid)
	return err
}

// ---------- x1_4_log.player_fighting_log_YYYYMM ----------
//
// PlayerFightingLog mirrors pojo.xiugou.x1.pojo.log.player.PlayerFightingLog
// written by PlayerService.listen(MainlineFormationChangeEvent) through
// PlayerLogger.insertFightingLog (monthly table created on demand).

// PlayerFightingLog is one player fighting change log row.
type PlayerFightingLog struct {
	OwnerID       int64
	OwnerName     string
	ThingID       int32
	ThingName     string
	Delta         int64
	Curr          int64
	GameCause     int32
	GameCauseText string
	Time          time.Time
	Remark        string
}

// PlayerFightingLogRepo writes player_fighting_log_YYYYMM rows.
type PlayerFightingLogRepo struct{ db *sql.DB }

func NewPlayerFightingLogRepo(db *sql.DB) *PlayerFightingLogRepo {
	if db == nil {
		return nil
	}
	return &PlayerFightingLogRepo{db: db}
}

// Insert writes l into the monthly table of l.Time (created on demand).
func (r *PlayerFightingLogRepo) Insert(ctx context.Context, l *PlayerFightingLog) error {
	if r == nil || r.db == nil || l == nil {
		return nil
	}
	table := "player_fighting_log_" + l.Time.Format("200601")
	if err := r.insertRow(ctx, table, l); err != nil {
		if !IsNoSuchTable(err) {
			return err
		}
		if cerr := r.createTable(ctx, table); cerr != nil {
			return cerr
		}
		return r.insertRow(ctx, table, l)
	}
	return nil
}

func (r *PlayerFightingLogRepo) insertRow(ctx context.Context, table string, l *PlayerFightingLog) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx, `INSERT INTO `+table+`
		(insert_time, update_time, owner_id, owner_name, thing_id, thing_name, delta, curr, game_cause, game_cause_text, time, remark)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		nullTime(now), nullTime(now), l.OwnerID, l.OwnerName, l.ThingID, l.ThingName, l.Delta, l.Curr,
		l.GameCause, l.GameCauseText, nullTime(l.Time), l.Remark)
	return err
}

func (r *PlayerFightingLogRepo) createTable(ctx context.Context, table string) error {
	_, err := r.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS `+table+` (
		insert_time datetime DEFAULT NULL COMMENT '????',
		update_time datetime DEFAULT NULL COMMENT '????',
		id bigint NOT NULL AUTO_INCREMENT COMMENT '??ID',
		owner_id bigint DEFAULT '0' COMMENT '???ID',
		owner_name varchar(255) DEFAULT '' COMMENT '?????',
		thing_id int DEFAULT '0' COMMENT '????',
		thing_name varchar(255) DEFAULT '' COMMENT '????',
		delta bigint DEFAULT '0' COMMENT '???',
		curr bigint DEFAULT '0' COMMENT '???????',
		game_cause int DEFAULT '0' COMMENT '????',
		game_cause_text varchar(255) DEFAULT '' COMMENT '????',
		time datetime DEFAULT NULL COMMENT '????',
		remark varchar(255) DEFAULT '' COMMENT '????',
		PRIMARY KEY (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}
