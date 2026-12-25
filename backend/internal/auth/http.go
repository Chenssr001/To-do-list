// 认证相关的 HTTP 接口：读请求、调用业务层、写响应；它不写 SQL。
package auth

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"todoapi/internal/infra"
)

const (
	// 名字带项目前缀。localhost 上的 Cookie 不区分端口，如果机器上别的本地项目如果也叫 sid，两边会互相覆盖。
	sessionCookieName = "todo_sid"
	contextUserKey    = "auth.currentUser"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router gin.IRouter) {
	// 公开接口：不需要登录就能访问
	router.POST("/register", h.handleRegister)
	router.POST("/login", h.handleLogin)

	// logout 也放在公开组里
	router.POST("/logout", h.handleLogout)

	// 要登录的接口：RequireAuth 挂在前面，先验票，再交给 handleMe
	router.GET("/me", h.RequireAuth(), h.handleMe)
}

// RequireAuth 检查登录票：有没有、是不是真的、过没过期。
func (h *Handler) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 第一步：请求里带没带这张票
		token, err := c.Cookie(sessionCookieName)
		if err != nil || token == "" {
			infra.WriteError(c, http.StatusUnauthorized, "请先登录")
			c.Abort()
			return
		}

		// 第二步：票是不是真的、属于谁、过没过期。
		user, err := h.service.UserByToken(token)
		if err != nil {
			writeServiceError(c, err)
			c.Abort()
			return
		}

		// 把查到的用户放进上下文：后面的处理函数直接取，不用再查一次库
		infra.SetUserID(c, user.ID)
		c.Set(contextUserKey, user)
		c.Next()
	}
}



// handleRegister 注册一个新账号。HTTP 层，这里只负责把 201 和用户信息写回去。
func (h *Handler) handleRegister(c *gin.Context) {
	input, ok := bindCredentials(c)
	if !ok {
		return
	}

	user, err := h.service.Register(input.Username, input.Password)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toUserResponse(user))
}

// handleLogin 校验用户名和密码，成功则签发票据（写进 Cookie）。HTTP 层，把票放进 Cookie 是传输（本函数）。
func (h *Handler) handleLogin(c *gin.Context) {
	input, ok := bindCredentials(c)
	if !ok {
		return
	}

	user, token, err := h.service.Login(input.Username, input.Password)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	// 把票交给浏览器：一行 Set-Cookie 响应头。
	c.SetCookie(
		sessionCookieName,
		token,
		int(h.service.TTL().Seconds()),
		"/",
		"",
		false,
		true,
	)

	// 登录这种关键动作，服务端要留一行日志（审计用）。只记用户名，不记票号 —— 日志泄露等于票泄露。
	log.Printf("用户 %s 登录成功，已签发票据", user.Username)
	c.JSON(http.StatusOK, toUserResponse(user))
}

// handleMe 回答「我现在是谁」。前端刷新页面时，第一件事就是问它。
// 它挂在 RequireAuth 后面，所以能走到这里的请求，票已经验过了。用户已经在上下文里了 —— 直接取出来返回即可。
func (h *Handler) handleMe(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		infra.WriteError(c, http.StatusUnauthorized, "请先登录")
		return
	}
	c.JSON(http.StatusOK, toUserResponse(user))
}

// handleLogout 让当前的票作废。从 sessions 表删掉这一行（服务端不再认这张票），同时让浏览器删掉 Cookie
func (h *Handler) handleLogout(c *gin.Context) {
	token, err := c.Cookie(sessionCookieName)

	// 没带票也照常往下走：可能用户点了两次退出，
	// 第一次已经把票删了。这种情况下"清 Cookie"这一步仍然要做。
	if err == nil && token != "" {
		if err := h.service.Logout(token); err != nil {
			writeServiceError(c, err)
			return
		}
	}

	// 让浏览器把这条 Cookie 丢掉。路径和 httpOnly 必须和当初设置它时一致，否则浏览器无法识别删除哪一条
	c.SetCookie(sessionCookieName, "", -1, "/", "", false, true)

	// 204 No Content：成功了，但没什么可告诉你的。
	c.Status(http.StatusNoContent)
}
