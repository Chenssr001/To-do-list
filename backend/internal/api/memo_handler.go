// 备忘录的五个处理函数。每个都是 (*Server) 的方法，
// 所以它们能通过 s.memo 拿到业务层。
package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"todoapi/internal/model"
)

// handleHealth 健康检查：不需要登录，不查数据，只回答「我在不在」。
func (s *Server) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// handleList 返回「当前用户」的待办。
func (s *Server) handleList(c *gin.Context) {
	user, ok := mustUser(c)
	if !ok {
		return
	}

	list, err := s.memo.List(user.ID)
	if err != nil {
		writeErr(c, err) // 内部细节只进服务端日志，不发给客户端
		return
	}
	c.JSON(http.StatusOK, toMemoDTOs(list))
}

// handleCreate 新增一条。成功回 201。
func (s *Server) handleCreate(c *gin.Context) {
	user, ok := mustUser(c)
	if !ok {
		return
	}

	var in model.MemoInput
	if !bindMemo(c, &in) {
		return
	}

	memo, err := s.memo.Create(user.ID, in.Title)
	if err != nil {
		writeErr(c, err)
		return
	}

	c.JSON(http.StatusCreated, toMemoDTO(memo))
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
	if !bindMemo(c, &in) {
		return
	}

	memo, err := s.memo.Update(user.ID, id, in)
	if err != nil {
		writeErr(c, err)
		return
	}

	c.JSON(http.StatusOK, toMemoDTO(memo))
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

	if err := s.memo.Delete(user.ID, id); err != nil {
		writeErr(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}
