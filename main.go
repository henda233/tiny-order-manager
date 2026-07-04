package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/henda233/tiny-order-manager/manager"
)

const (
	// dbPath 为 SQLite 数据库文件路径。
	dbPath = "tiny-order-manager.db"

	// sessionSecret 为 gorilla/sessions CookieStore 的加密密钥。
	// 局域网单用户场景，硬编码即可。
	sessionSecret = "tiny-order-manager-secret-key-32b"

	// listenAddr 为 HTTP 服务器监听地址。
	// 局域网部署，绑定所有网卡。
	listenAddr = ":8080"
)

func main() {
	// ---- 数据库 ----
	db, err := InitDB(dbPath)
	if err != nil {
		log.Fatalf("InitDB: %v", err)
	}
	defer db.Close()

	if err := Migrate(db); err != nil {
		log.Fatalf("Migrate: %v", err)
	}

	if err := Seed(db); err != nil {
		log.Fatalf("Seed: %v", err)
	}

	// ---- 业务层 ----
	userManager := manager.NewUserManager(db)
	itemManager := manager.NewItemManager(db)
	orderManager := manager.NewOrderManager(db)

	if err := orderManager.InitOrderNum(); err != nil {
		log.Fatalf("InitOrderNum: %v", err)
	}

	// ---- Session ----
	store := sessions.NewCookieStore([]byte(sessionSecret))
	// 显式设置 Cookie 属性，确保手机端浏览器（夸克、Vivo、Edge 等）
	// 在 HTTP + 局域网 IP 场景下能正常保存 session Cookie。
	store.Options.SameSite = http.SameSiteLaxMode
	store.Options.Secure = false
	store.Options.Path = "/"

	// ---- 路由 ----
	mux := http.NewServeMux()

	RegisterRoutes(mux, Dependencies{
		UserManager:  userManager,
		ItemManager:  itemManager,
		OrderManager: orderManager,
		Store:        store,
	})

	// ---- 静态文件（前端页面） ----
	// Go 后端直接 serve front/ 目录，前后端同源，不需要 CORS。
	mux.Handle("GET /{path...}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/orders.html", http.StatusFound)
			return
		}
		http.FileServer(http.Dir("front")).ServeHTTP(w, r)
	}))

	// ---- 中间件 ----
	handler := LoggingMiddleware(mux)

	// ---- 启动 ----
	fmt.Printf("Tiny Order Manager 启动，监听 %s ...\n", listenAddr)
	if err := http.ListenAndServe(listenAddr, handler); err != nil {
		log.Fatalf("ListenAndServe: %v", err)
	}
}
