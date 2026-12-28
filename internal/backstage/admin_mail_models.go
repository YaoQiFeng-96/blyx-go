package backstage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"
)

// ---- helpers ----

func nsPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	v := ns.String
	return &v
}

func nsFromPtr(p *string) sql.NullString {
	if p == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *p, Valid: true}
}

func nsFromStr(s string) sql.NullString {
	return sql.NullString{String: s, Valid: true}
}

func nsArg(ns sql.NullString) any {
	if !ns.Valid {
		return nil
	}
	return ns.String
}

func nullStr(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

// paramStringPtr mirrors Spring's String form binding: absent parameter stays
// null, present (even empty) becomes a string.
func paramStringPtr(form map[string][]string, key string) *string {
	vs, ok := form[key]
	if !ok || len(vs) == 0 {
		return nil
	}
	v := vs[0]
	return &v
}

// ---- mail_attachment (pojo.xiugou.x1.pojo.module.mail.MailAttachment) ----

type mailAttachmentJSON struct {
	Item int32  `json:"item"`
	Name string `json:"name"`
	Num  int64  `json:"num"`
}

func decodeMailRewards(raw sql.NullString) ([]mailAttachmentJSON, error) {
	out := make([]mailAttachmentJSON, 0)
	if !raw.Valid {
		return out, nil
	}
	if strings.TrimSpace(raw.String) == "" {
		return out, nil
	}
	if err := json.Unmarshal([]byte(raw.String), &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = make([]mailAttachmentJSON, 0)
	}
	return out, nil
}

func encodeMailRewards(rewards []mailAttachmentJSON) string {
	if rewards == nil {
		rewards = make([]mailAttachmentJSON, 0)
	}
	b, err := json.Marshal(rewards)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func decodeInt32Set(raw sql.NullString) ([]int32, error) {
	out := make([]int32, 0)
	if !raw.Valid || strings.TrimSpace(raw.String) == "" {
		return out, nil
	}
	if err := json.Unmarshal([]byte(raw.String), &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = make([]int32, 0)
	}
	return out, nil
}

func encodeInt32Set(list []int32) string {
	if list == nil {
		list = make([]int32, 0)
	}
	b, err := json.Marshal(list)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func containsInt32(list []int32, v int32) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func appendUniqueInt32(list []int32, v int32) []int32 {
	if containsInt32(list, v) {
		return list
	}
	return append(list, v)
}

func sortInt32s(list []int32) []int32 {
	if list == nil {
		return make([]int32, 0)
	}
	out := append([]int32{}, list...)
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// ---- mail_system (x1_backstage) ----

type dbMailSystem struct {
	InsertTime       time.Time
	UpdateTime       time.Time
	ID               int64
	UserID           int64
	UserName         sql.NullString
	Title            sql.NullString
	Content          sql.NullString
	Rewards          []mailAttachmentJSON
	Type             int32
	ServerUids       []int32
	SendServerUids   []int32
	DeleteServerUids []int32
	Pids             sql.NullString
	PlayerLevel      int32
	Status           int32
	CheckUserID      int64
	CheckUserName    sql.NullString
}

// mailSystemVoJSON is MailSystemVo (GET /mail/data.auth rows).
type mailSystemVoJSON struct {
	ID            int64                `json:"id"`
	UserID        int64                `json:"userId"`
	UserName      *string              `json:"userName"`
	Title         *string              `json:"title"`
	Content       *string              `json:"content"`
	Rewards       []mailAttachmentJSON `json:"rewards"`
	Type          int32                `json:"type"`
	Pids          *string              `json:"pids"`
	PlayerLevel   int32                `json:"playerLevel"`
	Status        int32                `json:"status"`
	CheckUserID   int64                `json:"checkUserId"`
	CheckUserName *string              `json:"checkUserName"`
	ServerUids    []int32              `json:"serverUids"`
}

func (m *dbMailSystem) toVoJSON() mailSystemVoJSON {
	return mailSystemVoJSON{
		ID:            m.ID,
		UserID:        m.UserID,
		UserName:      nsPtr(m.UserName),
		Title:         nsPtr(m.Title),
		Content:       nsPtr(m.Content),
		Rewards:       m.Rewards,
		Type:          m.Type,
		Pids:          nsPtr(m.Pids),
		PlayerLevel:   m.PlayerLevel,
		Status:        m.Status,
		CheckUserID:   m.CheckUserID,
		CheckUserName: nsPtr(m.CheckUserName),
		ServerUids:    m.ServerUids,
	}
}

// mailSystemEntityJSON is the raw MailSystem entity serialized by save /
// checkPass / checkNotPass (MailCheck.mails).
type mailSystemEntityJSON struct {
	ID               int64                `json:"id"`
	UserID           int64                `json:"userId"`
	UserName         *string              `json:"userName"`
	Title            *string              `json:"title"`
	Content          *string              `json:"content"`
	Rewards          []mailAttachmentJSON `json:"rewards"`
	Type             int32                `json:"type"`
	ServerUids       []int32              `json:"serverUids"`
	SendServerUids   []int32              `json:"sendServerUids"`
	DeleteServerUids []int32              `json:"deleteServerUids"`
	Pids             *string              `json:"pids"`
	PlayerLevel      int32                `json:"playerLevel"`
	Status           int32                `json:"status"`
	CheckUserID      int64                `json:"checkUserId"`
	CheckUserName    *string              `json:"checkUserName"`
	InsertTime       *int64               `json:"insertTime"`
	UpdateTime       *int64               `json:"updateTime"`
}

func (m *dbMailSystem) toEntityJSON() mailSystemEntityJSON {
	return mailSystemEntityJSON{
		ID:               m.ID,
		UserID:           m.UserID,
		UserName:         nsPtr(m.UserName),
		Title:            nsPtr(m.Title),
		Content:          nsPtr(m.Content),
		Rewards:          m.Rewards,
		Type:             m.Type,
		ServerUids:       m.ServerUids,
		SendServerUids:   m.SendServerUids,
		DeleteServerUids: m.DeleteServerUids,
		Pids:             nsPtr(m.Pids),
		PlayerLevel:      m.PlayerLevel,
		Status:           m.Status,
		CheckUserID:      m.CheckUserID,
		CheckUserName:    nsPtr(m.CheckUserName),
		InsertTime:       msPtr(m.InsertTime),
		UpdateTime:       msPtr(m.UpdateTime),
	}
}

const mailSystemCols = `insert_time, update_time, id, user_id, user_name, title, content, rewards, type,
	server_uids, send_server_uids, delete_server_uids, pids, player_level, status, check_user_id, check_user_name`

func scanMailSystem(sc interface{ Scan(dest ...any) error }) (*dbMailSystem, error) {
	m := &dbMailSystem{}
	var it, ut sql.NullTime
	var rewards, serverUids, sendUids, delUids sql.NullString
	err := sc.Scan(&it, &ut, &m.ID, &m.UserID, &m.UserName, &m.Title, &m.Content, &rewards, &m.Type,
		&serverUids, &sendUids, &delUids, &m.Pids, &m.PlayerLevel, &m.Status, &m.CheckUserID, &m.CheckUserName)
	if err != nil {
		return nil, err
	}
	m.InsertTime, m.UpdateTime = timeVal(it), timeVal(ut)
	if m.Rewards, err = decodeMailRewards(rewards); err != nil {
		return nil, err
	}
	if m.ServerUids, err = decodeInt32Set(serverUids); err != nil {
		return nil, err
	}
	if m.SendServerUids, err = decodeInt32Set(sendUids); err != nil {
		return nil, err
	}
	if m.DeleteServerUids, err = decodeInt32Set(delUids); err != nil {
		return nil, err
	}
	return m, nil
}

func queryMailSystemsPage(ctx context.Context, db *sql.DB, page, pageSize int) (int64, []*dbMailSystem, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	var count int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM mail_system").Scan(&count); err != nil {
		return 0, nil, err
	}
	rows, err := db.QueryContext(ctx, "SELECT "+mailSystemCols+" FROM mail_system ORDER BY id DESC LIMIT ?, ?", (page-1)*pageSize, pageSize)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*dbMailSystem, 0)
	for rows.Next() {
		m, err := scanMailSystem(rows)
		if err != nil {
			return 0, nil, err
		}
		out = append(out, m)
	}
	return count, out, rows.Err()
}

func getMailSystem(ctx context.Context, db *sql.DB, id int64) (*dbMailSystem, error) {
	m, err := scanMailSystem(db.QueryRowContext(ctx, "SELECT "+mailSystemCols+" FROM mail_system WHERE id = ? LIMIT 1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return m, err
}

func insertMailSystem(ctx context.Context, db *sql.DB, m *dbMailSystem) error {
	now := time.Now().Truncate(time.Second)
	m.InsertTime, m.UpdateTime = now, now
	res, err := db.ExecContext(ctx, `INSERT INTO mail_system
		(insert_time, update_time, user_id, user_name, title, content, rewards, type,
		 server_uids, send_server_uids, delete_server_uids, pids, player_level, status, check_user_id, check_user_name)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		now, now, m.UserID, nsArg(m.UserName), nsArg(m.Title), nsArg(m.Content), encodeMailRewards(m.Rewards), m.Type,
		encodeInt32Set(sortInt32s(m.ServerUids)), encodeInt32Set(sortInt32s(m.SendServerUids)), encodeInt32Set(sortInt32s(m.DeleteServerUids)),
		nsArg(m.Pids), m.PlayerLevel, m.Status, m.CheckUserID, nsArg(m.CheckUserName))
	if err != nil {
		return err
	}
	m.ID, _ = res.LastInsertId()
	return nil
}

func updateMailSystem(ctx context.Context, db *sql.DB, m *dbMailSystem) error {
	now := time.Now().Truncate(time.Second)
	m.UpdateTime = now
	_, err := db.ExecContext(ctx, `UPDATE mail_system SET update_time=?, title=?, content=?, rewards=?, type=?,
		server_uids=?, send_server_uids=?, delete_server_uids=?, pids=?, player_level=?, status=?, check_user_id=?, check_user_name=?
		WHERE id=?`,
		now, nsArg(m.Title), nsArg(m.Content), encodeMailRewards(m.Rewards), m.Type,
		encodeInt32Set(sortInt32s(m.ServerUids)), encodeInt32Set(sortInt32s(m.SendServerUids)), encodeInt32Set(sortInt32s(m.DeleteServerUids)),
		nsArg(m.Pids), m.PlayerLevel, m.Status, m.CheckUserID, nsArg(m.CheckUserName), m.ID)
	return err
}

// ---- mail_system_result (x1_backstage) ----

type dbMailSystemResult struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int64
	MailID     int64
	ServerUID  int64
	ServerID   int32
	ServerName sql.NullString
	TypeText   sql.NullString
	Status     int32
	Message    sql.NullString
}

type mailSystemResultJSON struct {
	InsertTime *int64  `json:"insertTime"`
	UpdateTime *int64  `json:"updateTime"`
	ID         int64   `json:"id"`
	MailID     int64   `json:"mailId"`
	ServerUID  int64   `json:"serverUid"`
	ServerID   int32   `json:"serverId"`
	ServerName *string `json:"serverName"`
	TypeText   *string `json:"typeText"`
	Status     int32   `json:"status"`
	Message    *string `json:"message"`
}

func (r *dbMailSystemResult) toJSON() mailSystemResultJSON {
	return mailSystemResultJSON{
		InsertTime: msPtr(r.InsertTime),
		UpdateTime: msPtr(r.UpdateTime),
		ID:         r.ID,
		MailID:     r.MailID,
		ServerUID:  r.ServerUID,
		ServerID:   r.ServerID,
		ServerName: nsPtr(r.ServerName),
		TypeText:   nsPtr(r.TypeText),
		Status:     r.Status,
		Message:    nsPtr(r.Message),
	}
}

const mailSystemResultCols = `insert_time, update_time, id, mail_id, server_uid, server_id, server_name, type_text, status, message`

func scanMailSystemResult(sc interface{ Scan(dest ...any) error }) (*dbMailSystemResult, error) {
	r := &dbMailSystemResult{}
	var it, ut sql.NullTime
	if err := sc.Scan(&it, &ut, &r.ID, &r.MailID, &r.ServerUID, &r.ServerID, &r.ServerName, &r.TypeText, &r.Status, &r.Message); err != nil {
		return nil, err
	}
	r.InsertTime, r.UpdateTime = timeVal(it), timeVal(ut)
	return r, nil
}

func insertMailSystemResult(ctx context.Context, db *sql.DB, r *dbMailSystemResult) error {
	now := time.Now().Truncate(time.Second)
	r.InsertTime, r.UpdateTime = now, now
	res, err := db.ExecContext(ctx, `INSERT INTO mail_system_result
		(insert_time, update_time, mail_id, server_uid, server_id, server_name, type_text, status, message)
		VALUES (?,?,?,?,?,?,?,?,?)`,
		now, now, r.MailID, r.ServerUID, r.ServerID, nsArg(r.ServerName), nsArg(r.TypeText), r.Status, nsArg(r.Message))
	if err != nil {
		return err
	}
	r.ID, _ = res.LastInsertId()
	return nil
}

func listMailSystemResultsByMail(ctx context.Context, db *sql.DB, mailID int64) ([]*dbMailSystemResult, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+mailSystemResultCols+" FROM mail_system_result WHERE mail_id = ? ORDER BY server_id", mailID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbMailSystemResult, 0)
	for rows.Next() {
		r, err := scanMailSystemResult(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ---- item_cfg / player helpers for mail module ----

func listItemCfgNames(ctx context.Context, db *sql.DB) (map[int32]string, error) {
	rows, err := db.QueryContext(ctx, "SELECT id, COALESCE(name,'') FROM item_cfg")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int32]string)
	for rows.Next() {
		var id int32
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[id] = name
	}
	return out, rows.Err()
}

func getBackstagePlayerByID(ctx context.Context, db *sql.DB, id int64) (*Player, error) {
	row := db.QueryRowContext(ctx, `SELECT id, platform_id, channel_id, COALESCE(open_id,''), server_id, COALESCE(nick,''), COALESCE(head,''), sex, level,
		gold, diamond, fighting, recharge, COALESCE(online,'false'), daily_online, born_time, last_login_time
		FROM player WHERE id = ? LIMIT 1`, id)
	p := &Player{}
	var online string
	var born, lastLogin sql.NullTime
	err := row.Scan(&p.ID, &p.PlatformID, &p.ChannelID, &p.OpenID, &p.ServerID, &p.Nick, &p.Head, &p.Sex, &p.Level,
		&p.Gold, &p.Diamond, &p.Fighting, &p.Recharge, &online, &p.DailyOnline, &born, &lastLogin)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.Online = parseBoolStr(online)
	p.BornTime = timeVal(born)
	p.LastLoginTime = timeVal(lastLogin)
	return p, nil
}
