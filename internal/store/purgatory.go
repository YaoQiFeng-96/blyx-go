package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---------- purgatory (Java module.purgatory.model.Purgatory) ----------

// Purgatory mirrors the `purgatory` table.
type Purgatory struct {
	Pid         int64
	Round       int32
	Level       int32
	AttrsJSON   string
	FreeTimes   int32
	PlusTimes   int32
	RefineTimes int32
	DailyTime   time.Time
	Points      int64
}

// PurgatoryRepo provides CRUD for the purgatory table.
type PurgatoryRepo struct{ db *sql.DB }

func NewPurgatoryRepo(db *sql.DB) *PurgatoryRepo { return &PurgatoryRepo{db: db} }

// Get returns the purgatory row of a player or (nil, nil).
func (r *PurgatoryRepo) Get(ctx context.Context, pid int64) (*Purgatory, error) {
	row := &Purgatory{}
	var daily sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, COALESCE(round,0), COALESCE(level,0), COALESCE(attrs,''), COALESCE(free_times,0), "+
			"COALESCE(plus_times,0), COALESCE(refine_times,0), daily_time, COALESCE(points,0) "+
			"FROM purgatory WHERE pid = ? LIMIT 1",
		pid).
		Scan(&row.Pid, &row.Round, &row.Level, &row.AttrsJSON, &row.FreeTimes,
			&row.PlusTimes, &row.RefineTimes, &daily, &row.Points)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row.DailyTime = timeVal(daily)
	return row, nil
}

// Insert inserts a purgatory row (Java createWhenNull + insert).
func (r *PurgatoryRepo) Insert(ctx context.Context, row *Purgatory) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO purgatory (insert_time, update_time, pid, round, level, attrs, free_times, plus_times, refine_times, daily_time, points) "+
			"VALUES (?,?,?,?,?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, row.Round, row.Level, row.AttrsJSON,
		row.FreeTimes, row.PlusTimes, row.RefineTimes, nullTime(row.DailyTime), row.Points)
	return err
}

// Update persists the mutable fields of a purgatory row.
func (r *PurgatoryRepo) Update(ctx context.Context, row *Purgatory) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE purgatory SET update_time=?, round=?, level=?, attrs=?, free_times=?, plus_times=?, refine_times=?, daily_time=?, points=? WHERE pid=?",
		nullTime(time.Now()), row.Round, row.Level, row.AttrsJSON, row.FreeTimes,
		row.PlusTimes, row.RefineTimes, nullTime(row.DailyTime), row.Points, row.Pid)
	return err
}

// ---------- purgatory_system (Java AbsDungeonSystemEntity) ----------

// PurgatorySystem mirrors the global purgatory_system table.
type PurgatorySystem struct {
	ServerID      int32
	Round         int32
	NextResetTime time.Time
}

// PurgatorySystemRepo provides CRUD for the global purgatory_system table.
type PurgatorySystemRepo struct{ db *sql.DB }

func NewPurgatorySystemRepo(db *sql.DB) *PurgatorySystemRepo {
	return &PurgatorySystemRepo{db: db}
}

// Get returns the purgatory_system row of a server or (nil, nil).
func (r *PurgatorySystemRepo) Get(ctx context.Context, serverID int32) (*PurgatorySystem, error) {
	row := &PurgatorySystem{}
	var next sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT server_id, COALESCE(round,0), next_reset_time FROM purgatory_system WHERE server_id = ? LIMIT 1",
		serverID).
		Scan(&row.ServerID, &row.Round, &next)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row.NextResetTime = timeVal(next)
	return row, nil
}

// Insert inserts a purgatory_system row.
func (r *PurgatorySystemRepo) Insert(ctx context.Context, row *PurgatorySystem) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO purgatory_system (insert_time, update_time, server_id, round, next_reset_time) VALUES (?,?,?,?,?)",
		nullTime(now), nullTime(now), row.ServerID, row.Round, nullTime(row.NextResetTime))
	return err
}

// Update persists round/next_reset_time of a purgatory_system row.
func (r *PurgatorySystemRepo) Update(ctx context.Context, row *PurgatorySystem) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE purgatory_system SET update_time=?, round=?, next_reset_time=? WHERE server_id=?",
		nullTime(time.Now()), row.Round, nullTime(row.NextResetTime), row.ServerID)
	return err
}

// ---------- purgatory_points_log_YYYYMM (Java PurgatoryPointsLog) ----------

// PurgatoryLog mirrors PurgatoryPointsLog (NumberThingLog). The Java @LogTable
// name is "purgatory_points_log" so the monthly table is
// purgatory_points_log_YYYYMM.
type PurgatoryLog struct {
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

// PurgatoryLogRepo inserts purgatory_points_log_YYYYMM rows into the log DB.
type PurgatoryLogRepo struct {
	db *sql.DB
}

func NewPurgatoryLogRepo(db *sql.DB) *PurgatoryLogRepo {
	if db == nil {
		return nil
	}
	return &PurgatoryLogRepo{db: db}
}

// Insert writes logs into the monthly table of log.Time (created on demand).
func (r *PurgatoryLogRepo) Insert(ctx context.Context, logs []PurgatoryLog) error {
	if r == nil || r.db == nil || len(logs) == 0 {
		return nil
	}
	table := "purgatory_points_log_" + logs[0].Time.Format("200601")
	if err := r.insertRows(ctx, table, logs); err != nil {
		if !IsNoSuchTable(err) {
			return err
		}
		if cerr := r.createTable(ctx, table); cerr != nil {
			return cerr
		}
		return r.insertRows(ctx, table, logs)
	}
	return nil
}

func (r *PurgatoryLogRepo) insertRows(ctx context.Context, table string, logs []PurgatoryLog) error {
	now := time.Now()
	for i := range logs {
		l := &logs[i]
		_, err := r.db.ExecContext(ctx, `INSERT INTO `+table+`
			(insert_time, update_time, owner_id, owner_name, thing_id, thing_name, delta, curr,
			 game_cause, game_cause_text, time, remark)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
			nullTime(now), nullTime(now), l.OwnerID, l.OwnerName, l.ThingID, l.ThingName,
			l.Delta, l.Curr, l.GameCause, l.GameCauseText, nullTime(l.Time), l.Remark)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *PurgatoryLogRepo) createTable(ctx context.Context, table string) error {
	_, err := r.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS `+table+` (
		insert_time datetime DEFAULT NULL COMMENT '插入时间',
		update_time datetime DEFAULT NULL COMMENT '更新时间',
		id bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
		owner_id bigint DEFAULT '0' COMMENT '持有者ID',
		owner_name varchar(255) DEFAULT '' COMMENT '持有者名字',
		thing_id int DEFAULT '0' COMMENT '物品标识',
		thing_name varchar(255) DEFAULT '' COMMENT '物品名称',
		delta bigint DEFAULT '0' COMMENT '变化量',
		curr bigint DEFAULT '0' COMMENT '变化后的当前量',
		game_cause int DEFAULT '0' COMMENT '游戏事件',
		game_cause_text varchar(255) DEFAULT '' COMMENT '游戏事件',
		time datetime DEFAULT NULL COMMENT '发生时间',
		remark varchar(255) DEFAULT '' COMMENT '备注信息',
		PRIMARY KEY (id)
	) ENGINE=InnoDB AUTO_INCREMENT=400000001 DEFAULT CHARSET=utf8mb4 COMMENT='炼狱积分日志表'`)
	return err
}
