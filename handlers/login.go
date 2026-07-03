package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/henda233/tiny-order-manager/manager"
	"github.com/henda233/tiny-order-manager/model"
)

// LoginHandler 处理用户登录请求。
type LoginHandler struct {
	userManager *manager.UserManager
	store       *sessions.CookieStore
}

// NewLoginHandler 创建 LoginHandler 实例。
func NewLoginHandler(um *manager.UserManager, store *sessions.CookieStore) *LoginHandler {
	return &LoginHandler{userManager: um, store: store}
}

// Login 处理 POST /login。
// 请求体：{"username":"...", "password":"..."}
// 成功：200 + {"userId":1, "username":"admin"}，同时写入 session cookie。
// 失败：401 + {"error":"用户名或密码错误"}。
func (h *LoginHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}

	if req.Username == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "用户名和密码不能为空")
		return
	}

	user, err := h.userManager.Authenticate(req.Username, req.Password)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "用户名或密码错误")
		return
	}

	// 写入 session
	session, _ := h.store.Get(r, "tiny-order-session")
	session.Values["userId"] = user.UserID
	if err := session.Save(r, w); err != nil {
		writeError(w, http.StatusInternalServerError, "session 保存失败")
		return
	}

	writeJSON(w, http.StatusOK, model.User{
		UserID:   user.UserID,
		Username: user.Username,
		// Password 不返回
	})
}
