package main

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/sessions"
)

// ---- LoggingMiddleware ----

func TestLoggingMiddleware(t *testing.T) {
	// 在 handler 显式设置状态码的场景
	t.Run("with explicit status", func(t *testing.T) {
		var buf bytes.Buffer
		oldOutput := log.Writer()
		log.SetOutput(&buf)
		defer log.SetOutput(oldOutput)

		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte("ok"))
		})
		mw := LoggingMiddleware(handler)

		req := httptest.NewRequest(http.MethodPost, "/items", nil)
		rec := httptest.NewRecorder()

		mw.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusCreated)
		}

		logStr := buf.String()
		if logStr == "" {
			t.Error("expected log output, got empty")
		}
	})

	// handler 不显式调 WriteHeader，默认 200 的场景
	t.Run("with default 200", func(t *testing.T) {
		var buf bytes.Buffer
		oldOutput := log.Writer()
		log.SetOutput(&buf)
		defer log.SetOutput(oldOutput)

		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("hello"))
		})
		mw := LoggingMiddleware(handler)

		req := httptest.NewRequest(http.MethodGet, "/orders", nil)
		rec := httptest.NewRecorder()

		mw.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}

		if buf.String() == "" {
			t.Error("expected log output, got empty")
		}
	})
}

// ---- AuthMiddleware ----

// newTestCookieStore 创建测试用 CookieStore，使用固定 key 方便测试。
func newTestCookieStore() *sessions.CookieStore {
	return sessions.NewCookieStore([]byte("test-secret-key-32-bytes!!!"))
}

// loginAndGetCookie 模拟登录：存入 userId 后返回客户端收到的 cookie 值。
func loginAndGetCookie(t *testing.T, store *sessions.CookieStore, userID int) string {
	t.Helper()

	rec := httptest.NewRecorder()
	session, _ := store.Get(httptest.NewRequest(http.MethodGet, "/", nil), "tiny-order-session")
	session.Values["userId"] = userID
	if err := session.Save(httptest.NewRequest(http.MethodGet, "/", nil), rec); err != nil {
		t.Fatalf("session.Save: %v", err)
	}

	// 从 Set-Cookie header 提取 cookie 值
	resp := rec.Result()
	cookies := resp.Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected Set-Cookie in response")
	}
	return cookies[0].Value
}

func TestAuthMiddleware_NoCookie(t *testing.T) {
	store := newTestCookieStore()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("protected"))
	})
	mw := AuthMiddleware(store)(handler)

	req := httptest.NewRequest(http.MethodGet, "/items", nil)
	// 不带 cookie
	rec := httptest.NewRecorder()

	mw.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}

	body := rec.Body.String()
	if body != `{"error":"未登录"}` {
		t.Errorf("body = %s, want %s", body, `{"error":"未登录"}`)
	}
}

func TestAuthMiddleware_ValidSession(t *testing.T) {
	store := newTestCookieStore()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("protected data"))
	})
	mw := AuthMiddleware(store)(handler)

	cookieValue := loginAndGetCookie(t, store, 1)

	req := httptest.NewRequest(http.MethodGet, "/items", nil)
	req.AddCookie(&http.Cookie{
		Name:  "tiny-order-session",
		Value: cookieValue,
	})
	rec := httptest.NewRecorder()

	mw.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.String() != "protected data" {
		t.Errorf("body = %s, want %s", rec.Body.String(), "protected data")
	}
}

func TestAuthMiddleware_InvalidSessionValue(t *testing.T) {
	store := newTestCookieStore()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mw := AuthMiddleware(store)(handler)

	req := httptest.NewRequest(http.MethodGet, "/items", nil)
	// 带上一个伪造的 cookie（内容无效）
	req.AddCookie(&http.Cookie{
		Name:  "tiny-order-session",
		Value: "not-a-real-session",
	})
	rec := httptest.NewRecorder()

	mw.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}
