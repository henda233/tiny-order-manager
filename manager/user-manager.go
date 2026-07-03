// Package manager 提供订单管理系统的业务逻辑层。
// 各 Manager 通过构造函数注入 *sql.DB，不依赖全局数据库连接。
package manager

import (
	"database/sql"
	"fmt"

	"github.com/henda233/tiny-order-manager/model"
)

// UserManager 管理用户认证相关操作。
type UserManager struct {
	db *sql.DB
}

// NewUserManager 创建 UserManager 实例。
func NewUserManager(db *sql.DB) *UserManager {
	return &UserManager{db: db}
}

// Authenticate 验证用户名和密码。
// 验证成功返回用户信息；用户名不存在或密码不匹配返回 error。
func (m *UserManager) Authenticate(username, password string) (*model.User, error) {
	var user model.User
	err := m.db.QueryRow(
		"SELECT user_id, username, password FROM users WHERE username = ? AND password = ?",
		username, password,
	).Scan(&user.UserID, &user.Username, &user.Password)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("用户名或密码错误")
	}
	if err != nil {
		return nil, fmt.Errorf("Authenticate: %w", err)
	}
	return &user, nil
}
