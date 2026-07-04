# 状态

已被解决。

# issue#1

在手机端平台上（夸克、Vivo浏览器和Edge浏览器）正常登录后（后端控制台确认成功登录）跳转到订单界面，随后立刻跳转回登录页面。

登录后直接访问`/orders.html`或者`/items.html`也会跳转回登录页面。

经过初步调查，我认为是手机端浏览器在登录时，没有成功保存服务器发送过来的Cookie，导致访问订单、商品等需要Cookie的页面时会被强制跳转。并且，我登录后，我直接在浏览器中访问后端API接口如`/items`时，后端返回`{"error":"未登录"}`，这进一步证实前面我对该问题原因的推测。

需要说明的是，在PC端的浏览器上项目正常运行。所以我推测是手机端浏览器本身行为的问题。

手机端浏览器难以开启开发者工具，无法查看控制台的报错。

## 问题解决复盘

### 根因

`gorilla/sessions` 的 `CookieStore` 默认不设置 `SameSite` 属性，导致登录成功后 `Set-Cookie` 响应头中缺失 `SameSite`：

```
Set-Cookie: tiny-order-session=xxxx; Path=/; Max-Age=2592000; HttpOnly
```

桌面端浏览器对缺失 `SameSite` 的 Cookie 处理宽松（默认视为 `Lax`），所以 PC 端正常。但手机端浏览器（夸克、Vivo 浏览器、Edge）在 **HTTP + 局域网 IP 地址** 这种非标准域名场景下，对未声明 `SameSite` 的 Cookie 策略更严格，直接拒绝保存该 Cookie。

### 修复

在 `main.go` 中初始化 `CookieStore` 后，显式设置 `SameSite` 及关键属性：

```go
store := sessions.NewCookieStore([]byte(sessionSecret))
store.Options.SameSite = http.SameSiteLaxMode
store.Options.Secure = false
store.Options.Path = "/"
```

修复后 `Set-Cookie` 响应头变为：

```
Set-Cookie: tiny-order-session=xxxx; Path=/; Max-Age=2592000; HttpOnly; SameSite=Lax
```

显式声明 `SameSite=Lax` 后，手机端浏览器明确按 `Lax` 语义处理（同站请求允许携带 Cookie），不再因缺失属性而拒绝。

### 选择 `SameSite=Lax` 的原因

- `SameSite=None`：强制要求 `Secure=true`，而 `Secure` Cookie 在 HTTP 连接上无效 —— 不可行。
- `SameSite=Strict`：过于严格，外部链接进入也不携带 Cookie —— 没必要。
- `SameSite=Lax`：同站请求正常携带 Cookie，跨站顶级导航也允许。项目前后端同源，完全满足需求。

### 改动范围

仅 `main.go` 一个文件，3 行配置（第 54-56 行）。