// Package store is the MySQL data access layer (replaces gaming-db DAOs).
//
// The Go rewrite intentionally keeps the existing database schema of the Java
// server untouched, so both servers can share the same MySQL instance.
package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/go-sql-driver/mysql"
)

// Open opens a MySQL connection pool and pings it.
func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(16)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

// IsDuplicateKey reports whether err is MySQL error 1062 (duplicate entry).
func IsDuplicateKey(err error) bool {
	var me *mysql.MySQLError
	if errors.As(err, &me) {
		return me.Number == 1062
	}
	return false
}

// IsNoSuchTable reports whether err is MySQL error 1146 (table doesn't exist).
func IsNoSuchTable(err error) bool {
	var me *mysql.MySQLError
	if errors.As(err, &me) {
		return me.Number == 1146
	}
	return false
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func parseBool(s string) bool {
	return s == "true" || s == "1" || s == "TRUE"
}

func nullTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	// MySQL DATETIME(0) rounds fractional seconds up (e.g. 12:00:00.9 -> 12:00:01),
	// which would make a freshly created player's forbid_end_time look like the
	// future on the next login. Truncate like the Java ORM does.
	return t.Truncate(time.Second)
}

func timeVal(t sql.NullTime) time.Time {
	if t.Valid {
		return t.Time
	}
	return time.Time{}
}
