package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/sessions"
	"github.com/henda233/tiny-order-manager/manager"
	_ "modernc.org/sqlite"
)

// setupLoginTestDB 创建内存数据库 + users 表 + 种子用户 admin/admin。
func setupLoginTestDB(t *testing.T) (*sql.DB, *sessions.CookieStore) {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
		user_id  INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL
	)`)
	if err != nil {
		t.Fatalf("create users table: %v", err)
	}

	_, err = db.Exec("INSERT INTO users (username, password) VALUES (?, ?)", "admin", "admin")
	if err != nil {
		t.Fatalf("insert default user: %v", err)
	}

	store := sessions.NewCookieStore([]byte("test-secret-key-32-bytes!!!"))
	return db, store
}

func TestLoginHandler_Success(t *testing.T) {
	db, store := setupLoginTestDB(t)
	um := manager.NewUserManager(db)

	h := NewLoginHandler(um, store)

	body := `{"username":"admin","password":"admin"}`
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Login(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	// 验证响应体
	var resp struct {
		UserID   int    `json:"userId"`
		Username string `json:"username"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.UserID != 1 {
		t.Fatalf("userId = %d, want 1", resp.UserID)
	}
	if resp.Username != "admin" {
		t.Fatalf("username = %s, want admin", resp.Username)
	}

	// 验证 Set-Cookie 存在
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected Set-Cookie header")
	}
}

func TestLoginHandler_WrongPassword(t *testing.T) {
	db, store := setupLoginTestDB(t)
	um := manager.NewUserManager(db)

	h := NewLoginHandler(um, store)

	body := `{"username":"admin","password":"wrong"}`
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Login(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}

	var errResp struct {
		Error string `json:"error"`
	}
	json.NewDecoder(rec.Body).Decode(&errResp)
	if errResp.Error != "用户名或密码错误" {
		t.Fatalf("error = %s, want 用户名或密码错误", errResp.Error)
	}
}

func TestLoginHandler_EmptyFields(t *testing.T) {
	db, store := setupLoginTestDB(t)
	um := manager.NewUserManager(db)

	h := NewLoginHandler(um, store)

	tests := []struct {
		name string
		body string
	}{
		{"empty username", `{"username":"","password":"admin"}`},
		{"empty password", `{"username":"admin","password":""}`},
		{"both empty", `{"username":"","password":""}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			h.Login(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestLoginHandler_BadJSON(t *testing.T) {
	db, store := setupLoginTestDB(t)
	um := manager.NewUserManager(db)

	h := NewLoginHandler(um, store)

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader("not-json"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Login(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
