package store

import (
	"context"
	"database/sql"
	"errors"
)

// ForbidRepo provides access to the `forbid_list` table.
type ForbidRepo struct {
	db *sql.DB
}

func NewForbidRepo(db *sql.DB) *ForbidRepo { return &ForbidRepo{db: db} }

// IsForbid reports whether the openId is in the forbid list.
func (r *ForbidRepo) IsForbid(ctx context.Context, openID string) (bool, error) {
	var one int
	err := r.db.QueryRowContext(ctx, "SELECT 1 FROM forbid_list WHERE open_id = ? LIMIT 1", openID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
