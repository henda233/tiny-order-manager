package manager

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

// setupUserTestDB 创建内存数据库并建 users 表 + 插入默认用户 admin/admin。
func setupUserTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
		user_id  INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT    NOT NULL UNIQUE,
		password TEXT    NOT NULL
	)`)
	if err != nil {
		t.Fatalf("create users table: %v", err)
	}

	_, err = db.Exec("INSERT INTO users (username, password) VALUES (?, ?)", "admin", "admin")
	if err != nil {
		t.Fatalf("insert default user: %v", err)
	}

	return db
}

// ==================== Authenticate ====================

func TestAuthenticate_Success(t *testing.T) {
	db := setupUserTestDB(t)
	m := NewUserManager(db)

	user, err := m.Authenticate("admin", "admin")
	if err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}
	if user.Username != "admin" {
		t.Fatalf("expected username 'admin', got %q", user.Username)
	}
	if user.UserID != 1 {
		t.Fatalf("expected UserID 1, got %d", user.UserID)
	}
}

func TestAuthenticate_WrongPassword(t *testing.T) {
	db := setupUserTestDB(t)
	m := NewUserManager(db)

	_, err := m.Authenticate("admin", "wrong")
	if err == nil {
		t.Fatal("expected error for wrong password, got nil")
	}
	if err.Error() != "用户名或密码错误" {
		t.Fatalf("expected '用户名或密码错误', got %q", err.Error())
	}
}

func TestAuthenticate_WrongUsername(t *testing.T) {
	db := setupUserTestDB(t)
	m := NewUserManager(db)

	_, err := m.Authenticate("nobody", "admin")
	if err == nil {
		t.Fatal("expected error for wrong username, got nil")
	}
	if err.Error() != "用户名或密码错误" {
		t.Fatalf("expected '用户名或密码错误', got %q", err.Error())
	}
}
