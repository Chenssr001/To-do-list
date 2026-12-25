package infra

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// userIDKey 是「把用户编号放进上下文时用的键」。
const userIDKey = "todo.currentUserID"

// BindJSON 只负责「把请求体解析成结构体」这一件事。
// 语法错、字段类型对不上（比如 title 传了数字），都算在这里。
func BindJSON(c *gin.Context, target any) bool {
	if err := c.ShouldBindJSON(target); err != nil {
		WriteError(c, http.StatusBadRequest, "请求体不是合法的 JSON")
		return false
	}
	return true
}

// WriteError 是「写一个错误 JSON」的出口。
func WriteError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}



func SetUserID(c *gin.Context, userID int) {
	c.Set(userIDKey, userID)
}

// UserID 从上下文里取出中间件放进来的用户编号。
func UserID(c *gin.Context) int {
	return c.GetInt(userIDKey)
}
