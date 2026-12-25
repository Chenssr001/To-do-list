package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"todoapi/internal/infra"
)

// credentialsRequest 是注册和登录时客户端提交的东西。
// 两个接口共用同一个输入结构。
type credentialsRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// bindCredentials 读注册/登录的请求体（两个接口共用同一个输入结构）。
func bindCredentials(c *gin.Context) (credentialsRequest, bool) {
	var input credentialsRequest
	if !infra.BindJSON(c, &input) {
		return credentialsRequest{}, false
	}

	input.Username = strings.TrimSpace(input.Username)
	if input.Username == "" {
		infra.WriteError(c, http.StatusBadRequest, "用户名不能为空")
		return credentialsRequest{}, false
	}
	if input.Password == "" {
		infra.WriteError(c, http.StatusBadRequest, "密码不能为空")
		return credentialsRequest{}, false
	}
	return input, true
}

// currentUser 从上下文里取出中间件放进来的用户。
func currentUser(c *gin.Context) (User, bool) {
	value, ok := c.Get(contextUserKey)
	if !ok {
		return User{}, false
	}

	// 上下文里存的是 any，取出来要还原成具体类型（类型断言）
	user, ok := value.(User)
	return user, ok
}
