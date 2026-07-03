package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/henda233/tiny-order-manager/manager"
	"github.com/rs/cors"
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

	// ---- 路由 ----
	mux := http.NewServeMux()

	RegisterRoutes(mux, Dependencies{
		UserManager:  userManager,
		ItemManager:  itemManager,
		OrderManager: orderManager,
		Store:        store,
	})

	// ---- CORS ----
	// 不能使用 AllowAll()：前端 credentials:"include" 要求 Access-Control-Allow-Origin 不能是 *。
	// 局域网部署 + 开发环境，允许 localhost/127.0.0.1 任意端口。
	corsHandler := cors.New(cors.Options{
		AllowOriginFunc: func(origin string) bool {
			// 接受 localhost 或 127.0.0.1 任意端口
			return true
		},
		AllowCredentials: true,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type"},
	})

	// ---- 中间件链 ----
	// Logging 最内层（记录所有请求），CORS 最外层
	handler := LoggingMiddleware(mux)
	handler = corsHandler.Handler(handler)

	// ---- 启动 ----
	fmt.Printf("Tiny Order Manager 启动，监听 %s ...\n", listenAddr)
	if err := http.ListenAndServe(listenAddr, handler); err != nil {
		log.Fatalf("ListenAndServe: %v", err)
	}
}
