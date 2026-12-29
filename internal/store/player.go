package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Player mirrors the `player` table of x1_4_game
// (Java: com.xiugou.x1.game.server.module.player.model.Player).
type Player struct {
	ID               int64
	OpenID           string
	ServerID         int32
	Nick             string
	Head             string
	Image            int32
	Sex              int32
	Level            int32
	Exp              int64
	VipLevel         int32
	VipExp           int64
	Gold             int64
	Diamond          int64
	Fighting         int64
	ChangeNameNum    int32
	Online           bool
	LastLoginTime    time.Time
	LastLogoutTime   time.Time
	ForbidEndTime    time.Time
	BuyPrivilege     bool
	DailyOnline      int32
	DailyTime        time.Time
	LoginIP          string
	LoginDeviceType  string
	LoginDeviceID    string
	LoginVersion     string
	CreateIP         string
	CreateDeviceType string
	CreateDeviceID   string
	CreateChannel    int32
	CreatePay        bool
	LangType         string
	InsertTime       time.Time
	UpdateTime       time.Time
}

const playerColumns = "id, open_id, server_id, nick, COALESCE(head,''), image, sex, level, exp, " +
	"vip_level, vip_exp, gold, diamond, fighting, change_name_num, COALESCE(online,'false'), " +
	"last_login_time, last_logout_time, forbid_end_time, COALESCE(buy_privilege,'false'), " +
	"daily_online, daily_time, COALESCE(login_ip,''), COALESCE(login_device_type,''), " +
	"COALESCE(login_device_id,''), COALESCE(login_version,''), COALESCE(create_ip,''), " +
	"COALESCE(create_device_type,''), COALESCE(create_device_id,''), create_channel, " +
	"COALESCE(create_pay,'false'), COALESCE(lang_type,''), insert_time, update_time"

type rowScanner interface {
	Scan(dest ...any) error
}

func scanPlayer(sc rowScanner) (*Player, error) {
	p := &Player{}
	var online, buyPriv, createPay string
	var lastLogin, lastLogout, forbidEnd, dailyTime, insertTime, updateTime sql.NullTime
	err := sc.Scan(
		&p.ID, &p.OpenID, &p.ServerID, &p.Nick, &p.Head, &p.Image, &p.Sex, &p.Level, &p.Exp,
		&p.VipLevel, &p.VipExp, &p.Gold, &p.Diamond, &p.Fighting, &p.ChangeNameNum, &online,
		&lastLogin, &lastLogout, &forbidEnd, &buyPriv, &p.DailyOnline, &dailyTime,
		&p.LoginIP, &p.LoginDeviceType, &p.LoginDeviceID, &p.LoginVersion,
		&p.CreateIP, &p.CreateDeviceType, &p.CreateDeviceID, &p.CreateChannel, &createPay,
		&p.LangType, &insertTime, &updateTime,
	)
	if err != nil {
		return nil, err
	}
	p.Online = parseBool(online)
	p.BuyPrivilege = parseBool(buyPriv)
	p.CreatePay = parseBool(createPay)
	p.LastLoginTime = timeVal(lastLogin)
	p.LastLogoutTime = timeVal(lastLogout)
	p.ForbidEndTime = timeVal(forbidEnd)
	p.DailyTime = timeVal(dailyTime)
	p.InsertTime = timeVal(insertTime)
	p.UpdateTime = timeVal(updateTime)
	return p, nil
}

// PlayerRepo provides CRUD for the player table.
type PlayerRepo struct {
	db       *sql.DB
	onChange func(*Player)
}

func NewPlayerRepo(db *sql.DB) *PlayerRepo { return &PlayerRepo{db: db} }

// SetOnChange wires a callback fired after every player insert/update (the
// cross-server PlayerSnapshot Redis sync, Java PlayerService.onUpdate).
func (r *PlayerRepo) SetOnChange(fn func(*Player)) { r.onChange = fn }

// ListAll returns every player row ordered by id (PlayerService.start).
func (r *PlayerRepo) ListAll(ctx context.Context) ([]*Player, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT "+playerColumns+" FROM player ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Player
	for rows.Next() {
		p, err := scanPlayer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Count returns the number of player rows (Java PlayerService.getPlayerNum).
func (r *PlayerRepo) Count(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM player").Scan(&n)
	return n, err
}

// GetByID returns the player or (nil, nil) if not found.
func (r *PlayerRepo) GetByID(ctx context.Context, id int64) (*Player, error) {
	q := "SELECT " + playerColumns + " FROM player WHERE id = ? LIMIT 1"
	p, err := scanPlayer(r.db.QueryRowContext(ctx, q, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

// GetByOpenIDAndServerID returns the player or (nil, nil) if not found.
func (r *PlayerRepo) GetByOpenIDAndServerID(ctx context.Context, openID string, serverID int32) (*Player, error) {
	q := "SELECT " + playerColumns + " FROM player WHERE open_id = ? AND server_id = ? LIMIT 1"
	p, err := scanPlayer(r.db.QueryRowContext(ctx, q, openID, serverID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

// Insert inserts a new player row (id must already be assigned).
func (r *PlayerRepo) Insert(ctx context.Context, p *Player) error {
	now := time.Now()
	if p.InsertTime.IsZero() {
		p.InsertTime = now
	}
	if p.UpdateTime.IsZero() {
		p.UpdateTime = now
	}
	_, err := r.db.ExecContext(ctx, `INSERT INTO player (
		insert_time, update_time, id, open_id, server_id, nick, head, image, sex, level, exp,
		vip_level, vip_exp, gold, diamond, fighting, change_name_num, online,
		last_login_time, last_logout_time, forbid_end_time, buy_privilege, daily_online, daily_time,
		login_ip, login_device_type, login_device_id, login_version,
		create_ip, create_device_type, create_device_id, create_channel, create_pay, lang_type
	) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		nullTime(p.InsertTime), nullTime(p.UpdateTime), p.ID, p.OpenID, p.ServerID, p.Nick, p.Head, p.Image, p.Sex, p.Level, p.Exp,
		p.VipLevel, p.VipExp, p.Gold, p.Diamond, p.Fighting, p.ChangeNameNum, boolStr(p.Online),
		nullTime(p.LastLoginTime), nullTime(p.LastLogoutTime), nullTime(p.ForbidEndTime), boolStr(p.BuyPrivilege), p.DailyOnline, nullTime(p.DailyTime),
		p.LoginIP, p.LoginDeviceType, p.LoginDeviceID, p.LoginVersion,
		p.CreateIP, p.CreateDeviceType, p.CreateDeviceID, p.CreateChannel, boolStr(p.CreatePay), p.LangType,
	)
	if err == nil && r.onChange != nil {
		r.onChange(p)
	}
	return err
}

// Update persists the mutable fields of a player row.
func (r *PlayerRepo) Update(ctx context.Context, p *Player) error {
	p.UpdateTime = time.Now()
	_, err := r.db.ExecContext(ctx, `UPDATE player SET
		update_time=?, nick=?, head=?, image=?, sex=?, level=?, exp=?, vip_level=?, vip_exp=?,
		gold=?, diamond=?, fighting=?, change_name_num=?, online=?, last_login_time=?,
		last_logout_time=?, forbid_end_time=?, buy_privilege=?, daily_online=?, daily_time=?,
		login_ip=?, login_device_type=?, login_device_id=?, login_version=?, lang_type=?,
		create_pay=?
		WHERE id=?`,
		p.UpdateTime, p.Nick, p.Head, p.Image, p.Sex, p.Level, p.Exp, p.VipLevel, p.VipExp,
		p.Gold, p.Diamond, p.Fighting, p.ChangeNameNum, boolStr(p.Online), nullTime(p.LastLoginTime),
		nullTime(p.LastLogoutTime), nullTime(p.ForbidEndTime), boolStr(p.BuyPrivilege), p.DailyOnline, nullTime(p.DailyTime),
		p.LoginIP, p.LoginDeviceType, p.LoginDeviceID, p.LoginVersion, p.LangType, boolStr(p.CreatePay),
		p.ID,
	)
	if err == nil && r.onChange != nil {
		r.onChange(p)
	}
	return err
}

// NextID computes the next player id for the given id base:
// idBase = platformId*10000 + serverId; first id = (idBase << 25) + 1.
// This mirrors the Java Player.idGenerator() + AUTO strategy.
func (r *PlayerRepo) NextID(ctx context.Context, base int64) (int64, error) {
	var maxID sql.NullInt64
	if err := r.db.QueryRowContext(ctx, "SELECT MAX(id) FROM player WHERE id >= ?", base).Scan(&maxID); err != nil {
		return 0, err
	}
	if !maxID.Valid {
		return base + 1, nil
	}
	return maxID.Int64 + 1, nil
}

// NickExists reports whether any player already uses the nickname.
func (r *PlayerRepo) NickExists(ctx context.Context, nick string) (bool, error) {
	var one int
	err := r.db.QueryRowContext(ctx, "SELECT 1 FROM player WHERE nick = ? LIMIT 1", nick).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
