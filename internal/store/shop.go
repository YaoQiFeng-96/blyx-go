package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// ---------- shop_player (Java module.shop.model.ShopPlayer) ----------
//
// One row per (pid, shop_id). product_detail is a JSON object
// {productId: {productId, buyNum, freeNum, advNum}} (Java Gson
// Map<Integer, ProductDetailData>).

// ShopPlayer mirrors the `shop_player` table.
type ShopPlayer struct {
	ID                int64
	Pid               int64
	ShopID            int32
	IncreaseRound     int32
	ProductDetailJSON string
}

// ShopPlayerRepo provides CRUD for the shop_player table.
type ShopPlayerRepo struct{ db *sql.DB }

func NewShopPlayerRepo(db *sql.DB) *ShopPlayerRepo { return &ShopPlayerRepo{db: db} }

// GetByKeys returns the shop_player row of (pid, shopId) or (nil, nil).
func (r *ShopPlayerRepo) GetByKeys(ctx context.Context, pid int64, shopID int32) (*ShopPlayer, error) {
	sp := &ShopPlayer{}
	err := r.db.QueryRowContext(ctx,
		"SELECT id, pid, shop_id, COALESCE(increase_round,0), COALESCE(product_detail,'{}') FROM shop_player WHERE pid = ? AND shop_id = ? LIMIT 1",
		pid, shopID).
		Scan(&sp.ID, &sp.Pid, &sp.ShopID, &sp.IncreaseRound, &sp.ProductDetailJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return sp, nil
}

// Insert inserts a shop_player row and fills sp.ID.
func (r *ShopPlayerRepo) Insert(ctx context.Context, sp *ShopPlayer) error {
	now := time.Now()
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO shop_player (insert_time, update_time, pid, shop_id, increase_round, product_detail) VALUES (?,?,?,?,?,?)",
		nullTime(now), nullTime(now), sp.Pid, sp.ShopID, sp.IncreaseRound, sp.ProductDetailJSON)
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		sp.ID = id
	}
	return nil
}

// Update persists the mutable fields of a shop_player row.
func (r *ShopPlayerRepo) Update(ctx context.Context, sp *ShopPlayer) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE shop_player SET update_time=?, increase_round=?, product_detail=? WHERE id=?",
		nullTime(time.Now()), sp.IncreaseRound, sp.ProductDetailJSON, sp.ID)
	return err
}

// ---------- shop_system (Java module.shop.model.ShopSystem) ----------
//
// Global per-shop state keyed by shop_id: config_round/increase_round and
// next_reset (the next round reset time).

// ShopSystem mirrors the `shop_system` table.
type ShopSystem struct {
	ShopID        int32
	ConfigRound   int32
	IncreaseRound int32
	NextReset     time.Time
}

// ShopSystemRepo provides CRUD for the shop_system table.
type ShopSystemRepo struct{ db *sql.DB }

func NewShopSystemRepo(db *sql.DB) *ShopSystemRepo { return &ShopSystemRepo{db: db} }

// Get returns the shop_system row of a shop or (nil, nil).
func (r *ShopSystemRepo) Get(ctx context.Context, shopID int32) (*ShopSystem, error) {
	ss := &ShopSystem{}
	var next sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT shop_id, COALESCE(config_round,0), COALESCE(increase_round,0), next_reset FROM shop_system WHERE shop_id = ? LIMIT 1",
		shopID).
		Scan(&ss.ShopID, &ss.ConfigRound, &ss.IncreaseRound, &next)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	ss.NextReset = timeVal(next)
	return ss, nil
}

// Insert inserts a shop_system row.
func (r *ShopSystemRepo) Insert(ctx context.Context, ss *ShopSystem) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO shop_system (insert_time, update_time, shop_id, config_round, increase_round, next_reset) VALUES (?,?,?,?,?,?)",
		nullTime(now), nullTime(now), ss.ShopID, ss.ConfigRound, ss.IncreaseRound, nullTime(ss.NextReset))
	return err
}

// Update persists the mutable fields of a shop_system row.
func (r *ShopSystemRepo) Update(ctx context.Context, ss *ShopSystem) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE shop_system SET update_time=?, config_round=?, increase_round=?, next_reset=? WHERE shop_id=?",
		nullTime(time.Now()), ss.ConfigRound, ss.IncreaseRound, nullTime(ss.NextReset), ss.ShopID)
	return err
}

// ---------- shop limit-condition lookups ----------
//
// ShopSystemService.limitCondition reads entities of not-yet-migrated modules
// (recharge_player / purgatory / village / first_recharge). These helpers only
// read the existing rows: a missing row yields the createWhenNull default
// (empty buy_products, level 0, empty recharge_datas) without inserting, until
// those modules are migrated.

// ShopConditionRepo reads the rows consulted by shop product conditions.
type ShopConditionRepo struct{ db *sql.DB }

func NewShopConditionRepo(db *sql.DB) *ShopConditionRepo { return &ShopConditionRepo{db: db} }

// RechargeBuyProducts returns recharge_player.buy_products (JSON int array);
// nil when the row is missing.
func (r *ShopConditionRepo) RechargeBuyProducts(ctx context.Context, pid int64) ([]int32, error) {
	var raw sql.NullString
	err := r.db.QueryRowContext(ctx, "SELECT buy_products FROM recharge_player WHERE pid = ? LIMIT 1", pid).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s := strings.TrimSpace(raw.String)
	if s == "" || s == "null" {
		return nil, nil
	}
	var out []int32
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil, nil
	}
	return out, nil
}

// PurgatoryLevel returns purgatory.level, or 0 when the row is missing.
func (r *ShopConditionRepo) PurgatoryLevel(ctx context.Context, pid int64) (int32, error) {
	var level int32
	err := r.db.QueryRowContext(ctx, "SELECT COALESCE(level,0) FROM purgatory WHERE pid = ? LIMIT 1", pid).Scan(&level)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return level, nil
}

// VillageLevel returns village.level, or 0 when the row is missing.
func (r *ShopConditionRepo) VillageLevel(ctx context.Context, pid int64) (int32, error) {
	var level int32
	err := r.db.QueryRowContext(ctx, "SELECT COALESCE(level,0) FROM village WHERE pid = ? LIMIT 1", pid).Scan(&level)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return level, nil
}

// FirstRechargeDataCount returns the number of entries in
// first_recharge.recharge_datas (JSON object), or 0 when the row is missing.
func (r *ShopConditionRepo) FirstRechargeDataCount(ctx context.Context, pid int64) (int, error) {
	var raw sql.NullString
	err := r.db.QueryRowContext(ctx, "SELECT recharge_datas FROM first_recharge WHERE pid = ? LIMIT 1", pid).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	s := strings.TrimSpace(raw.String)
	if s == "" || s == "null" {
		return 0, nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		return 0, nil
	}
	return len(m), nil
}
