// 认证的业务规则。Service 不知道 HTTP，也不写 SQL。
package auth

import (
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// 业务层自己的错误。HTTP 层用 errors.Is 认出它们，再翻成状态码
var (
	// ErrWeakPassword 表示密码长度不够。
	ErrWeakPassword = errors.New("密码至少 8 位")

	// ErrInvalidCredentials 表示用户名或密码不对。
	ErrInvalidCredentials = errors.New("用户名或密码错误")

	// ErrSessionInvalid 表示这张票不认：它不存在，或者已经过期。
	ErrSessionInvalid = errors.New("票无效或已过期")
)

type Repository interface {
	CreateUser(username, passwordHash string) (User, error)
	GetUserByUsername(username string) (User, string, error)
	CreateSession(userID int, ttl time.Duration) (string, error)
	DeleteSession(token string) error
	GetSessionUser(token string) (User, bool, error)
}



// Service 管「注册、登录、退出」三件事。
type Service struct {
	repository Repository
	ttl        time.Duration // 一张票的有效期
}

// NewService 是构造函数：把依赖（repository）和配置（ttl）装进来。
func NewService(repository Repository, ttl time.Duration) *Service {
	return &Service{repository: repository, ttl: ttl}
}



// TTL 是票的有效期。由于 HTTP 层写 Cookie 时要把它换算成秒，所以这里暴露一个读方法。
func (s *Service) TTL() time.Duration {
	return s.ttl
}



// Register 建一个新账号，返回不含密码的用户。
//
// 这里有两步：先按规则检查密码，再算哈希存库。
// 「至少 8 位」是业务规则，所以它住在这里
func (s *Service) Register(username, password string) (User, error) {
	if len([]byte(password)) < 8 {
		return User{}, ErrWeakPassword
	}

	// (密码 + 盐)=>哈希，形如 $2a$10$...
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, err
	}

	// 用户名重复时，仓储返回 ErrUsernameTaken —— 一路冒泡到 HTTP 层，由功能自己的错误转换翻成 409。Service 不关心状态码。
	return s.repository.CreateUser(username, string(hash))
}

// Login 校验密码，成功则签一张票。
// 返回值：用户、票号、错误。票号要不要放进 Cookie，由 HTTP 层决定。
func (s *Service) Login(username, password string) (User, string, error) {
	user, hash, err := s.repository.GetUserByUsername(username)
	if errors.Is(err, ErrUserNotFound) {
		// 把「查无此人」换成「凭证不对」：不让调用方有机会把两者说成不一样的话。
		return User{}, "", ErrInvalidCredentials
	}
	if err != nil {
		return User{}, "", err
	}

	// CompareHashAndPassword 会从哈希串里自己解析出盐和参数，用同样的算法把候选密码算一遍，再比结果。所以不需要另外存盐。
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return User{}, "", ErrInvalidCredentials
	}

	token, err := s.repository.CreateSession(user.ID, s.ttl)
	if err != nil {
		return User{}, "", err
	}
	return user, token, nil
}

// Logout 删掉一张票。票本来就不存在也算成功（幂等）。它不管 Cookie：删 Cookie 是 HTTP 层的事。
func (s *Service) Logout(token string) error {
	return s.repository.DeleteSession(token)
}

// UserByToken 用票号查出「这张票属于谁」。
// 仓储层的第二个返回值是 bool（票在不在），翻译在这里做
func (s *Service) UserByToken(token string) (User, error) {
	// 先判 error，再判 bool：出错时 bool 恒为 false，这个顺序不能反。
	user, found, err := s.repository.GetSessionUser(token)
	if err != nil {
		return User{}, err
	}
	if !found {
		return User{}, ErrSessionInvalid
	}
	return user, nil
}
