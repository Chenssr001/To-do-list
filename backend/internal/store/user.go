// 用户的数据库操作。
package store

import (
	"database/sql"
	"errors"
	"strings"

	"todoapi/internal/model"
)

// ErrUsernameTaken 表示用户名已经被占用了。
var ErrUsernameTaken = errors.New("用户名已被占用")

// ErrUserNotFound 表示这个用户名根本不存在。
// 注意：接口层在登录失败时一律说「用户名或密码错误」。
var ErrUserNotFound = errors.New("用户不存在")

// GetUserByUsername 按用户名查用户，连密码哈希一起返回（登录时要拿它比对）
func (s *Store) GetUserByUsername(username string) (model.User, string, error) {
	var u model.User
	var hash string

	err := s.db.QueryRow(
		"SELECT id, username, password_hash FROM users WHERE username = ?",
		username,
	).Scan(&u.ID, &u.Username, &hash)

	if errors.Is(err, sql.ErrNoRows) {
		// 特殊错误：用户不存在
		return model.User{}, "", ErrUserNotFound
	}
	if err != nil {
		// 错误：库连接断了
		return model.User{}, "", err
	}

	return u, hash, nil
}

// CreateUser 插入一个新用户，返回不带密码的 User。
func (s *Store) CreateUser(username, passwordHash string) (model.User, error) {
	res, err := s.db.Exec(
		"INSERT INTO users (username, password_hash) VALUES (?, ?)",
		username, passwordHash,
	)
	if err != nil {
		// 错误：磁盘满了
		// 触发唯一约束时，SQLite 的报错文本里带 "UNIQUE constraint failed"。
		if strings.Contains(err.Error(), "UNIQUE") {
			// 特殊错误：用户名已被占用
			return model.User{}, ErrUsernameTaken
		}
		return model.User{}, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		// 兜底错误：插入已成功但拿不到新行的自增 id
		return model.User{}, err
	}

	return model.User{ID: int(id), Username: username}, nil
}
