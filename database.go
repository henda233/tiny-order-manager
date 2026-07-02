package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// InitDB 打开 SQLite 数据库连接并配置连接池。
// SQLite 单写模型：MaxOpenConns=1 / MaxIdleConns=1。
// dbPath 为 SQLite 数据库文件路径，如果文件不存在会在首次写操作时自动创建。
func InitDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("sql.Open: %w", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("db.Ping: %w", err)
	}

	return db, nil
}

// Migrate 执行建表 DDL，使用 IF NOT EXISTS 保证幂等。
func Migrate(db *sql.DB) error {
	ddl := `
	CREATE TABLE IF NOT EXISTS users (
		user_id  INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT    NOT NULL UNIQUE,
		password TEXT    NOT NULL
	);

	CREATE TABLE IF NOT EXISTS items (
		item_id   INTEGER PRIMARY KEY AUTOINCREMENT,
		item_name TEXT    NOT NULL,
		options   TEXT    NOT NULL DEFAULT '[]',
		price     REAL    NOT NULL
	);

	CREATE TABLE IF NOT EXISTS orders (
		order_id      INTEGER PRIMARY KEY AUTOINCREMENT,
		item_id       INTEGER NOT NULL,
		order_num     INTEGER NOT NULL,
		order_options TEXT    NOT NULL DEFAULT '[]',
		notice        TEXT    NOT NULL DEFAULT '',
		order_time    TEXT    NOT NULL,
		edit_time     TEXT    NOT NULL,
		archive       INTEGER NOT NULL DEFAULT 0,
		FOREIGN KEY (item_id) REFERENCES items(item_id)
	);
	`

	_, err := db.Exec(ddl)
	if err != nil {
		return fmt.Errorf("Migrate: %w", err)
	}

	return nil
}

// Seed 插入默认数据。仅在 users 表为空时执行（幂等）。
// 默认用户：username="admin" / password="admin"（明文）。
func Seed(db *sql.DB) error {
	return WithTx(db, func(tx *sql.Tx) error {
		var count int
		if err := tx.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
			return fmt.Errorf("Seed count: %w", err)
		}
		if count > 0 {
			return nil
		}

		_, err := tx.Exec("INSERT INTO users (username, password) VALUES (?, ?)", "admin", "admin")
		if err != nil {
			return fmt.Errorf("Seed insert: %w", err)
		}

		return nil
	})
}

// WithTx 事务包装器。
// fn 返回非 nil 时自动回滚，否则提交。
func WithTx(db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("Begin: %w", err)
	}

	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}
