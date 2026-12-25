// 错误出口：把「底层返回的错误」翻译成「状态码 + 给客户端看的一句话」

package api

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"todoapi/internal/service"
	"todoapi/internal/store"
)

// publicError 是「能对外说清楚」的错误该长什么样。
// 状态码和文案放一起，免得表和 handler 两头对不上。
type publicError struct {
	status  int
	message string
}

// errorTable 是「内部错误 → 对外响应」的对照表。
// 能说清原因的错误，状态码和文案都写在这里，handler 不用再判断
var errorTable = map[error]publicError{
	store.ErrUsernameTaken:        {status: http.StatusConflict, message: "用户名已被占用"},
	service.ErrWeakPassword:       {status: http.StatusBadRequest, message: "密码至少 8 位"},
	service.ErrInvalidCredentials: {status: http.StatusUnauthorized, message: "用户名或密码错误"},
	service.ErrSessionInvalid:     {status: http.StatusUnauthorized, message: "登录已过期，请重新登录"},
	service.ErrMemoNotFound:       {status: http.StatusNotFound, message: "没有这条待办"},
}

// writeErr 是 handler 处理错误的出口。
func writeErr(c *gin.Context, err error) {
	for known, pub := range errorTable {
		if errors.Is(err, known) {
			writeError(c, pub.status, pub.message)
			return
		}
	}
	log.Printf("未处理的错误：%v", err)
	writeError(c, http.StatusInternalServerError, "服务器内部错误")
}

// writeError 是「写一个错误 JSON」的出口。
func writeError(c *gin.Context, status int, msg string) {
	c.JSON(status, gin.H{"error": msg})
}
