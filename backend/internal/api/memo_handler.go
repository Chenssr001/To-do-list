// 备忘录的五个处理函数。每个都是 (*Server) 的方法，
// 所以它们能通过 s.db 拿到数据库。
package api

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"todoapi/internal/model"
	"todoapi/internal/store"
)

// handleHealth 健康检查：不需要登录，不查数据，只回答「我在不在」。
func (s *Server) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// mustUser 取当前登录用户。
//
// 挂在 RequireAuth 后面的处理函数一定拿得到 —— 拿不到只可能是漏挂了中间件。
// 这里仍然老实检查一遍：少了它，user.ID 会是 0，所有查询都会悄悄对到
// 「临时主人」那批数据上，比直接报错难查得多。
func mustUser(c *gin.Context) (model.User, bool) {
	user, ok := currentUser(c)
	if !ok {
		writeError(c, http.StatusUnauthorized, "请先登录")
		return model.User{}, false
	}
	return user, true
}

// handleList 返回「当前用户」的待办。
func (s *Server) handleList(c *gin.Context) {
	user, ok := mustUser(c)
	if !ok {
		return
	}

	list, err := store.List(s.db, user.ID)
	if err != nil {
		// 内部细节只写进服务端日志，不发给客户端
		log.Printf("查询待办失败：%v", err)
		writeError(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	c.JSON(http.StatusOK, list)
}

// handleCreate 新增一条。成功回 201。
func (s *Server) handleCreate(c *gin.Context) {
	user, ok := mustUser(c)
	if !ok {
		return
	}

	var in model.MemoInput
	if !bindInput(c, &in) {
		return
	}

	memo, err := store.Create(s.db, user.ID, in.Title)
	if err != nil {
		log.Printf("插入待办失败：%v", err)
		writeError(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}

	c.JSON(http.StatusCreated, memo)
}

// handleUpdate 改一条。PUT 是整体替换，title 和 done 都要带回来。
func (s *Server) handleUpdate(c *gin.Context) {
	user, ok := mustUser(c)
	if !ok {
		return
	}

	id, ok := parseID(c)
	if !ok {
		return
	}

	var in model.MemoInput
	if !bindInput(c, &in) {
		return
	}

	memo, found, err := store.Update(s.db, user.ID, id, in)
	if err != nil {
		log.Printf("更新待办失败：%v", err)
		writeError(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	if !found {
		writeError(c, http.StatusNotFound, "没有这条待办")
		return
	}

	c.JSON(http.StatusOK, memo)
}

// handleDelete 删一条。成功回 204（没有正文）。
func (s *Server) handleDelete(c *gin.Context) {
	user, ok := mustUser(c)
	if !ok {
		return
	}

	id, ok := parseID(c)
	if !ok {
		return
	}

	found, err := store.Delete(s.db, user.ID, id)
	if err != nil {
		log.Printf("删除待办失败：%v", err)
		writeError(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	if !found {
		writeError(c, http.StatusNotFound, "没有这条待办")
		return
	}

	c.Status(http.StatusNoContent)
}
