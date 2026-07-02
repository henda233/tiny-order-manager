package main

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// setupTestDB 在临时目录中创建测试用 SQLite 数据库，
// 返回已初始化并完成 Migrate 的 *sql.DB。
// 测试结束后 t.TempDir() 自动清理。
func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// ==================== InitDB ====================

func TestInitDB_Normal(t *testing.T) {
	db := setupTestDB(t)

	if err := db.Ping(); err != nil {
		t.Fatalf("Ping after InitDB failed: %v", err)
	}

	stats := db.Stats()
	if stats.MaxOpenConnections != 1 {
		t.Fatalf("expected MaxOpenConns=1, got %d", stats.MaxOpenConnections)
	}
}

// func TestInitDB_InvalidPath(t *testing.T) {
// 	// 传递一个不存在的目录路径（包含 \0 等非法字符在 Windows 上难构造），
// 	// 这里用一个明显不可能的文件路径。
// 	db, err := InitDB("")
// 	if err == nil {
// 		db.Close()
// 		t.Fatal("expected error for empty path, got nil")
// 	}
// }

// ==================== Migrate ====================

func TestMigrate_CreateTables(t *testing.T) {
	db := setupTestDB(t)

	if err := Migrate(db); err != nil {
		t.Fatalf("Migrate failed: %v", err)
	}

	rows, err := db.Query("SELECT name FROM sqlite_master WHERE type='table' AND name IN ('users','items','orders') ORDER BY name")
	if err != nil {
		t.Fatalf("query sqlite_master failed: %v", err)
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan failed: %v", err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows iteration error: %v", err)
	}

	if len(names) != 3 {
		t.Fatalf("expected 3 tables, got %d: %v", len(names), names)
	}

	expected := []string{"items", "orders", "users"}
	for i, want := range expected {
		if names[i] != want {
			t.Fatalf("table[%d]: expected %q, got %q", i, want, names[i])
		}
	}
}

func TestMigrate_Idempotent(t *testing.T) {
	db := setupTestDB(t)

	if err := Migrate(db); err != nil {
		t.Fatalf("first Migrate failed: %v", err)
	}
	if err := Migrate(db); err != nil {
		t.Fatalf("second Migrate (idempotent) failed: %v", err)
	}

	// 确认表数量仍为 3
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name IN ('users','items','orders')").Scan(&count); err != nil {
		t.Fatalf("count tables failed: %v", err)
	}
	if count != 3 {
		t.Fatalf("expected 3 tables after second Migrate, got %d", count)
	}
}

// ==================== Seed ====================

func TestSeed_FirstRun(t *testing.T) {
	db := setupTestDB(t)
	if err := Migrate(db); err != nil {
		t.Fatalf("Migrate failed: %v", err)
	}

	if err := Seed(db); err != nil {
		t.Fatalf("Seed failed: %v", err)
	}

	var (
		username string
		password string
	)
	if err := db.QueryRow("SELECT username, password FROM users WHERE username = ?", "admin").Scan(&username, &password); err != nil {
		t.Fatalf("query admin user failed: %v", err)
	}

	if username != "admin" {
		t.Fatalf("expected username 'admin', got %q", username)
	}
	if password != "admin" {
		t.Fatalf("expected password 'admin' (plaintext), got %q", password)
	}
}

func TestSeed_Idempotent(t *testing.T) {
	db := setupTestDB(t)
	if err := Migrate(db); err != nil {
		t.Fatalf("Migrate failed: %v", err)
	}

	if err := Seed(db); err != nil {
		t.Fatalf("first Seed failed: %v", err)
	}
	if err := Seed(db); err != nil {
		t.Fatalf("second Seed (idempotent) failed: %v", err)
	}

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		t.Fatalf("count users failed: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 user after second Seed, got %d", count)
	}
}
