// Package service 是业务层：放「规则」。

// 它不知道 HTTP（不 import gin、不碰状态码），也不写 SQL（只调 store）。
package service

import (
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"

	"todoapi/internal/model"
	"todoapi/internal/store"
)

// 业务层自己的错误。api 用 errors.Is 认出它们，再翻成状态码。
var (
	// ErrWeakPassword 表示密码长度不够。
	ErrWeakPassword = errors.New("密码至少 8 位")

	// ErrInvalidCredentials 表示用户名或密码不对。
	//
	// 故意不区分「查无此人」和「密码错」—— 分开说，别人就能拿用户名
	// 列表一个个试，判断哪些账号真实存在。
	ErrInvalidCredentials = errors.New("用户名或密码错误")
)

// Auth 管「注册、登录、退出」三件事。
type Auth struct {
	store *store.Store
	ttl   time.Duration // 一张票的有效期
}

// NewAuth 是构造函数：把依赖（store）和配置（ttl）装进来。
func NewAuth(st *store.Store, ttl time.Duration) *Auth {
	return &Auth{store: st, ttl: ttl}
}

// TTL 是票的有效期。
// api 写 Cookie 时要把它换算成秒，所以这里暴露一个读方法。
func (a *Auth) TTL() time.Duration {
	return a.ttl
}

// Register 建一个新账号，返回不含密码的用户。
//
// 这里有两步：先按规则检查密码，再算哈希存库。
// 「至少 8 位」是业务规则，所以它住在这里，不住在 api 里。
func (a *Auth) Register(username, password string) (model.User, error) {
	if len([]byte(password)) < 8 {
		return model.User{}, ErrWeakPassword
	}

	// GenerateFromPassword 做三件事：
	//   1. 自动生成随机盐（salt）
	//   2. 用 bcrypt 把密码 + 盐 算成固定格式的哈希
	//   3. 把盐和参数一起编进结果，形如 $2a$10$...
	// 所以库里只存这一串就够，不需要另存盐。
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return model.User{}, err
	}

	// 用户名重复时，store 返回 ErrUsernameTaken —— 一路冒泡到 api，
	// 由错误表翻译成 409。service 不关心状态码。
	return a.store.CreateUser(username, string(hash))
}

// Login 校验密码，成功则签一张票。
//
// 返回值：用户、票号、错误。票号要不要放进 Cookie，由 api 决定。
func (a *Auth) Login(username, password string) (model.User, string, error) {
	user, hash, err := a.store.GetUserByUsername(username)
	if errors.Is(err, store.ErrUserNotFound) {
		// 把「查无此人」换成「凭证不对」：不让调用方有机会把两者
		// 说成不一样的话。
		return model.User{}, "", ErrInvalidCredentials
	}
	if err != nil {
		return model.User{}, "", err
	}

	// CompareHashAndPassword 会从哈希串里自己解析出盐和参数，
	// 用同样的算法把候选密码算一遍，再比结果。所以不需要另外存盐。
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return model.User{}, "", ErrInvalidCredentials
	}

	token, err := a.store.CreateSession(user.ID, a.ttl)
	if err != nil {
		return model.User{}, "", err
	}
	return user, token, nil
}

// Logout 删掉一张票。
//
// 票本来就不存在也算成功（幂等）—— 见 store.DeleteSession 的注释。
// 它不管 Cookie：删 Cookie 是 api 的事。
func (a *Auth) Logout(token string) error {
	return a.store.DeleteSession(token)
}

// UserByToken 用票号查出「这张票属于谁」。
//
// 第二个返回值表示：票存在，而且没过期。
// 中间件每次请求都会调它，所以它的实现要尽量快（现在是一次 JOIN 查询）。
func (a *Auth) UserByToken(token string) (model.User, bool, error) {
	return a.store.GetSessionUser(token)
}
