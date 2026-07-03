# Tiny Order Manager

轻量级订单管理系统，面向小型餐饮店铺（早餐店等），纯局域网部署，移动端浏览器访问。

## 技术栈

| 层 | 技术 |
|---|------|
| 后端 | Go 1.26 + `net/http`（标准库，无框架） |
| 数据库 | SQLite（`modernc.org/sqlite`，纯 Go，零 CGO 依赖） |
| 会话 | `gorilla/sessions`（CookieStore） |
| 前端 | 纯 HTML + CSS + JS，无框架 |

## 快速开始

```bash
# 编译
go build

# 启动（默认 :8080）
go run .

# 浏览器打开 http://localhost:8080
```

默认账户：`admin` / `admin`

## 功能

- 用户登录（session 认证）
- 商品管理（名称、自定义选项、价格）
- 订单管理（下单、修改、删除、归档/取消归档）
- 订单号自动递增，支持手动重置
- 纯局域网部署，移动端自适应

## 目录结构

```
├── main.go           # 入口：初始化、路由、启动
├── database.go       # 数据库初始化、迁移、种子数据
├── routers.go        # 路由注册与依赖注入
├── middles.go        # 日志 & 认证中间件
├── model/            # 领域数据结构（User, Item, Order）
├── manager/          # 业务逻辑层
├── handlers/         # HTTP 处理器
└── front/            # 前端静态页面
    ├── login.html
    ├── items.html
    ├── orders.html
    └── js/
```

## API

| 方法 | 路由 | 说明 |
|------|------|------|
| POST | `/login` | 用户登录 |
| GET | `/items` | 商品列表 |
| POST | `/items` | 新增商品 |
| PUT | `/items/{id}` | 修改商品 |
| DELETE | `/items/{id}` | 删除商品 |
| GET | `/orders` | 活跃订单 |
| GET | `/orders/archived` | 归档订单 |
| POST | `/orders` | 新增订单 |
| PUT | `/orders/{id}` | 修改订单 |
| DELETE | `/orders/{id}` | 删除订单 |
| PUT | `/orders/{id}/archive` | 归档 |
| PUT | `/orders/{id}/unarchive` | 取消归档 |
| POST | `/orders/reset-num` | 重置订单号 |

除 `/login` 外所有 API 需登录后调用。

## License

MIT
