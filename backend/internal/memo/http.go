// 待办的 HTTP 接口：读请求、调用业务层、写响应
package memo

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"todoapi/internal/infra"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router gin.IRouter) {
	router.GET("", h.handleList)
	router.POST("", h.handleCreate)
	router.PUT("/:id", h.handleUpdate)
	router.DELETE("/:id", h.handleDelete)
}



// handleList 返回「当前用户」的待办。
func (h *Handler) handleList(c *gin.Context) {
	userID := infra.UserID(c)

	items, err := h.service.List(userID)
	if err != nil {
		writeServiceError(c, err) // 内部细节只进服务端日志，不发给客户端
		return
	}
	c.JSON(http.StatusOK, toMemoResponses(items))
}

// handleCreate 新增一条。成功回 201。
func (h *Handler) handleCreate(c *gin.Context) {
	userID := infra.UserID(c)

	input, ok := bindMemo(c)
	if !ok {
		return
	}

	item, err := h.service.Create(userID, input.Title)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toMemoResponse(item))
}

// handleUpdate 改一条。PUT 是整体替换，title 和 done 都要带回来。
func (h *Handler) handleUpdate(c *gin.Context) {
	userID := infra.UserID(c)

	id, ok := parseID(c)
	if !ok {
		return
	}
	input, ok := bindMemo(c)
	if !ok {
		return
	}

	item, err := h.service.Update(userID, id, MemoChange{
		Title: input.Title,
		Done:  input.Done,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, toMemoResponse(item))
}

// handleDelete 删一条。成功回 204（没有正文）。
func (h *Handler) handleDelete(c *gin.Context) {
	userID := infra.UserID(c)

	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.service.Delete(userID, id); err != nil {
		writeServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
