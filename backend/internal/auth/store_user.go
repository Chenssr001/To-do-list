package auth

import (
	"database/sql"
	"errors"
	"strings"
)

// ErrUsernameTaken 表示用户名已经被占用了。
var ErrUsernameTaken = errors.New("用户名已被占用")

// ErrUserNotFound 表示这个用户名根本不存在。
// 注意：接口层在登录失败时一律说「用户名或密码错误」。
var ErrUserNotFound = errors.New("用户不存在")

// GetUserByUsername 按用户名查用户，连密码哈希一起返回（登录时要拿它比对）
func (r *SQLiteRepository) GetUserByUsername(username string) (User, string, error) {
	var user User
	var hash string

	err := r.db.QueryRow(
		"SELECT id, username, password_hash FROM users WHERE username = ?",
		username,
	).Scan(&user.ID, &user.Username, &hash)

	if errors.Is(err, sql.ErrNoRows) {
		// 特殊错误：用户不存在
		return User{}, "", ErrUserNotFound
	}
	if err != nil {
		// 错误：库连接断了
		return User{}, "", err
	}
	return user, hash, nil
}

// CreateUser 插入一个新用户，返回不带密码的 User。
func (r *SQLiteRepository) CreateUser(username, passwordHash string) (User, error) {
	result, err := r.db.Exec(
		"INSERT INTO users (username, password_hash) VALUES (?, ?)",
		username, passwordHash,
	)
	if err != nil {
		// 错误：磁盘满了
		// 触发唯一约束时，SQLite 的报错文本里带 "UNIQUE constraint failed"。
		if strings.Contains(err.Error(), "UNIQUE") {
			// 特殊错误：用户名已被占用
			return User{}, ErrUsernameTaken
		}
		return User{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		// 兜底错误：插入已成功但拿不到新行的自增 id
		return User{}, err
	}
	return User{ID: int(id), Username: username}, nil
}
