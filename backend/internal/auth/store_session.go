package auth

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

// CreateSession 给某个用户签发一张新票，存进 sessions 表，返回票号。
//
// 票号是随机串，客户端拿到它，但看不到用户编号 —— 所以没法自己"造"一张别人的票。
func (r *SQLiteRepository) CreateSession(userID int, ttl time.Duration) (string, error) {
	token, err := newToken()
	if err != nil {
		return "", err
	}

	expiresAt := time.Now().Add(ttl).Unix()
	if _, err := r.db.Exec(
		"INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)",
		token, userID, expiresAt,
	); err != nil {
		return "", err
	}
	return token, nil
}

// DeleteSession 删掉一张票。
// 退出的目标是「这张票最终不能用」，故删 0 行不算错，不作额外处理
func (r *SQLiteRepository) DeleteSession(token string) error {
	// Exec 用于「不需要读回数据」的语句：INSERT / UPDATE / DELETE。第一个返回值是 Result（能问受影响行数），用不上，故丢掉。
	_, err := r.db.Exec("DELETE FROM sessions WHERE token = ?", token)
	return err
}

// GetSessionUser 用票号查出「这张票属于谁」。
// 第二个返回值表示：这张票存在，而且没过期。
func (r *SQLiteRepository) GetSessionUser(token string) (User, bool, error) {
	var user User
	var expiresAt int64

	err := r.db.QueryRow(`
		SELECT u.id, u.username, s.expires_at
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token = ?`, token,
	).Scan(&user.ID, &user.Username, &expiresAt)

	if errors.Is(err, sql.ErrNoRows) {
		return User{}, false, nil // 没有这张票
	}
	if err != nil {
		return User{}, false, err
	}
	// 票在，但可能过期了。过期时间存的是 Unix 秒，直接比大小。
	if time.Now().Unix() > expiresAt {
		return User{}, false, nil
	}
	return user, true, nil
}

// 生成 32 字节随机数，转成 64 个字符的十六进制串。
func newToken() (string, error) {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return hex.EncodeToString(buffer), nil
}
