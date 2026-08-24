// Package store 提供 SQLite 持久化（建表迁移 + 各实体 CRUD），使用纯 Go 驱动 modernc.org/sqlite。
package store

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"

	"task226-qcrule/internal/model"
)

// DB 封装数据库连接与迁移。
type DB struct {
	*sql.DB
}

// Open 打开（必要时创建）SQLite 数据库并执行建表迁移。
func Open(path string) (*DB, error) {
	sqldb, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, model.WrapErr("store.Open sql.Open", err)
	}
	// 单一写连接，避免并发写竞争；WAL 提升读并发。
	sqldb.SetMaxOpenConns(1)
	if _, err := sqldb.Exec("PRAGMA journal_mode=WAL;"); err != nil {
		_ = sqldb.Close()
		return nil, model.WrapErr("store.Open pragma WAL", err)
	}
	if _, err := sqldb.Exec("PRAGMA foreign_keys=ON;"); err != nil {
		_ = sqldb.Close()
		return nil, model.WrapErr("store.Open pragma FK", err)
	}
	db := &DB{DB: sqldb}
	if err := db.migrate(); err != nil {
		_ = sqldb.Close()
		return nil, err
	}
	return db, nil
}

// Close 关闭连接。
func (db *DB) Close() error {
	return db.DB.Close()
}

// migrate 建表（幂等）。
func (db *DB) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS test_projects (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			code TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			unit TEXT NOT NULL,
			state TEXT NOT NULL,
			sealed_at TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS control_batches (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			lot_no TEXT NOT NULL,
			serial_no TEXT NOT NULL,
			target_mean REAL NOT NULL,
			target_sd REAL NOT NULL,
			state TEXT NOT NULL,
			received_at TEXT NOT NULL,
			created_at TEXT NOT NULL,
			UNIQUE(project_id, serial_no)
		);`,
		`CREATE TABLE IF NOT EXISTS qc_results (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			batch_id INTEGER NOT NULL,
			serial_no TEXT NOT NULL,
			value REAL NOT NULL,
			unit TEXT NOT NULL,
			measured_at TEXT NOT NULL,
			instrument TEXT NOT NULL,
			state TEXT NOT NULL,
			rule_version_id INTEGER NOT NULL DEFAULT 0,
			z_score REAL NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS instrument_events (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			instrument TEXT NOT NULL,
			kind TEXT NOT NULL,
			occurred_at TEXT NOT NULL,
			note TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS rule_versions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			n_sigma REAL NOT NULL,
			min_sigma REAL NOT NULL,
			state TEXT NOT NULL,
			effective_at TEXT NOT NULL,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS drift_metrics (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			batch_id INTEGER NOT NULL,
			rule_version_id INTEGER NOT NULL,
			window_start TEXT NOT NULL,
			window_end TEXT NOT NULL,
			mean REAL NOT NULL,
			std_dev REAL NOT NULL,
			target_mean REAL NOT NULL,
			target_sd REAL NOT NULL,
			mean_shift REAL NOT NULL,
			var_ratio REAL NOT NULL,
			reason TEXT NOT NULL,
			computed_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS review_decisions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			drift_id INTEGER NOT NULL,
			reason TEXT NOT NULL,
			operator TEXT NOT NULL,
			conclusion TEXT NOT NULL,
			note TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS audit_snapshots (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			batch_id INTEGER NOT NULL,
			rule_version_id INTEGER NOT NULL,
			title TEXT NOT NULL,
			payload TEXT NOT NULL,
			frozen_at TEXT NOT NULL,
			created_at TEXT NOT NULL
		);`,
	}
	for i, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return model.WrapErr(fmt.Sprintf("store.migrate stmt#%d", i), err)
		}
	}
	return nil
}

// nowISO 返回本地时区（UTC+8）ISO 时间字符串，用于持久化一致。
func nowISO() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

// iso 将 time.Time 格式化为持久化字符串。
func iso(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

// parseISO 解析持久化时间字符串。
func parseISO(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

// parseOpt 解析可选时间字符串（空串返回 nil）。
func parseOpt(s string) *time.Time {
	if s == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return nil
	}
	return &t
}

// isUniqueErr 判断是否为唯一约束冲突。
func isUniqueErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return contains(msg, "UNIQUE") || contains(msg, "unique constraint")
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
