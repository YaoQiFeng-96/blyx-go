package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---------- village (Java module.villagedefense.model.Village) ----------

// Village mirrors the `village` table.
type Village struct {
	Pid            int64
	Level          int32
	ChallengeTimes int32
	Round          int32
	Point          int64
	DailyTime      time.Time
}

// VillageRepo provides CRUD for the village table.
type VillageRepo struct{ db *sql.DB }

func NewVillageRepo(db *sql.DB) *VillageRepo { return &VillageRepo{db: db} }

// Get returns the village row of a player or (nil, nil).
func (r *VillageRepo) Get(ctx context.Context, pid int64) (*Village, error) {
	row := &Village{}
	var daily sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, COALESCE(level,0), COALESCE(challenge_times,0), COALESCE(round,0), COALESCE(point,0), daily_time FROM village WHERE pid = ? LIMIT 1",
		pid).
		Scan(&row.Pid, &row.Level, &row.ChallengeTimes, &row.Round, &row.Point, &daily)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row.DailyTime = timeVal(daily)
	return row, nil
}

// Insert inserts a village row (Java createWhenNull + insert).
func (r *VillageRepo) Insert(ctx context.Context, row *Village) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO village (insert_time, update_time, pid, level, challenge_times, round, point, daily_time) VALUES (?,?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, row.Level, row.ChallengeTimes, row.Round, row.Point, nullTime(row.DailyTime))
	return err
}

// Update persists the mutable fields of a village row.
func (r *VillageRepo) Update(ctx context.Context, row *Village) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE village SET update_time=?, level=?, challenge_times=?, round=?, point=?, daily_time=? WHERE pid=?",
		nullTime(time.Now()), row.Level, row.ChallengeTimes, row.Round, row.Point, nullTime(row.DailyTime), row.Pid)
	return err
}

// ---------- village_system (Java module.villagedefense.model.VillageSystem) ----------

// VillageSystem mirrors the `village_system` table.
type VillageSystem struct {
	ServerID      int32
	Round         int32
	NextResetTime time.Time
}

// VillageSystemRepo provides CRUD for the global village_system table.
type VillageSystemRepo struct{ db *sql.DB }

func NewVillageSystemRepo(db *sql.DB) *VillageSystemRepo {
	return &VillageSystemRepo{db: db}
}

// Get returns the village_system row of a server or (nil, nil).
func (r *VillageSystemRepo) Get(ctx context.Context, serverID int32) (*VillageSystem, error) {
	row := &VillageSystem{}
	var next sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT server_id, COALESCE(round,0), next_reset_time FROM village_system WHERE server_id = ? LIMIT 1",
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

// Insert inserts a village_system row.
func (r *VillageSystemRepo) Insert(ctx context.Context, row *VillageSystem) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO village_system (insert_time, update_time, server_id, round, next_reset_time) VALUES (?,?,?,?,?)",
		nullTime(now), nullTime(now), row.ServerID, row.Round, nullTime(row.NextResetTime))
	return err
}

// Update persists round/next_reset_time of a village_system row.
func (r *VillageSystemRepo) Update(ctx context.Context, row *VillageSystem) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE village_system SET update_time=?, round=?, next_reset_time=? WHERE server_id=?",
		nullTime(time.Now()), row.Round, nullTime(row.NextResetTime), row.ServerID)
	return err
}

// ---------- village_YYYYMM (Java pojo...log.village.VillageLog) ----------

// VillageLog mirrors VillageLog (NumberThingLog). The Java @LogTable name is
// "village" so the monthly table is village_YYYYMM.
type VillageLog struct {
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

// VillageLogRepo inserts village_YYYYMM rows into the log database.
type VillageLogRepo struct {
	db *sql.DB
}

func NewVillageLogRepo(db *sql.DB) *VillageLogRepo {
	if db == nil {
		return nil
	}
	return &VillageLogRepo{db: db}
}

// Insert writes logs into the monthly table of log.Time (created on demand).
func (r *VillageLogRepo) Insert(ctx context.Context, logs []VillageLog) error {
	if r == nil || r.db == nil || len(logs) == 0 {
		return nil
	}
	table := "village_" + logs[0].Time.Format("200601")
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

func (r *VillageLogRepo) insertRows(ctx context.Context, table string, logs []VillageLog) error {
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

func (r *VillageLogRepo) createTable(ctx context.Context, table string) error {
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
	) ENGINE=InnoDB AUTO_INCREMENT=400000001 DEFAULT CHARSET=utf8mb4 COMMENT='村庄积分日志表'`)
	return err
}
