package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// This file holds the mail module tables (Java module.mail.module.*):
// mail, mail_player, mail_system, mail_system_result and the monthly
// x1_4_log.mail_log_YYYYMM log table.

// ---------- mail ----------

// Mail mirrors the `mail` table (Java module.mail.module.Mail). TitleArgsJSON,
// ContentArgsJSON are JSON string arrays (Gson List<String>), Attachment is
// the JSON reward list (Gson List<RewardThing>, "" when the mail has none).
type Mail struct {
	ID              int64
	Receiver        int64
	Template        int32
	TitleArgsJSON   string
	ContentArgsJSON string
	Attachment      string
	Read            bool
	Receive         bool
	ExpireTime      time.Time
	GameCause       int32
	GameCauseText   string
	FromPoolID      int64
	InsertTime      time.Time
}

// MailRepo provides CRUD for the mail table.
type MailRepo struct{ db *sql.DB }

func NewMailRepo(db *sql.DB) *MailRepo { return &MailRepo{db: db} }

const mailColumns = "id, receiver, template, COALESCE(title_args,''), COALESCE(content_args,''), COALESCE(attachment,''), " +
	"COALESCE(`read`,'false'), COALESCE(`receive`,'false'), expire_time, game_cause, COALESCE(game_cause_text,''), from_pool_id, insert_time"

func scanMail(sc rowScanner) (*Mail, error) {
	m := &Mail{}
	var read, receive string
	var expire, insert sql.NullTime
	if err := sc.Scan(&m.ID, &m.Receiver, &m.Template, &m.TitleArgsJSON, &m.ContentArgsJSON, &m.Attachment,
		&read, &receive, &expire, &m.GameCause, &m.GameCauseText, &m.FromPoolID, &insert); err != nil {
		return nil, err
	}
	m.Read = parseBool(read)
	m.Receive = parseBool(receive)
	m.ExpireTime = timeVal(expire)
	m.InsertTime = timeVal(insert)
	return m, nil
}

// ListByReceiver returns all mails of a player ordered by id.
func (r *MailRepo) ListByReceiver(ctx context.Context, receiver int64) ([]*Mail, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT "+mailColumns+" FROM mail WHERE receiver = ? ORDER BY id", receiver)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Mail
	for rows.Next() {
		m, err := scanMail(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// Get returns the mail of (receiver, id) or (nil, nil).
func (r *MailRepo) Get(ctx context.Context, receiver, id int64) (*Mail, error) {
	m, err := scanMail(r.db.QueryRowContext(ctx,
		"SELECT "+mailColumns+" FROM mail WHERE receiver = ? AND id = ? LIMIT 1", receiver, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return m, nil
}

// Insert inserts a mail row, filling m.ID and m.InsertTime.
func (r *MailRepo) Insert(ctx context.Context, m *Mail) error {
	now := time.Now().Truncate(time.Second)
	m.InsertTime = now
	res, err := r.db.ExecContext(ctx, `INSERT INTO mail
		(insert_time, update_time, receiver, template, title_args, content_args, attachment, `+"`read`"+`, `+"`receive`"+`,
		 expire_time, game_cause, game_cause_text, from_pool_id)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		nullTime(now), nullTime(now), m.Receiver, m.Template, m.TitleArgsJSON, m.ContentArgsJSON, m.Attachment,
		boolStr(m.Read), boolStr(m.Receive), nullTime(m.ExpireTime), m.GameCause, m.GameCauseText, m.FromPoolID)
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		m.ID = id
	}
	return nil
}

// Update persists the mutable fields (read/receive/game cause) of a mail row.
func (r *MailRepo) Update(ctx context.Context, m *Mail) error {
	_, err := r.db.ExecContext(ctx, "UPDATE mail SET update_time=?, `read`=?, `receive`=?, game_cause=?, game_cause_text=? WHERE id=?",
		nullTime(time.Now()), boolStr(m.Read), boolStr(m.Receive), m.GameCause, m.GameCauseText, m.ID)
	return err
}

// Delete removes a mail row by id.
func (r *MailRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM mail WHERE id=?", id)
	return err
}

// ---------- mail_player ----------

// MailPlayer mirrors the `mail_player` table (Java module.mail.module.MailPlayer).
// LastReadTime is the post_time watermark of the last pulled system mail.
type MailPlayer struct {
	Pid          int64
	ReadTime     time.Time
	LastReadTime int32
}

// MailPlayerRepo provides CRUD for the mail_player table.
type MailPlayerRepo struct{ db *sql.DB }

func NewMailPlayerRepo(db *sql.DB) *MailPlayerRepo { return &MailPlayerRepo{db: db} }

// Get returns the row of a player or (nil, nil).
func (r *MailPlayerRepo) Get(ctx context.Context, pid int64) (*MailPlayer, error) {
	mp := &MailPlayer{}
	var readTime sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, read_time, last_read_time FROM mail_player WHERE pid = ? LIMIT 1", pid).
		Scan(&mp.Pid, &readTime, &mp.LastReadTime)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	mp.ReadTime = timeVal(readTime)
	return mp, nil
}

// Insert inserts a mail_player row.
func (r *MailPlayerRepo) Insert(ctx context.Context, mp *MailPlayer) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO mail_player (insert_time, update_time, pid, read_time, last_read_time) VALUES (?,?,?,?,?)",
		nullTime(now), nullTime(now), mp.Pid, nullTime(mp.ReadTime), mp.LastReadTime)
	return err
}

// Update persists read_time/last_read_time of a mail_player row.
func (r *MailPlayerRepo) Update(ctx context.Context, mp *MailPlayer) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE mail_player SET update_time=?, read_time=?, last_read_time=? WHERE pid=?",
		nullTime(time.Now()), nullTime(mp.ReadTime), mp.LastReadTime, mp.Pid)
	return err
}

// ---------- mail_system ----------

// MailSystem mirrors the `mail_system` pool table (Java
// module.mail.module.MailSystem). Belong is "EVERYONE" or "SOMEONE";
// ReceiversJSON/ServerIDsJSON/TitleArgsJSON/ContentArgsJSON are Gson JSON
// arrays (sets/lists).
type MailSystem struct {
	ID              int64
	Template        int32
	Belong          string
	ReceiversJSON   string
	ServerIDsJSON   string
	TitleArgsJSON   string
	ContentArgsJSON string
	Attachment      string
	ExpireTime      time.Time
	GameCause       int32
	GameCauseText   string
	FromID          int64
	Level           int32
	PostTime        int32
	InsertTime      time.Time
}

// MailSystemRepo provides CRUD for the mail_system table.
type MailSystemRepo struct{ db *sql.DB }

func NewMailSystemRepo(db *sql.DB) *MailSystemRepo { return &MailSystemRepo{db: db} }

const mailSystemColumns = "id, template, COALESCE(belong,''), COALESCE(receivers,''), COALESCE(server_ids,''), " +
	"COALESCE(title_args,''), COALESCE(content_args,''), COALESCE(attachment,''), expire_time, game_cause, " +
	"COALESCE(game_cause_text,''), from_id, level, post_time, insert_time"

func scanMailSystem(sc rowScanner) (*MailSystem, error) {
	m := &MailSystem{}
	var expire, insert sql.NullTime
	if err := sc.Scan(&m.ID, &m.Template, &m.Belong, &m.ReceiversJSON, &m.ServerIDsJSON,
		&m.TitleArgsJSON, &m.ContentArgsJSON, &m.Attachment, &expire, &m.GameCause,
		&m.GameCauseText, &m.FromID, &m.Level, &m.PostTime, &insert); err != nil {
		return nil, err
	}
	m.ExpireTime = timeVal(expire)
	m.InsertTime = timeVal(insert)
	return m, nil
}

// ListAll returns all system mails ordered by id (Java
// MailSystem @JvmCache(loadAllOnStart=true) getAllInCache).
func (r *MailSystemRepo) ListAll(ctx context.Context) ([]*MailSystem, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT "+mailSystemColumns+" FROM mail_system ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*MailSystem
	for rows.Next() {
		m, err := scanMailSystem(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// Get returns a mail_system row by id or (nil, nil).
func (r *MailSystemRepo) Get(ctx context.Context, id int64) (*MailSystem, error) {
	m, err := scanMailSystem(r.db.QueryRowContext(ctx,
		"SELECT "+mailSystemColumns+" FROM mail_system WHERE id = ? LIMIT 1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return m, nil
}

// Insert inserts a mail_system row, filling m.ID and m.InsertTime.
func (r *MailSystemRepo) Insert(ctx context.Context, m *MailSystem) error {
	now := time.Now().Truncate(time.Second)
	m.InsertTime = now
	res, err := r.db.ExecContext(ctx, `INSERT INTO mail_system
		(insert_time, update_time, template, belong, receivers, server_ids, title_args, content_args,
		 attachment, expire_time, game_cause, game_cause_text, from_id, level, post_time)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		nullTime(now), nullTime(now), m.Template, m.Belong, m.ReceiversJSON, m.ServerIDsJSON,
		m.TitleArgsJSON, m.ContentArgsJSON, m.Attachment, nullTime(m.ExpireTime),
		m.GameCause, m.GameCauseText, m.FromID, m.Level, m.PostTime)
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		m.ID = id
	}
	return nil
}

// UpdatePostTime persists post_time of a mail_system row.
func (r *MailSystemRepo) UpdatePostTime(ctx context.Context, m *MailSystem) error {
	_, err := r.db.ExecContext(ctx, "UPDATE mail_system SET update_time=?, post_time=? WHERE id=?",
		nullTime(time.Now()), m.PostTime, m.ID)
	return err
}

// Delete removes a mail_system row by id.
func (r *MailSystemRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM mail_system WHERE id=?", id)
	return err
}

// ---------- mail_system_result ----------

// MailSystemResultRepo records backstage mail ids that have been processed
// (Java module.mail.module.MailSystemResult, @Id IDENTITY id).
type MailSystemResultRepo struct{ db *sql.DB }

func NewMailSystemResultRepo(db *sql.DB) *MailSystemResultRepo {
	return &MailSystemResultRepo{db: db}
}

// Exists reports whether the backstage mail id was already recorded.
func (r *MailSystemResultRepo) Exists(ctx context.Context, id int64) (bool, error) {
	var n int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM mail_system_result WHERE id = ?", id).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// Insert inserts a mail_system_result row.
func (r *MailSystemResultRepo) Insert(ctx context.Context, id int64) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO mail_system_result (insert_time, update_time, id) VALUES (?,?,?)",
		nullTime(now), nullTime(now), id)
	return err
}

// ---------- mail_log (x1_4_log.mail_log_YYYYMM) ----------

// MailLog mirrors pojo.xiugou.x1.pojo.log.mail.MailLog.
type MailLog struct {
	OriMailID     int64
	OwnerID       int64
	OwnerName     string
	Template      int32
	TitleArgs     string
	ContentArgs   string
	Attachment    string
	Read          bool
	Receive       bool
	ExpireTime    time.Time
	GameCause     int32
	GameCauseText string
	FromPoolID    int64
	Time          time.Time
}

// MailLogRepo inserts mail_log_YYYYMM rows into the log database.
type MailLogRepo struct {
	db *sql.DB
}

func NewMailLogRepo(db *sql.DB) *MailLogRepo {
	if db == nil {
		return nil
	}
	return &MailLogRepo{db: db}
}

// Insert writes logs into the monthly table of log.Time (created on demand).
func (r *MailLogRepo) Insert(ctx context.Context, logs []MailLog) error {
	if r == nil || r.db == nil || len(logs) == 0 {
		return nil
	}
	table := "mail_log_" + logs[0].Time.Format("200601")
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

func (r *MailLogRepo) insertRows(ctx context.Context, table string, logs []MailLog) error {
	now := time.Now()
	for i := range logs {
		l := &logs[i]
		_, err := r.db.ExecContext(ctx, `INSERT INTO `+table+`
			(insert_time, update_time, ori_mail_id, owner_id, owner_name, template, title_args, content_args,
			 attachment, `+"`read`"+`, `+"`receive`"+`, expire_time, game_cause, game_cause_text, from_pool_id, time)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			nullTime(now), nullTime(now), l.OriMailID, l.OwnerID, l.OwnerName, l.Template, l.TitleArgs, l.ContentArgs,
			l.Attachment, boolStr(l.Read), boolStr(l.Receive), nullTime(l.ExpireTime), l.GameCause, l.GameCauseText,
			l.FromPoolID, nullTime(l.Time))
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *MailLogRepo) createTable(ctx context.Context, table string) error {
	_, err := r.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS `+table+` (
		insert_time datetime DEFAULT NULL COMMENT '插入时间',
		update_time datetime DEFAULT NULL COMMENT '更新时间',
		id bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
		ori_mail_id bigint DEFAULT '0' COMMENT '原邮件ID',
		owner_id bigint DEFAULT '0' COMMENT '玩家ID',
		owner_name varchar(255) DEFAULT '' COMMENT '玩家名字',
		template int DEFAULT '0' COMMENT '邮件模板ID',
		title_args varchar(2500) DEFAULT '' COMMENT '标题参数',
		content_args varchar(2500) DEFAULT '' COMMENT '内容参数',
		attachment varchar(2500) DEFAULT '' COMMENT '附件',
		`+"`read`"+` char(5) DEFAULT 'false' COMMENT '是否已读',
		`+"`receive`"+` char(5) DEFAULT 'false' COMMENT '是否已领',
		expire_time datetime DEFAULT NULL COMMENT '到期时间',
		game_cause int DEFAULT '0' COMMENT '游戏事件',
		game_cause_text varchar(255) DEFAULT '' COMMENT '游戏事件',
		from_pool_id bigint DEFAULT '0' COMMENT '来自哪个系统邮件',
		time datetime DEFAULT NULL COMMENT '发生时间',
		PRIMARY KEY (id)
	) ENGINE=InnoDB AUTO_INCREMENT=400000001 DEFAULT CHARSET=utf8mb4 COMMENT='邮件日志表'`)
	return err
}
