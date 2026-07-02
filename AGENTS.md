# Tiny Order Manager

轻量级订单管理系统，面向小型餐饮店铺（早餐店等），纯局域网部署，局域网内移动端访问。

## Docs

- [项目技术文档](./docs/项目技术文档.md)
- [项目需求文档](./docs/项目需求文档.md)

## Project

- **Stack**: Go 1.26 + `net/http` (no framework) + SQLite (pure-Go `modernc.org/sqlite`) + gorilla/sessions
- **Frontend**: 纯 HTML+CSS+JS（无框架），前后端分离，前端通过 API 交互
- **Entry point**: `main.go` — HTTP 服务器初始化、路由与中间件注册
- **Module**: `github.com/henda233/tiny-order-manager`

## Commands

```bash
go build                  # 编译
go run .                  # 启动后端服务器
go test ./...             # 运行所有测试
cd front && uv run python -m http.server   # 启动前端开发服务器
```

## Architecture

按技术文档规划的目录结构：[这里](./docs/项目技术文档.md#51-目录结构)

### 数据模型

- **User**: userId, username, password（明文存储）
- **Item**: itemId, itemName, options([]string), price(float32)
- **Order**: orderId, itemId, orderNum（显示用订单号，可重置）, orderOptions([]bool，与 Item.options 一一对应), notice, orderTime, editTime, archive

### API 路由

| 方法 | 路由 | 说明 |
|------|------|------|
| POST | `/login` | 用户登录 |
| GET | `/items` | 获取商品列表 |
| POST | `/items` | 新增商品 |
| PUT | `/items/{id}` | 修改商品 |
| DELETE | `/items/{id}` | 删除商品 |
| GET | `/orders` | 获取活跃订单列表 |
| GET | `/orders/archived` | 获取归档订单列表 |
| POST | `/orders` | 新增订单（下单） |
| PUT | `/orders/{id}` | 修改订单 |
| DELETE | `/orders/{id}` | 删除订单 |
| PUT | `/orders/{id}/archive` | 归档订单 |
| PUT | `/orders/{id}/unarchive` | 取消归档 |
| POST | `/orders/reset-num` | 重置订单号 |

## Conventions

- 只用 `net/http` 标准库，不引入第三方 HTTP 框架
- 前端纯 HTML/CSS/JS，不引入 React/Vue 等框架
- 前后端分离：后端返回 JSON，前端通过 fetch 调用 API
- 密码明文存储（需求明确要求）
- 订单号（orderNum）作为全局变量存内存中，单用户不考虑并发
- 中间件模式：日志记录 + session cookie 验证
- 测试文件放在 `tests/` 目录

## Notes

- 归档订单统计功能暂不实现（需求文档标记为 TODO）
- 项目当前处于初始阶段，`main.go` 为空壳，其他 Go 文件尚未创建
- .gitignore 已排除 `*.db`、`tools`、`.reasonix`、`.vscode`
