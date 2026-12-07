// 认证相关的接口。这一轮只有注册。
package api

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"todoapi/internal/model"
)

// handleRegister 注册一个新账号。api层，这里只负责把 201 和用户信息写回去。
func (s *Server) handleRegister(c *gin.Context) {
	var in model.AuthInput
	if !bindAuth(c, &in) {
		return
	}

	user, err := s.auth.Register(in.Username, in.Password)
	if err != nil {
		writeErr(c, err)
		return
	}

	c.JSON(http.StatusCreated, toUserDTO(user))
}

// handleLogin 校验用户名和密码，成功则签发票据（写进 Cookie）。api层，把票放进 Cookie 是传输（本函数）。
func (s *Server) handleLogin(c *gin.Context) {
	var in model.AuthInput
	if !bindAuth(c, &in) {
		return
	}

	user, token, err := s.auth.Login(in.Username, in.Password)
	if err != nil {
		writeErr(c, err)
		return
	}

	// 把票交给浏览器：一行 Set-Cookie 响应头。
	c.SetCookie(sessionCookieName, token, int(s.auth.TTL().Seconds()), "/", "", false, true)

	// 登录这种关键动作，服务端要留一行日志（审计用）。只记用户名，不记票号 —— 日志泄露等于票泄露。
	log.Printf("用户 %s 登录成功，已签发票据", user.Username)

	c.JSON(http.StatusOK, toUserDTO(user))
}

// handleMe 回答「我现在是谁」。前端刷新页面时，第一件事就是问它。
// 它挂在 RequireAuth 后面，所以能走到这里的请求，票已经验过了。用户已经在上下文里了 —— 直接取出来返回即可。
func (s *Server) handleMe(c *gin.Context) {
	user, ok := mustUser(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, toUserDTO(user))
}

// handleLogout 让当前的票作废。从 sessions 表删掉这一行（服务端不再认这张票），同时让浏览器删掉 Cookie
func (s *Server) handleLogout(c *gin.Context) {
	token, err := c.Cookie(sessionCookieName)

	// 没带票也照常往下走：可能用户点了两次退出，
	// 第一次已经把票删了。这种情况下"清 Cookie"这一步仍然要做。
	if err == nil && token != "" {
		if err := s.auth.Logout(token); err != nil {
			writeErr(c, err)
			return
		}
	}

	// 让浏览器把这条 Cookie 丢掉。路径和 httpOnly 必须和当初设置它时一致，否则浏览器无法识别删除哪一条
	c.SetCookie(sessionCookieName, "", -1, "/", "", false, true)

	// 204 No Content：成功了，但没什么可告诉你的。
	c.Status(http.StatusNoContent)
}
