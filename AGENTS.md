# Tiny Order Manager

轻量级订单管理系统，面向小型餐饮店铺（早餐店等），纯局域网部署，局域网内移动端访问。

## Docs

- [项目技术文档](./docs/项目技术文档.md)
- [项目需求文档](./docs/项目需求文档.md)

## Project

- **Stack**: Go 1.26 + `net/http` (no framework) + SQLite (pure-Go `modernc.org/sqlite`) + gorilla/sessions
- **Frontend**: 纯 HTML+CSS+JS（无框架），前后端分离，前端通过 API 交互
- **Entry point**: `main.go` — 初始化 DB → Migrate → Seed → 创建 Manager → 注册路由 → 启动 HTTP 服务器
- **Module**: `github.com/henda233/tiny-order-manager`

## Commands

```bash
go build                  # 编译
go run .                  # 启动后端服务器（Go 直接 serve front/ 目录，前后端同源）
go test ./...             # 运行所有测试
cd front && uv run python -m http.server   # 启动前端开发服务器（可选，开发时用）
```

## Architecture

分层架构：`model` → `manager` → `handlers`，由 `main.go` 组装依赖并注入。

### 顶层文件（package main）

| 文件 | 职责 |
|------|------|
| `main.go` | 入口：初始化 DB、Manager、Session、路由、中间件，启动 HTTP 服务器，serve 静态文件 |
| `database.go` | `InitDB` / `Migrate` / `Seed` / `WithTx` 事务包装器 |
| `routers.go` | `Dependencies` 结构体 + `RegisterRoutes` 将 handler 注册到 mux |
| `middles.go` | `LoggingMiddleware`（日志记录）+ `AuthMiddleware`（session 认证） |

### model/ — 领域数据结构

- `User`、`Item`、`Order` 结构体，含 JSON 序列化/反序列化辅助方法
- `Options`（`[]string`）和 `OrderOptions`（`[]bool`）在 SQLite 中以 JSON TEXT 存储

### manager/ — 业务逻辑层

- `UserManager`：用户认证（`Authenticate`）
- `ItemManager`：商品 CRUD
- `OrderManager`：订单 CRUD + 归档/取消归档 + 订单号重置（orderNum 存内存）

### handlers/ — HTTP 处理器层

- `LoginHandler`：POST `/login`，session 登录
- `ItemHandler`：GET/POST/PUT/DELETE `/items`
- `OrderHandler`：GET/POST/PUT/DELETE `/orders` + `/orders/archived` + archive/unarchive/reset-num
- `response.go`：`writeJSON` / `writeError` 统一 JSON 响应工具

### front/ — 前端静态文件

- `login.html`、`items.html`、`orders.html`、`archived.html` 四个页面
- `js/config.js`：`BASE_URL` 配置 + `USE_MOCK` 开关
- `js/api.js`：API 调用封装
- `js/login.js`、`js/items.js`、`js/orders.js`、`js/archived.js`：各页面逻辑

### 数据模型

- **User**: userId, username, password（明文存储）
- **Item**: itemId, itemName, options([]string), price(float64)
- **Order**: orderId, itemId, orderNum（显示用订单号，可重置）, orderOptions([]bool，与 Item.options 一一对应), notice, orderTime, editTime, archive

### API 路由

| 方法 | 路由 | 认证 | 说明 |
|------|------|------|------|
| POST | `/login` | 无 | 用户登录 |
| GET | `/items` | 需 | 获取商品列表 |
| POST | `/items` | 需 | 新增商品 |
| PUT | `/items/{id}` | 需 | 修改商品 |
| DELETE | `/items/{id}` | 需 | 删除商品 |
| GET | `/orders` | 需 | 获取活跃订单列表 |
| GET | `/orders/archived` | 需 | 获取归档订单列表 |
| POST | `/orders` | 需 | 新增订单（下单） |
| PUT | `/orders/{id}` | 需 | 修改订单 |
| DELETE | `/orders/{id}` | 需 | 删除订单 |
| PUT | `/orders/{id}/archive` | 需 | 归档订单 |
| PUT | `/orders/{id}/unarchive` | 需 | 取消归档 |
| POST | `/orders/reset-num` | 需 | 重置订单号 |

## Conventions

- 只用 `net/http` 标准库，不引入第三方 HTTP 框架
- 前端纯 HTML/CSS/JS，不引入 React/Vue 等框架
- 前后端同源：Go 服务器直接 serve `front/` 目录，无需 CORS
- 密码明文存储（需求明确要求）
- 订单号（orderNum）作为全局变量存内存中，单用户不考虑并发
- 中间件模式：`LoggingMiddleware`（最外层） + `AuthMiddleware`（除 `/login` 外所有 API 路由）
- 测试文件与源文件同目录，使用 `_test.go` 后缀，测试用 `:memory:` SQLite
- Handler 通过构造函数注入依赖（Manager、Store），不依赖全局变量

## Notes

- 归档订单统计已实现：`archived.html` 页面包含统计摘要（归档总数、总金额、按商品分组统计）和归档订单列表（支持取消归档）
- 默认用户 `admin/admin` 在 `Seed()` 中自动创建（仅 users 表为空时）
- `.gitignore` 已排除 `*.db`、`tools`、`.reasonix`、`.vscode`、`*.exe`
