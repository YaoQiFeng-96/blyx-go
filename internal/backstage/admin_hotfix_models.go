package backstage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

// ---- fix_code / fix_design (shared table shape) ----

type dbFixRecord struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int64
	ServerUIDs string
	FileNames  string
	UserID     int64
	UserName   string
	FixTime    string
}

type fixRecordJSON struct {
	ID         int64    `json:"id"`
	ServerUIDs []int32  `json:"serverUids"`
	FileNames  []string `json:"fileNames"`
	UserID     int64    `json:"userId"`
	UserName   string   `json:"userName"`
	FixTime    string   `json:"fixTime"`
	InsertTime *int64   `json:"insertTime"`
	UpdateTime *int64   `json:"updateTime"`
}

func parseJSONInt32List(s string) []int32 {
	out := make([]int32, 0)
	if s == "" {
		return out
	}
	_ = json.Unmarshal([]byte(s), &out)
	if out == nil {
		out = make([]int32, 0)
	}
	return out
}

func parseJSONStringList(s string) []string {
	out := make([]string, 0)
	if s == "" {
		return out
	}
	_ = json.Unmarshal([]byte(s), &out)
	if out == nil {
		out = make([]string, 0)
	}
	return out
}

func encodeJSONInt32List(v []int32) string {
	if v == nil {
		v = make([]int32, 0)
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func encodeJSONStringList(v []string) string {
	if v == nil {
		v = make([]string, 0)
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func (r *dbFixRecord) toJSON() *fixRecordJSON {
	return &fixRecordJSON{
		ID:         r.ID,
		ServerUIDs: parseJSONInt32List(r.ServerUIDs),
		FileNames:  parseJSONStringList(r.FileNames),
		UserID:     r.UserID,
		UserName:   r.UserName,
		FixTime:    r.FixTime,
		InsertTime: msPtr(r.InsertTime),
		UpdateTime: msPtr(r.UpdateTime),
	}
}

func insertFixRecord(ctx context.Context, db *sql.DB, table string, r *dbFixRecord) error {
	now := time.Now().Truncate(time.Second)
	r.InsertTime, r.UpdateTime = now, now
	res, err := db.ExecContext(ctx,
		"INSERT INTO "+table+" (insert_time, update_time, server_uids, file_names, user_id, user_name, fix_time) VALUES (?,?,?,?,?,?,?)",
		r.InsertTime, r.UpdateTime, r.ServerUIDs, r.FileNames, r.UserID, r.UserName, r.FixTime)
	if err != nil {
		return err
	}
	r.ID, _ = res.LastInsertId()
	return nil
}

const fixRecordCols = "insert_time, update_time, id, COALESCE(server_uids,''), COALESCE(file_names,''), user_id, COALESCE(user_name,''), COALESCE(fix_time,'')"

func scanFixRecord(sc interface{ Scan(dest ...any) error }) (*dbFixRecord, error) {
	r := &dbFixRecord{}
	var it, ut sql.NullTime
	if err := sc.Scan(&it, &ut, &r.ID, &r.ServerUIDs, &r.FileNames, &r.UserID, &r.UserName, &r.FixTime); err != nil {
		return nil, err
	}
	r.InsertTime, r.UpdateTime = timeVal(it), timeVal(ut)
	return r, nil
}

func getFixRecordByID(ctx context.Context, db *sql.DB, table string, id int64) (*dbFixRecord, error) {
	r, err := scanFixRecord(db.QueryRowContext(ctx, "SELECT "+fixRecordCols+" FROM "+table+" WHERE id = ? LIMIT 1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return r, err
}

func queryFixRecordsPage(ctx context.Context, db *sql.DB, table string, page, limit int) (int64, []*dbFixRecord, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 50
	}
	var count int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table).Scan(&count); err != nil {
		return 0, nil, err
	}
	rows, err := db.QueryContext(ctx, "SELECT "+fixRecordCols+" FROM "+table+" ORDER BY id DESC LIMIT ?, ?", (page-1)*limit, limit)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*dbFixRecord, 0)
	for rows.Next() {
		r, err := scanFixRecord(rows)
		if err != nil {
			return 0, nil, err
		}
		out = append(out, r)
	}
	return count, out, rows.Err()
}

// ---- fix_code_result / fix_design_result (shared table shape) ----

type dbFixResult struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int64
	FixID      int64
	ServerUID  int32
	ServerID   int32
	Name       string
	Status     int32
	Code       int32
	Message    string
}

type fixResultJSON struct {
	ID         int64  `json:"id"`
	FixID      int64  `json:"fixId"`
	ServerUID  int32  `json:"serverUid"`
	ServerID   int32  `json:"serverId"`
	Name       string `json:"name"`
	Status     int32  `json:"status"`
	Code       int32  `json:"code"`
	Message    string `json:"message"`
	InsertTime *int64 `json:"insertTime"`
	UpdateTime *int64 `json:"updateTime"`
}

func (r *dbFixResult) toJSON() *fixResultJSON {
	return &fixResultJSON{
		ID:         r.ID,
		FixID:      r.FixID,
		ServerUID:  r.ServerUID,
		ServerID:   r.ServerID,
		Name:       r.Name,
		Status:     r.Status,
		Code:       r.Code,
		Message:    r.Message,
		InsertTime: msPtr(r.InsertTime),
		UpdateTime: msPtr(r.UpdateTime),
	}
}

func insertFixResult(ctx context.Context, db *sql.DB, table string, r *dbFixResult) error {
	now := time.Now().Truncate(time.Second)
	r.InsertTime, r.UpdateTime = now, now
	res, err := db.ExecContext(ctx,
		"INSERT INTO "+table+" (insert_time, update_time, fix_id, server_uid, server_id, name, status, code, message) VALUES (?,?,?,?,?,?,?,?,?)",
		r.InsertTime, r.UpdateTime, r.FixID, r.ServerUID, r.ServerID, r.Name, r.Status, r.Code, r.Message)
	if err != nil {
		return err
	}
	r.ID, _ = res.LastInsertId()
	return nil
}

const fixResultCols = "insert_time, update_time, id, fix_id, server_uid, server_id, COALESCE(name,''), status, code, COALESCE(message,'')"

func scanFixResult(sc interface{ Scan(dest ...any) error }) (*dbFixResult, error) {
	r := &dbFixResult{}
	var it, ut sql.NullTime
	if err := sc.Scan(&it, &ut, &r.ID, &r.FixID, &r.ServerUID, &r.ServerID, &r.Name, &r.Status, &r.Code, &r.Message); err != nil {
		return nil, err
	}
	r.InsertTime, r.UpdateTime = timeVal(it), timeVal(ut)
	return r, nil
}

func queryFixResultsByFixID(ctx context.Context, db *sql.DB, table string, fixID int64) ([]*dbFixResult, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+fixResultCols+" FROM "+table+" WHERE fix_id = ?", fixID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbFixResult, 0)
	for rows.Next() {
		r, err := scanFixResult(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func updateFixResult(ctx context.Context, db *sql.DB, table string, r *dbFixResult) error {
	r.UpdateTime = time.Now().Truncate(time.Second)
	_, err := db.ExecContext(ctx, "UPDATE "+table+" SET update_time=?, status=?, code=?, message=? WHERE id=?",
		r.UpdateTime, r.Status, r.Code, r.Message, r.ID)
	return err
}
