package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// PlayerLoginLog mirrors pojo.xiugou.x1.pojo.log.player.PlayerLoginLog.
type PlayerLoginLog struct {
	Pid        int64
	OpenID     string
	Nick       string
	Level      int32
	LoginTime  time.Time
	DeviceType string
	BornTime   time.Time
	IP         string
	ChannelID  int32
	CreatePay  int32
}

// PlayerCreateLog mirrors pojo.xiugou.x1.pojo.log.player.PlayerCreateLog.
type PlayerCreateLog struct {
	Pid        int64
	OpenID     string
	Nick       string
	DeviceType string
	BornTime   time.Time
	IP         string
	ChannelID  int32
}

// PlayerTimeLog mirrors pojo.xiugou.x1.pojo.log.player.PlayerTimeLog.
type PlayerTimeLog struct {
	DateStr    string
	TimePeriod string
	MinOnline  int32
	MaxOnline  int32
	CreateNum  int32
	LoginNum   int32
}

// PlayerOnlineLog mirrors pojo.xiugou.x1.pojo.log.player.PlayerOnlineLog.
type PlayerOnlineLog struct {
	DateStr      string
	TimePeriod   int32
	OnlineNum    int32
	NewOnlineNum int32
}

// PlayerScatterLog mirrors pojo.xiugou.x1.pojo.log.player.PlayerScatterLog.
type PlayerScatterLog struct {
	Date           int32
	TimePeriod     int32
	TimePeriodText string
	OnlineNum      int32
	OnlineBase     int32
}

// ServerResumeLog mirrors pojo.xiugou.x1.pojo.log.server.ServerResumeLog.
type ServerResumeLog struct {
	DateStr            string
	PlayerNum          int64
	NewPlayerNum       int64
	LoginPlayerNum     int64
	LoginNum           int64
	OldLoginNum        int64
	RechargeNum        int64
	RechargePlayerNum  int64
	RechargeForDiamond int64
}

// PlayerStatsLogRepo writes the player statistics log tables in the log DB
// (Java PlayerLogger + ServerInfoService.runForResume).
type PlayerStatsLogRepo struct{ db *sql.DB }

func NewPlayerStatsLogRepo(db *sql.DB) *PlayerStatsLogRepo {
	if db == nil {
		return nil
	}
	return &PlayerStatsLogRepo{db: db}
}

func logTableName(base string, t time.Time) string {
	return base + "_" + t.Format("200601")
}

// InsertLoginLog inserts into player_login_log_YYYYMM of l.LoginTime.
func (r *PlayerStatsLogRepo) InsertLoginLog(ctx context.Context, l *PlayerLoginLog) error {
	if r == nil || r.db == nil || l == nil {
		return nil
	}
	table := logTableName("player_login_log", l.LoginTime)
	return r.withTable(ctx, table, `CREATE TABLE IF NOT EXISTS `+table+` (
		insert_time datetime DEFAULT NULL,
		update_time datetime DEFAULT NULL,
		id bigint NOT NULL AUTO_INCREMENT,
		pid bigint DEFAULT '0',
		open_id varchar(255) DEFAULT '',
		nick varchar(255) DEFAULT '',
		level int DEFAULT '0',
		login_time datetime DEFAULT NULL,
		device_type varchar(10) DEFAULT '',
		born_time datetime DEFAULT NULL,
		ip varchar(255) DEFAULT '',
		channel_id int DEFAULT '0',
		create_pay int DEFAULT '0',
		PRIMARY KEY (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, func() error {
		now := time.Now().Truncate(time.Second)
		_, err := r.db.ExecContext(ctx, `INSERT INTO `+table+`
			(insert_time, update_time, pid, open_id, nick, level, login_time, device_type, born_time, ip, channel_id, create_pay)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
			now, now, l.Pid, l.OpenID, l.Nick, l.Level, nullTime(l.LoginTime), l.DeviceType, nullTime(l.BornTime), l.IP, l.ChannelID, l.CreatePay)
		return err
	})
}

// InsertCreateLog inserts into player_create_log.
func (r *PlayerStatsLogRepo) InsertCreateLog(ctx context.Context, l *PlayerCreateLog) error {
	if r == nil || r.db == nil || l == nil {
		return nil
	}
	return r.withTable(ctx, "player_create_log", `CREATE TABLE IF NOT EXISTS player_create_log (
		insert_time datetime DEFAULT NULL,
		update_time datetime DEFAULT NULL,
		id bigint NOT NULL AUTO_INCREMENT,
		pid bigint DEFAULT '0',
		open_id varchar(255) DEFAULT '',
		nick varchar(255) DEFAULT '',
		device_type varchar(10) DEFAULT '',
		born_time datetime DEFAULT NULL,
		ip varchar(255) DEFAULT '',
		channel_id int DEFAULT '0',
		PRIMARY KEY (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, func() error {
		now := time.Now().Truncate(time.Second)
		_, err := r.db.ExecContext(ctx, `INSERT INTO player_create_log
			(insert_time, update_time, pid, open_id, nick, device_type, born_time, ip, channel_id)
			VALUES (?,?,?,?,?,?,?,?,?)`,
			now, now, l.Pid, l.OpenID, l.Nick, l.DeviceType, nullTime(l.BornTime), l.IP, l.ChannelID)
		return err
	})
}

// InsertTimeLog inserts into player_time_log.
func (r *PlayerStatsLogRepo) InsertTimeLog(ctx context.Context, l *PlayerTimeLog) error {
	if r == nil || r.db == nil || l == nil {
		return nil
	}
	return r.withTable(ctx, "player_time_log", `CREATE TABLE IF NOT EXISTS player_time_log (
		insert_time datetime DEFAULT NULL,
		update_time datetime DEFAULT NULL,
		id bigint NOT NULL AUTO_INCREMENT,
		date_str varchar(255) DEFAULT '',
		time_period varchar(255) DEFAULT '',
		min_online int DEFAULT '0',
		max_online int DEFAULT '0',
		create_num int DEFAULT '0',
		login_num int DEFAULT '0',
		PRIMARY KEY (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, func() error {
		now := time.Now().Truncate(time.Second)
		_, err := r.db.ExecContext(ctx, `INSERT INTO player_time_log
			(insert_time, update_time, date_str, time_period, min_online, max_online, create_num, login_num)
			VALUES (?,?,?,?,?,?,?,?)`,
			now, now, l.DateStr, l.TimePeriod, l.MinOnline, l.MaxOnline, l.CreateNum, l.LoginNum)
		return err
	})
}

// InsertOnlineLog inserts into player_online_log.
func (r *PlayerStatsLogRepo) InsertOnlineLog(ctx context.Context, l *PlayerOnlineLog) error {
	if r == nil || r.db == nil || l == nil {
		return nil
	}
	return r.withTable(ctx, "player_online_log", `CREATE TABLE IF NOT EXISTS player_online_log (
		insert_time datetime DEFAULT NULL,
		update_time datetime DEFAULT NULL,
		id bigint NOT NULL AUTO_INCREMENT,
		date_str varchar(255) DEFAULT '',
		time_period int DEFAULT '0',
		online_num int DEFAULT '0',
		new_online_num int DEFAULT '0',
		PRIMARY KEY (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, func() error {
		now := time.Now().Truncate(time.Second)
		_, err := r.db.ExecContext(ctx, `INSERT INTO player_online_log
			(insert_time, update_time, date_str, time_period, online_num, new_online_num)
			VALUES (?,?,?,?,?,?)`,
			now, now, l.DateStr, l.TimePeriod, l.OnlineNum, l.NewOnlineNum)
		return err
	})
}

// InsertScatterLogs inserts into player_scatter_log in one transaction.
func (r *PlayerStatsLogRepo) InsertScatterLogs(ctx context.Context, logs []*PlayerScatterLog) error {
	if r == nil || r.db == nil || len(logs) == 0 {
		return nil
	}
	return r.withTable(ctx, "player_scatter_log", `CREATE TABLE IF NOT EXISTS player_scatter_log (
		insert_time datetime DEFAULT NULL,
		update_time datetime DEFAULT NULL,
		id bigint NOT NULL AUTO_INCREMENT,
		date int DEFAULT '0',
		time_period int DEFAULT '0',
		time_period_text varchar(255) DEFAULT '',
		online_num int DEFAULT '0',
		online_base int DEFAULT '0',
		PRIMARY KEY (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, func() error {
		now := time.Now().Truncate(time.Second)
		tx, err := r.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback() }()
		for _, l := range logs {
			if _, err := tx.ExecContext(ctx, `INSERT INTO player_scatter_log
				(insert_time, update_time, date, time_period, time_period_text, online_num, online_base)
				VALUES (?,?,?,?,?,?,?)`,
				now, now, l.Date, l.TimePeriod, l.TimePeriodText, l.OnlineNum, l.OnlineBase); err != nil {
				return err
			}
		}
		return tx.Commit()
	})
}

// UpsertResumeLog inserts or updates server_resume_log by unique date_str
// (Java SlimDao.insertUpdate).
func (r *PlayerStatsLogRepo) UpsertResumeLog(ctx context.Context, l *ServerResumeLog) error {
	if r == nil || r.db == nil || l == nil {
		return nil
	}
	return r.withTable(ctx, "server_resume_log", `CREATE TABLE IF NOT EXISTS server_resume_log (
		insert_time datetime DEFAULT NULL,
		update_time datetime DEFAULT NULL,
		id bigint NOT NULL AUTO_INCREMENT,
		date_str varchar(255) DEFAULT '',
		player_num bigint DEFAULT '0',
		new_player_num bigint DEFAULT '0',
		login_player_num bigint DEFAULT '0',
		login_num bigint DEFAULT '0',
		old_login_num bigint DEFAULT '0',
		recharge_num bigint DEFAULT '0',
		recharge_player_num bigint DEFAULT '0',
		recharge_for_diamond bigint DEFAULT '0',
		PRIMARY KEY (id),
		UNIQUE KEY date_str (date_str)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, func() error {
		now := time.Now().Truncate(time.Second)
		_, err := r.db.ExecContext(ctx, `INSERT INTO server_resume_log
			(insert_time, update_time, date_str, player_num, new_player_num, login_player_num, login_num, old_login_num, recharge_num, recharge_player_num, recharge_for_diamond)
			VALUES (?,?,?,?,?,?,?,?,?,?,?)
			ON DUPLICATE KEY UPDATE update_time=VALUES(update_time), player_num=VALUES(player_num), new_player_num=VALUES(new_player_num),
				login_player_num=VALUES(login_player_num), login_num=VALUES(login_num), old_login_num=VALUES(old_login_num),
				recharge_num=VALUES(recharge_num), recharge_player_num=VALUES(recharge_player_num), recharge_for_diamond=VALUES(recharge_for_diamond)`,
			now, now, l.DateStr, l.PlayerNum, l.NewPlayerNum, l.LoginPlayerNum, l.LoginNum, l.OldLoginNum, l.RechargeNum, l.RechargePlayerNum, l.RechargeForDiamond)
		return err
	})
}

// CountLoginLogs counts distinct pid and total rows in table between
// [from, to]. Missing tables yield zero counts.
func (r *PlayerStatsLogRepo) CountLoginLogs(ctx context.Context, table string, from, to time.Time) (distinctPid int64, total int64, err error) {
	if r == nil || r.db == nil {
		return 0, 0, nil
	}
	err = r.db.QueryRowContext(ctx,
		"SELECT COUNT(DISTINCT pid), COUNT(1) FROM "+table+" WHERE login_time >= ? AND login_time <= ?",
		from, to).Scan(&distinctPid, &total)
	if err != nil && (IsNoSuchTable(err) || errors.Is(err, sql.ErrNoRows)) {
		return 0, 0, nil
	}
	return distinctPid, total, err
}

func (r *PlayerStatsLogRepo) withTable(ctx context.Context, _ string, createSQL string, fn func() error) error {
	err := fn()
	if err == nil || !IsNoSuchTable(err) {
		return err
	}
	if _, cerr := r.db.ExecContext(ctx, createSQL); cerr != nil {
		return cerr
	}
	return fn()
}
