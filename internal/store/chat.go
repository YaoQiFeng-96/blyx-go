package store

import (
	"context"
	"database/sql"
	"time"
)

// ---------- chat_world (Java module.chat.model.ChatWorld / pojo ChatEntity) ----------
//
// chat_world is the world chat log table; rows are only inserted (auto
// increment id). doubt is a char(5) boolean stored as "true"/"false" like the
// other gaming-db boolean columns.

// ChatWorld mirrors one `chat_world` row.
type ChatWorld struct {
	ID          int64
	SpeakerID   int64
	SpeakerNick string
	Head        string
	Sex         int32
	Content     string
	OriContent  string
	Doubt       bool
	Level       int32
	VipLevel    int32
	InsertTime  time.Time
}

// ChatWorldRepo provides insert access to the chat_world table.
type ChatWorldRepo struct{ db *sql.DB }

func NewChatWorldRepo(db *sql.DB) *ChatWorldRepo { return &ChatWorldRepo{db: db} }

// Insert inserts a chat_world row and fills ID and InsertTime.
func (r *ChatWorldRepo) Insert(ctx context.Context, c *ChatWorld) error {
	now := time.Now().Truncate(time.Second)
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO chat_world (insert_time, update_time, speaker_id, speaker_nick, head, sex, content, ori_content, doubt, level, vip_level) VALUES (?,?,?,?,?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), c.SpeakerID, c.SpeakerNick, c.Head, c.Sex, c.Content, c.OriContent, boolStr(c.Doubt), c.Level, c.VipLevel)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	c.ID = id
	c.InsertTime = now
	return nil
}
