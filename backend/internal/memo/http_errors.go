package memo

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
	case errors.Is(err, ErrMemoNotFound):
		infra.WriteError(c, http.StatusNotFound, "没有这条待办")
	default:
		log.Printf("未处理的错误：%v", err)
		infra.WriteError(c, http.StatusInternalServerError, "服务器内部错误")
	}
}
