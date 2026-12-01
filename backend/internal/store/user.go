// 用户的数据库操作。
package store

import (
	"database/sql"
	"errors"
	"strings"

	"todoapi/internal/model"
)

// ErrUsernameTaken 表示用户名已经被占用了。
//
// 用一个独立的"哨兵错误（sentinel error）"，接口层就能用 errors.Is 认出它，
// 翻译成 409。而不是靠字符串匹配错误信息。
var ErrUsernameTaken = errors.New("用户名已被占用")

// ErrUserNotFound 表示这个用户名根本不存在。
//
// 注意：接口层不会把它直接告诉客户端 —— 登录失败时一律说「用户名或密码错误」。
// 否则别人就能靠试探来枚举你系统里有哪些账号。
var ErrUserNotFound = errors.New("用户不存在")

// GetUserByUsername 按用户名查用户，连密码哈希一起返回（登录时要拿它比对）。
//
// 返回哈希是有意的：这个函数的唯一用途就是登录校验，
// 而比对必须在服务端做。别把这个哈希往外传就行。
func GetUserByUsername(db *sql.DB, username string) (model.User, string, error) {
	var u model.User
	var hash string

	err := db.QueryRow(
		"SELECT id, username, password_hash FROM users WHERE username = ?",
		username,
	).Scan(&u.ID, &u.Username, &hash)

	if errors.Is(err, sql.ErrNoRows) {
		// QueryRow 查不到东西时返回的不是 nil，而是这个固定的错误
		return model.User{}, "", ErrUserNotFound
	}
	if err != nil {
		return model.User{}, "", err
	}

	return u, hash, nil
}

// CreateUser 插入一个新用户，返回不带密码的 User。
//
// 注意参数是 passwordHash，不是 password —— 这个包不知道明文密码长什么样，
// 哈希是接口层算好了传进来的。
func CreateUser(db *sql.DB, username, passwordHash string) (model.User, error) {
	res, err := db.Exec(
		"INSERT INTO users (username, password_hash) VALUES (?, ?)",
		username, passwordHash,
	)
	if err != nil {
		// 触发唯一约束时，SQLite 的报错文本里带 "UNIQUE constraint failed"。
		// 真实项目里更稳的做法是看驱动的错误码，这里先用文本判断。
		if strings.Contains(err.Error(), "UNIQUE") {
			return model.User{}, ErrUsernameTaken
		}
		return model.User{}, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return model.User{}, err
	}

	return model.User{ID: int(id), Username: username}, nil
}
