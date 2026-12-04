// 会话（登录票）的数据库操作和票据生成。
package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"todoapi/internal/model"
)

// CreateSession 给某个用户签发一张新票，存进 sessions 表，返回票号。
//
// 票号是随机串，客户端拿到它，但看不到用户编号 —— 所以没法自己"造"一张别人的票。
func (s *Store) CreateSession(userID int, ttl time.Duration) (string, error) {
	token, err := newToken()
	if err != nil {
		return "", err
	}

	expiresAt := time.Now().Add(ttl).Unix()

	if _, err := s.db.Exec(
		"INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)",
		token, userID, expiresAt,
	); err != nil {
		return "", err
	}

	return token, nil
}

// DeleteSession 删掉一张票。
//
// 注意它和 memo 的 Delete 不一样：这里不看 RowsAffected。
// 退出的目标是「这张票最终不能用」—— 它本来就不存在，目标同样达成了，
// 所以删 0 行不算错。调用方对这两种情况也不需要做不同的事。
//
// 这种「执行一次和连执行三次，结果一样」的性质，叫幂等（idempotent）。
// DELETE 天然是幂等的，退出接口应该顺着这个性质设计。
func (s *Store) DeleteSession(token string) error {
	// Exec 用于「不需要读回数据」的语句：INSERT / UPDATE / DELETE。
	// 第一个返回值是 Result（能问受影响行数），这里用不上，直接丢掉。
	_, err := s.db.Exec("DELETE FROM sessions WHERE token = ?", token)
	return err
}

// newToken 生成 32 字节随机数，转成 64 个字符的十六进制串。
//
// 一定要用 crypto/rand，不能用 math/rand：
// 后者的随机序列是可以被推算出来的，等于把别人的账号送上门。
func newToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// GetSessionUser 用票号查出「这张票属于谁」。
// 第二个返回值表示：这张票存在，而且没过期。
func (s *Store) GetSessionUser(token string) (model.User, bool, error) {
	var u model.User
	var expiresAt int64

	// JOIN 把两张表按 s.user_id = u.id 连起来：
	//   sessions 里有 user_id，但没有用户名；
	//   users 里有用户名，但只能靠 id 找。
	// 一次查询走完「票 → 用户编号 → 用户名」，不用查两次。
	err := s.db.QueryRow(`
		SELECT u.id, u.username, s.expires_at
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token = ?`, token,
	).Scan(&u.ID, &u.Username, &expiresAt)

	if errors.Is(err, sql.ErrNoRows) {
		return model.User{}, false, nil // 没有这张票
	}
	if err != nil {
		return model.User{}, false, err
	}

	// 票在，但可能过期了。过期时间存的是 Unix 秒，直接比大小。
	if time.Now().Unix() > expiresAt {
		return model.User{}, false, nil
	}

	return u, true, nil
}
