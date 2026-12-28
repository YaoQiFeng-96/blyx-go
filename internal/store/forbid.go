package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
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

// ReplaceAll ports game ForbidListService.deleteAll+insertAll: delete every
// forbid_list row and insert the new open_ids (deduplicated; the table has a
// NOT NULL id without AUTO_INCREMENT, so ids are allocated from MAX(id)+1).
func (r *ForbidRepo) ReplaceAll(ctx context.Context, openIDs []string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, "DELETE FROM forbid_list"); err != nil {
		return err
	}
	if len(openIDs) > 0 {
		var maxID int64
		if err := tx.QueryRowContext(ctx, "SELECT COALESCE(MAX(id),0) FROM forbid_list").Scan(&maxID); err != nil {
			return err
		}
		now := time.Now().Truncate(time.Second)
		seen := make(map[string]bool, len(openIDs))
		for _, openID := range openIDs {
			if seen[openID] {
				continue
			}
			seen[openID] = true
			maxID++
			if _, err := tx.ExecContext(ctx,
				"INSERT INTO forbid_list (insert_time, update_time, id, open_id) VALUES (?,?,?,?)",
				now, now, maxID, openID); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
