package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---------- treasure (Java module.treasureHouse.model.Treasure) ----------
//
// One row per (pid, shop_id). product_detail and limit_product_detail are
// Gson Map<Integer,Integer> JSON objects (current-period buys and lifetime
// limited buys), period is the current period of the treasure shop.

// Treasure mirrors the `treasure` table.
type Treasure struct {
	ID                     int64
	Pid                    int64
	ShopID                 int32
	ProductDetailJSON      string
	LimitProductDetailJSON string
	Period                 int32
	NextReset              time.Time
}

// TreasureRepo provides CRUD for the treasure table.
type TreasureRepo struct{ db *sql.DB }

func NewTreasureRepo(db *sql.DB) *TreasureRepo { return &TreasureRepo{db: db} }

// GetByKeys returns the treasure row of (pid, shopId) or (nil, nil).
func (r *TreasureRepo) GetByKeys(ctx context.Context, pid int64, shopID int32) (*Treasure, error) {
	t := &Treasure{}
	var next sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT id, pid, shop_id, COALESCE(product_detail,''), COALESCE(limit_product_detail,''), COALESCE(period,0), next_reset_time FROM treasure WHERE pid = ? AND shop_id = ? LIMIT 1",
		pid, shopID).
		Scan(&t.ID, &t.Pid, &t.ShopID, &t.ProductDetailJSON, &t.LimitProductDetailJSON, &t.Period, &next)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	t.NextReset = timeVal(next)
	return t, nil
}

// Insert inserts a treasure row and fills t.ID.
func (r *TreasureRepo) Insert(ctx context.Context, t *Treasure) error {
	now := time.Now()
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO treasure (insert_time, update_time, pid, shop_id, product_detail, limit_product_detail, period, next_reset_time) VALUES (?,?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), t.Pid, t.ShopID, t.ProductDetailJSON, t.LimitProductDetailJSON, t.Period, nullTime(t.NextReset))
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		t.ID = id
	}
	return nil
}

// Update persists the mutable fields of a treasure row.
func (r *TreasureRepo) Update(ctx context.Context, t *Treasure) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE treasure SET update_time=?, product_detail=?, limit_product_detail=?, period=?, next_reset_time=? WHERE id=?",
		nullTime(time.Now()), t.ProductDetailJSON, t.LimitProductDetailJSON, t.Period, nullTime(t.NextReset), t.ID)
	return err
}
