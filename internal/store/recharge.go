package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---------- recharge (Java module.recharge.model.Recharge) ----------
//
// Orders use the string primary key id ("R" + timestamp + random).

// Recharge mirrors the `recharge` table.
type Recharge struct {
	ID               string
	PlayerID         int64
	Nick             string
	PlayerLv         int32
	ProductID        int32
	ProductName      string
	ProductCode      string
	ServerID         int32
	PrePayMoney      int64
	PayMoney         int64
	Status           int32
	GiveTime         time.Time
	BackstageOrderID string
	ExtraInfo        string
	ProductData      string
	Test             bool
	Virtual          bool
	GameCause        int32
	GameCauseText    string
}

// RechargeRepo provides CRUD for the recharge table.
type RechargeRepo struct{ db *sql.DB }

func NewRechargeRepo(db *sql.DB) *RechargeRepo { return &RechargeRepo{db: db} }

const rechargeColumns = "id, COALESCE(player_id,0), COALESCE(nick,''), COALESCE(player_lv,0), " +
	"COALESCE(product_id,0), COALESCE(product_name,''), COALESCE(product_code,''), COALESCE(server_id,0), " +
	"COALESCE(pre_pay_money,0), COALESCE(pay_money,0), COALESCE(status,0), give_time, " +
	"COALESCE(backstage_order_id,''), COALESCE(extra_info,''), COALESCE(product_data,''), " +
	"COALESCE(`test`,'false'), COALESCE(`virtual`,'false'), COALESCE(game_cause,0), COALESCE(game_cause_text,'')"

func scanRecharge(sc rowScanner) (*Recharge, error) {
	r := &Recharge{}
	var give sql.NullTime
	var test, virtual string
	err := sc.Scan(
		&r.ID, &r.PlayerID, &r.Nick, &r.PlayerLv, &r.ProductID, &r.ProductName, &r.ProductCode,
		&r.ServerID, &r.PrePayMoney, &r.PayMoney, &r.Status, &give, &r.BackstageOrderID,
		&r.ExtraInfo, &r.ProductData, &test, &virtual, &r.GameCause, &r.GameCauseText,
	)
	if err != nil {
		return nil, err
	}
	r.GiveTime = timeVal(give)
	r.Test = parseBool(test)
	r.Virtual = parseBool(virtual)
	return r, nil
}

// Get returns the recharge order of id or (nil, nil).
func (r *RechargeRepo) Get(ctx context.Context, id string) (*Recharge, error) {
	row := r.db.QueryRowContext(ctx, "SELECT "+rechargeColumns+" FROM recharge WHERE id = ? LIMIT 1", id)
	out, err := scanRecharge(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Insert inserts a recharge order row.
func (r *RechargeRepo) Insert(ctx context.Context, row *Recharge) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx, `INSERT INTO recharge
		(insert_time, update_time, id, player_id, nick, player_lv, product_id, product_name, product_code,
		 server_id, pre_pay_money, pay_money, status, give_time, backstage_order_id, extra_info,
		 product_data, `+"`test`"+`, `+"`virtual`"+`, game_cause, game_cause_text)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		nullTime(now), nullTime(now), row.ID, row.PlayerID, row.Nick, row.PlayerLv, row.ProductID,
		row.ProductName, row.ProductCode, row.ServerID, row.PrePayMoney, row.PayMoney, row.Status,
		nullTime(row.GiveTime), row.BackstageOrderID, row.ExtraInfo, row.ProductData,
		boolStr(row.Test), boolStr(row.Virtual), row.GameCause, row.GameCauseText)
	return err
}

// Update persists the mutable fields of a recharge order row.
func (r *RechargeRepo) Update(ctx context.Context, row *Recharge) error {
	_, err := r.db.ExecContext(ctx, `UPDATE recharge SET
		update_time=?, player_id=?, nick=?, player_lv=?, product_id=?, product_name=?, product_code=?,
		server_id=?, pre_pay_money=?, pay_money=?, status=?, give_time=?, backstage_order_id=?,
		extra_info=?, product_data=?, `+"`test`"+`=?, `+"`virtual`"+`=?, game_cause=?, game_cause_text=?
		WHERE id=?`,
		nullTime(time.Now()), row.PlayerID, row.Nick, row.PlayerLv, row.ProductID, row.ProductName,
		row.ProductCode, row.ServerID, row.PrePayMoney, row.PayMoney, row.Status,
		nullTime(row.GiveTime), row.BackstageOrderID, row.ExtraInfo, row.ProductData,
		boolStr(row.Test), boolStr(row.Virtual), row.GameCause, row.GameCauseText, row.ID)
	return err
}

// ---------- recharge_player (Java module.recharge.model.RechargePlayer) ----------
//
// One row per pid (primary key pid). buy_products is a JSON int array
// (Java Gson Set<Integer>).

// RechargePlayer mirrors the `recharge_player` table.
type RechargePlayer struct {
	Pid             int64
	TotalPay        int64
	RealTotalPay    int64
	DailyPay        int64
	RealDailyPay    int64
	DailyTime       time.Time
	BuyProductsJSON string
}

// RechargePlayerRepo provides CRUD for the recharge_player table.
type RechargePlayerRepo struct{ db *sql.DB }

func NewRechargePlayerRepo(db *sql.DB) *RechargePlayerRepo { return &RechargePlayerRepo{db: db} }

// Get returns the recharge_player row of a player or (nil, nil).
func (r *RechargePlayerRepo) Get(ctx context.Context, pid int64) (*RechargePlayer, error) {
	row := &RechargePlayer{}
	var daily sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, COALESCE(total_pay,0), COALESCE(real_total_pay,0), COALESCE(daily_pay,0), "+
			"COALESCE(real_daily_pay,0), daily_time, COALESCE(buy_products,'') FROM recharge_player WHERE pid = ? LIMIT 1",
		pid).
		Scan(&row.Pid, &row.TotalPay, &row.RealTotalPay, &row.DailyPay, &row.RealDailyPay, &daily, &row.BuyProductsJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row.DailyTime = timeVal(daily)
	return row, nil
}

// Insert inserts a recharge_player row (Java createWhenNull + insert).
func (r *RechargePlayerRepo) Insert(ctx context.Context, row *RechargePlayer) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO recharge_player (insert_time, update_time, pid, total_pay, real_total_pay, daily_pay, real_daily_pay, daily_time, buy_products) VALUES (?,?,?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), row.Pid, row.TotalPay, row.RealTotalPay, row.DailyPay,
		row.RealDailyPay, nullTime(row.DailyTime), row.BuyProductsJSON)
	return err
}

// Update persists the mutable fields of a recharge_player row.
func (r *RechargePlayerRepo) Update(ctx context.Context, row *RechargePlayer) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE recharge_player SET update_time=?, total_pay=?, real_total_pay=?, daily_pay=?, real_daily_pay=?, daily_time=?, buy_products=? WHERE pid=?",
		nullTime(time.Now()), row.TotalPay, row.RealTotalPay, row.DailyPay, row.RealDailyPay,
		nullTime(row.DailyTime), row.BuyProductsJSON, row.Pid)
	return err
}

// ---------- x1_4_log.player_recharge_log (Java PlayerRechargeLog) ----------

// PlayerRechargeLog mirrors the log DB player_recharge_log table.
type PlayerRechargeLog struct {
	Pid          int64
	OpenID       string
	Nick         string
	Level        int32
	RechargeTime time.Time
	BornTime     time.Time
	ChannelID    int32
	Money        int64
}

// PlayerRechargeLogRepo inserts player_recharge_log rows into the log DB.
type PlayerRechargeLogRepo struct{ db *sql.DB }

func NewPlayerRechargeLogRepo(db *sql.DB) *PlayerRechargeLogRepo {
	if db == nil {
		return nil
	}
	return &PlayerRechargeLogRepo{db: db}
}

// Insert writes one player_recharge_log row.
func (r *PlayerRechargeLogRepo) Insert(ctx context.Context, l *PlayerRechargeLog) error {
	if r == nil || r.db == nil || l == nil {
		return nil
	}
	now := time.Now()
	_, err := r.db.ExecContext(ctx, `INSERT INTO player_recharge_log
		(insert_time, update_time, pid, open_id, nick, level, recharge_time, born_time, channel_id, money)
		VALUES (?,?,?,?,?,?,?,?,?,?)`,
		nullTime(now), nullTime(now), l.Pid, l.OpenID, l.Nick, l.Level, nullTime(l.RechargeTime),
		nullTime(l.BornTime), l.ChannelID, l.Money)
	return err
}
