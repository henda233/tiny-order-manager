package main

import (
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/henda233/tiny-order-manager/handlers"
	"github.com/henda233/tiny-order-manager/manager"
)

// Dependencies 汇总 handlers 层需要的全部依赖。
type Dependencies struct {
	UserManager  *manager.UserManager
	ItemManager  *manager.ItemManager
	OrderManager *manager.OrderManager
	Store        *sessions.CookieStore
}

// RegisterRoutes 将各 handler 注册到 mux。
// 除 POST /login 外，所有路由均经 AuthMiddleware 认证。
func RegisterRoutes(mux *http.ServeMux, deps Dependencies) {
	auth := AuthMiddleware(deps.Store)

	loginH := handlers.NewLoginHandler(deps.UserManager, deps.Store)
	itemH := handlers.NewItemHandler(deps.ItemManager)
	orderH := handlers.NewOrderHandler(deps.OrderManager)

	// ---- 登录（无认证） ----
	mux.HandleFunc("POST /login", loginH.Login)

	// ---- 商品（需认证） ----
	mux.Handle("GET /items", auth(http.HandlerFunc(itemH.List)))
	mux.Handle("POST /items", auth(http.HandlerFunc(itemH.Create)))
	mux.Handle("PUT /items/{id}", auth(http.HandlerFunc(itemH.Update)))
	mux.Handle("DELETE /items/{id}", auth(http.HandlerFunc(itemH.Delete)))

	// ---- 订单（需认证） ----
	mux.Handle("GET /orders", auth(http.HandlerFunc(orderH.List)))
	mux.Handle("GET /orders/archived", auth(http.HandlerFunc(orderH.ListArchived)))
	mux.Handle("POST /orders", auth(http.HandlerFunc(orderH.Create)))
	mux.Handle("PUT /orders/{id}", auth(http.HandlerFunc(orderH.Update)))
	mux.Handle("DELETE /orders/{id}", auth(http.HandlerFunc(orderH.Delete)))
	mux.Handle("PUT /orders/{id}/archive", auth(http.HandlerFunc(orderH.Archive)))
	mux.Handle("PUT /orders/{id}/unarchive", auth(http.HandlerFunc(orderH.Unarchive)))
	mux.Handle("POST /orders/reset-num", auth(http.HandlerFunc(orderH.ResetNum)))
}
