package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/sessions"
)

// responseWriter 包装 http.ResponseWriter，捕获响应状态码。
// 默认状态码为 200（WriteHeader 未被显式调用时）。
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader 覆写原始 WriteHeader，记录状态码后调用原始方法。
// 仅首次调用生效，后续调用忽略。
func (rw *responseWriter) WriteHeader(code int) {
	if rw.statusCode == 0 {
		rw.statusCode = code
	}
	rw.ResponseWriter.WriteHeader(code)
}

// LoggingMiddleware 记录每个请求的方法、路径、响应状态码和处理耗时。
// 作为最外层中间件，包装所有路由。
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rw := &responseWriter{
			ResponseWriter: w,
			statusCode:     0,
		}

		next.ServeHTTP(rw, r)

		// 如果 handler 从未调用 WriteHeader（例如只调用了 Write），默认为 200
		if rw.statusCode == 0 {
			rw.statusCode = http.StatusOK
		}

		log.Printf("[%s] %s - %d (%s)", r.Method, r.URL.Path, rw.statusCode, time.Since(start))
	})
}

// AuthMiddleware 验证 session 中是否存在 "userId"，未登录返回 401 JSON。
// store 为 gorilla/sessions 的 CookieStore，由 main.go 创建后注入。
// 仅包装需要认证的路由（/items、/orders 等），/login 不经过此中间件。
func AuthMiddleware(store *sessions.CookieStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session, _ := store.Get(r, "tiny-order-session")

			userID, ok := session.Values["userId"]
			if !ok || userID == nil {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"error":"未登录"}`))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
