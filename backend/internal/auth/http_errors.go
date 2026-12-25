package auth

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"todoapi/internal/infra"
)

// 错误出口：把本功能底层返回的错误翻译成「状态码 + 给客户端看的一句话」。
// writeServiceError 是 handler 处理错误的出口。
func writeServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrUsernameTaken):
		infra.WriteError(c, http.StatusConflict, "用户名已被占用")
	case errors.Is(err, ErrWeakPassword):
		infra.WriteError(c, http.StatusBadRequest, "密码至少 8 位")
	case errors.Is(err, ErrInvalidCredentials):
		infra.WriteError(c, http.StatusUnauthorized, "用户名或密码错误")
	case errors.Is(err, ErrSessionInvalid):
		infra.WriteError(c, http.StatusUnauthorized, "登录已过期，请重新登录")
	default:
		log.Printf("未处理的错误：%v", err)
		infra.WriteError(c, http.StatusInternalServerError, "服务器内部错误")
	}
}
