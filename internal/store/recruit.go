package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---------- recruit (Java module.recruit.model.Recruit) ----------
//
// One row per pid (primary key pid). recruit_data is the Gson JSON array of
// RecruitData (identity/fragment/weight/score/multiple/crit/take); draw_nums
// is the Gson JSON map of drawId -> drawn count; stage_up_weight is char(5)
// "true"/"false".

// Recruit mirrors the `recruit` table.
type Recruit struct {
	Pid             int64
	Points          int64
	RecruitNum      int32
	Stage           int32
	StageNum        int32
	StageUpWeight   bool
	RecruitDataJSON string
	DiscountNum     int32
	AdFreeNum       int32
	Multiple        int32
	DailyTime       time.Time
	LastRefreshTime int64
	DrawNumsJSON    string
	TodayRecruit    int32
	HandRefresh     int32
}

// RecruitRepo provides CRUD for the recruit table.
type RecruitRepo struct{ db *sql.DB }

func NewRecruitRepo(db *sql.DB) *RecruitRepo { return &RecruitRepo{db: db} }

// Get returns the recruit row of a player or (nil, nil).
func (r *RecruitRepo) Get(ctx context.Context, pid int64) (*Recruit, error) {
	row := &Recruit{}
	var stageUpWeight string
	var daily sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, COALESCE(points,0), COALESCE(recruit_num,0), COALESCE(stage,0), COALESCE(stage_num,0), "+
			"COALESCE(stage_up_weight,'false'), COALESCE(recruit_data,''), COALESCE(discount_num,0), "+
			"COALESCE(ad_free_num,0), COALESCE(multiple,0), daily_time, COALESCE(last_refresh_time,0), "+
			"COALESCE(draw_nums,''), COALESCE(today_recruit,0), COALESCE(hand_refresh,0) "+
			"FROM recruit WHERE pid = ? LIMIT 1",
		pid).
		Scan(&row.Pid, &row.Points, &row.RecruitNum, &row.Stage, &row.StageNum,
			&stageUpWeight, &row.RecruitDataJSON, &row.DiscountNum,
			&row.AdFreeNum, &row.Multiple, &daily, &row.LastRefreshTime,
			&row.DrawNumsJSON, &row.TodayRecruit, &row.HandRefresh)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row.StageUpWeight = parseBool(stageUpWeight)
	row.DailyTime = timeVal(daily)
	return row, nil
}

// Insert inserts a recruit row (Java createWhenNull + insert).
func (r *RecruitRepo) Insert(ctx context.Context, row *Recruit) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO recruit (insert_time, update_time, pid, points, recruit_num, stage, stage_num, stage_up_weight, "+
			"recruit_data, discount_num, ad_free_num, multiple, daily_time, last_refresh_time, draw_nums, today_recruit, hand_refresh) "+
			"VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, row.Points, row.RecruitNum, row.Stage, row.StageNum,
		boolStr(row.StageUpWeight), row.RecruitDataJSON, row.DiscountNum, row.AdFreeNum, row.Multiple,
		nullTime(row.DailyTime), row.LastRefreshTime, row.DrawNumsJSON, row.TodayRecruit, row.HandRefresh)
	return err
}

// Update persists the mutable fields of a recruit row.
func (r *RecruitRepo) Update(ctx context.Context, row *Recruit) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE recruit SET update_time=?, points=?, recruit_num=?, stage=?, stage_num=?, stage_up_weight=?, "+
			"recruit_data=?, discount_num=?, ad_free_num=?, multiple=?, daily_time=?, last_refresh_time=?, "+
			"draw_nums=?, today_recruit=?, hand_refresh=? WHERE pid=?",
		nullTime(time.Now()), row.Points, row.RecruitNum, row.Stage, row.StageNum,
		boolStr(row.StageUpWeight), row.RecruitDataJSON, row.DiscountNum, row.AdFreeNum, row.Multiple,
		nullTime(row.DailyTime), row.LastRefreshTime, row.DrawNumsJSON, row.TodayRecruit, row.HandRefresh, row.Pid)
	return err
}

// ---------- recruit_points_log (x1_4_log.recruit_points_log_YYYYMM) ----------

// RecruitPointsLog mirrors pojo.xiugou.x1.pojo.log.recruit.RecruitPointsLog
// (NumberThingLog).
type RecruitPointsLog struct {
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

// RecruitPointsLogRepo inserts recruit_points_log_YYYYMM rows into the log
// database.
type RecruitPointsLogRepo struct {
	db *sql.DB
}

func NewRecruitPointsLogRepo(db *sql.DB) *RecruitPointsLogRepo {
	if db == nil {
		return nil
	}
	return &RecruitPointsLogRepo{db: db}
}

// Insert writes logs into the monthly table of log.Time (created on demand).
func (r *RecruitPointsLogRepo) Insert(ctx context.Context, logs []RecruitPointsLog) error {
	if r == nil || r.db == nil || len(logs) == 0 {
		return nil
	}
	table := "recruit_points_log_" + logs[0].Time.Format("200601")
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

func (r *RecruitPointsLogRepo) insertRows(ctx context.Context, table string, logs []RecruitPointsLog) error {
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

func (r *RecruitPointsLogRepo) createTable(ctx context.Context, table string) error {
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
	) ENGINE=InnoDB AUTO_INCREMENT=400000001 DEFAULT CHARSET=utf8mb4 COMMENT='招募积分日志表'`)
	return err
}

// ---------- recruit_prize_draw_log (x1_4_log.recruit_prize_draw_log_YYYYMM) ----------

// RecruitPrizeDrawLog mirrors
// pojo.xiugou.x1.pojo.log.recruit.RecruitPrizeDrawLog.
type RecruitPrizeDrawLog struct {
	Pid      int64
	Multiple int32
	Time     time.Time
	DateStr  string
}

// RecruitPrizeDrawLogRepo inserts recruit_prize_draw_log_YYYYMM rows into the
// log database.
type RecruitPrizeDrawLogRepo struct {
	db *sql.DB
}

func NewRecruitPrizeDrawLogRepo(db *sql.DB) *RecruitPrizeDrawLogRepo {
	if db == nil {
		return nil
	}
	return &RecruitPrizeDrawLogRepo{db: db}
}

// Insert writes a log into the monthly table of log.Time (created on demand).
func (r *RecruitPrizeDrawLogRepo) Insert(ctx context.Context, l *RecruitPrizeDrawLog) error {
	if r == nil || r.db == nil || l == nil {
		return nil
	}
	table := "recruit_prize_draw_log_" + l.Time.Format("200601")
	insert := func() error {
		now := time.Now()
		_, err := r.db.ExecContext(ctx, `INSERT INTO `+table+`
			(insert_time, update_time, pid, multiple, time, date_str)
			VALUES (?,?,?,?,?,?)`,
			nullTime(now), nullTime(now), l.Pid, l.Multiple, nullTime(l.Time), l.DateStr)
		return err
	}
	if err := insert(); err != nil {
		if !IsNoSuchTable(err) {
			return err
		}
		if cerr := r.createTable(ctx, table); cerr != nil {
			return cerr
		}
		return insert()
	}
	return nil
}

func (r *RecruitPrizeDrawLogRepo) createTable(ctx context.Context, table string) error {
	_, err := r.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS `+table+` (
		insert_time datetime DEFAULT NULL COMMENT '插入时间',
		update_time datetime DEFAULT NULL COMMENT '更新时间',
		id bigint NOT NULL AUTO_INCREMENT COMMENT '唯一Id',
		pid bigint DEFAULT '0' COMMENT '玩家ID',
		multiple int DEFAULT '0' COMMENT '招募的倍数',
		time datetime DEFAULT NULL COMMENT '发生时间',
		date_str varchar(255) DEFAULT '' COMMENT '日期',
		PRIMARY KEY (id)
	) ENGINE=InnoDB AUTO_INCREMENT=400000001 DEFAULT CHARSET=utf8mb4 COMMENT='招募抽取次数日志表'`)
	return err
}

// ---------- recruit_refresh_log (x1_4_log.recruit_refresh_log_YYYYMM) ----------

// RecruitRefreshLog mirrors
// pojo.xiugou.x1.pojo.log.recruit.RecruitRefreshLog.
type RecruitRefreshLog struct {
	Pid         int64
	Time        time.Time
	RefreshType int32
	DateStr     string
}

// RecruitRefreshLogRepo inserts recruit_refresh_log_YYYYMM rows into the log
// database.
type RecruitRefreshLogRepo struct {
	db *sql.DB
}

func NewRecruitRefreshLogRepo(db *sql.DB) *RecruitRefreshLogRepo {
	if db == nil {
		return nil
	}
	return &RecruitRefreshLogRepo{db: db}
}

// Insert writes a log into the monthly table of log.Time (created on demand).
func (r *RecruitRefreshLogRepo) Insert(ctx context.Context, l *RecruitRefreshLog) error {
	if r == nil || r.db == nil || l == nil {
		return nil
	}
	table := "recruit_refresh_log_" + l.Time.Format("200601")
	insert := func() error {
		now := time.Now()
		_, err := r.db.ExecContext(ctx, `INSERT INTO `+table+`
			(insert_time, update_time, pid, time, refresh_type, date_str)
			VALUES (?,?,?,?,?,?)`,
			nullTime(now), nullTime(now), l.Pid, nullTime(l.Time), l.RefreshType, l.DateStr)
		return err
	}
	if err := insert(); err != nil {
		if !IsNoSuchTable(err) {
			return err
		}
		if cerr := r.createTable(ctx, table); cerr != nil {
			return cerr
		}
		return insert()
	}
	return nil
}

func (r *RecruitRefreshLogRepo) createTable(ctx context.Context, table string) error {
	_, err := r.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS `+table+` (
		insert_time datetime DEFAULT NULL COMMENT '插入时间',
		update_time datetime DEFAULT NULL COMMENT '更新时间',
		id bigint NOT NULL AUTO_INCREMENT COMMENT '唯一Id',
		pid bigint DEFAULT '0' COMMENT '玩家ID',
		time datetime DEFAULT NULL COMMENT '发生时间',
		refresh_type int DEFAULT '0' COMMENT '刷新方式',
		date_str varchar(255) DEFAULT '' COMMENT '日期',
		PRIMARY KEY (id)
	) ENGINE=InnoDB AUTO_INCREMENT=400000001 DEFAULT CHARSET=utf8mb4 COMMENT='招募手刷次数日志表'`)
	return err
}
