// 入参层：所有「把 HTTP 请求变成 Go 结构体」的代码都住在这个文件。
//
// 三个 bind 函数有同一个约定：
//
//	返回 false = 已经替你把错误响应写好了，调用方直接 return 就行；
//	返回 true  = 结构体填好了，可以往下走。
//
// 这一层只做两件事：解析、校验。不查库、不算哈希、不写业务日志。
package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"todoapi/internal/model"
)

// parseID 从路径里取出编号。
// c.Param("id") 拿到的永远是字符串 —— URL 里没有类型，得自己转、自己校验。
func parseID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		writeError(c, http.StatusBadRequest, "id 必须是正整数")
		return 0, false
	}
	return id, true
}

// bindMemo 读待办的请求体（新增和修改共用）。
//
// 标题去掉首尾空格再判空：有人会提交 "   "，那不是标题。
// 顺手把去空格后的值写回 in，后面的代码就不用再 trim 一次。
func bindMemo(c *gin.Context, in *model.MemoInput) bool {
	if !bindJSON(c, in) {
		return false
	}

	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		writeError(c, http.StatusBadRequest, "标题不能为空")
		return false
	}
	return true
}

// bindAuth 读注册/登录的请求体（两个接口共用同一个输入结构）。
//
// 只校验「两样东西都在」。密码够不够长不算入参格式问题，
// 那是业务规则，暂时留在 handler 里。
func bindAuth(c *gin.Context, in *model.AuthInput) bool {
	if !bindJSON(c, in) {
		return false
	}

	in.Username = strings.TrimSpace(in.Username)
	if in.Username == "" {
		writeError(c, http.StatusBadRequest, "用户名不能为空")
		return false
	}
	if in.Password == "" {
		writeError(c, http.StatusBadRequest, "密码不能为空")
		return false
	}
	return true
}

// bindJSON 只负责「把请求体解析成结构体」这一件事。
// 语法错、字段类型对不上（比如 title 传了数字），都算在这里。
func bindJSON(c *gin.Context, in any) bool {
	if err := c.ShouldBindJSON(in); err != nil {
		writeError(c, http.StatusBadRequest, "请求体不是合法的 JSON")
		return false
	}
	return true
}
