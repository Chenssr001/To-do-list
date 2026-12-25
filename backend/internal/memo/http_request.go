package memo

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"todoapi/internal/infra"
)

// memoRequest 是客户端「提交上来」的东西
type memoRequest struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// bindMemo 读待办的请求体（新增和修改共用）。
func bindMemo(c *gin.Context) (memoRequest, bool) {
	var input memoRequest
	if !infra.BindJSON(c, &input) {
		return memoRequest{}, false
	}

	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		infra.WriteError(c, http.StatusBadRequest, "标题不能为空")
		return memoRequest{}, false
	}
	return input, true
}

// parseID 从路径里取出编号。
// c.Param("id") 拿到的永远是字符串 —— URL 里没有类型，得自己转、自己校验。
func parseID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		infra.WriteError(c, http.StatusBadRequest, "id 必须是正整数")
		return 0, false
	}
	return id, true
}
