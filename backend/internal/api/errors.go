// 错误出口：把「底层返回的错误」翻译成「状态码 + 给客户端看的一句话」。
//
// 以前每个 handler 都重复写这两行：
//
//	log.Printf("查询待办失败：%v", err)
//	writeError(c, http.StatusInternalServerError, "服务器内部错误")
//
// 现在只有 writeErr 一个出口，加一种新错误只需要改下面那张表。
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
//
// 两条规矩：
//  1. 能说清原因的错误，状态码和文案都写在这里，handler 不用再判断；
//  2. 文案按「对外该怎么说」写，不要直接把 err.Error() 搬出去 ——
//     比如 ErrInvalidCredentials 覆盖了「查无此人」和「密码错」两种情况。
var errorTable = map[error]publicError{
	store.ErrUsernameTaken:        {status: http.StatusConflict, message: "用户名已被占用"},
	service.ErrWeakPassword:       {status: http.StatusBadRequest, message: "密码至少 8 位"},
	service.ErrInvalidCredentials: {status: http.StatusUnauthorized, message: "用户名或密码错误"},
	service.ErrMemoNotFound:       {status: http.StatusNotFound, message: "没有这条待办"},
}

// writeErr 是 handler 处理错误的唯一出口。
//
// 表里有的：按表回状态码和文案。
// 表里没有的：记日志、回 500 —— 内部细节永远不进响应体。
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

// writeError 是「写一个错误 JSON」的唯一出口。
func writeError(c *gin.Context, status int, msg string) {
	c.JSON(status, gin.H{"error": msg})
}
