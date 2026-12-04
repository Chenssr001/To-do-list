// 认证相关的接口。这一轮只有注册。
package api

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"todoapi/internal/model"
)

// handleRegister 注册一个新账号。
//
// 密码够不够长、哈希怎么算，都在 service.Auth.Register 里；
// 这里只负责把 201 和用户信息写回去。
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

// handleLogin 校验用户名和密码，成功则签发票据（写进 Cookie）。
//
// 分成两半：签票是业务（service.Auth.Login），
// 把票放进 Cookie 是传输（本函数）。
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
	// 参数依次是：名字、值、有效期（秒）、路径、域名（空 = 当前域）、secure、httpOnly。
	//
	// httpOnly=true：JS 用 document.cookie 读不到它 ——
	//                万一页面被注入恶意脚本，脚本也偷不走这张票。
	// secure=false： 现在跑的是 http；上线换 https 时必须改成 true，
	//                否则这张票会以明文在网络上来回走。
	c.SetCookie(sessionCookieName, token, int(s.auth.TTL().Seconds()), "/", "", false, true)

	// 登录这种关键动作，服务端要留一行日志（审计用）。
	// 只记用户名，不记票号 —— 日志泄露等于票泄露。
	log.Printf("用户 %s 登录成功，已签发票据", user.Username)

	c.JSON(http.StatusOK, toUserDTO(user))
}

// handleMe 回答「我现在是谁」。
//
// 它挂在 RequireAuth 后面，所以能走到这里的请求，票已经验过了，
// 而且用户已经在上下文里了 —— 直接取出来返回即可。
// 前端刷新页面时，第一件事就是问它。
func (s *Server) handleMe(c *gin.Context) {
	user, ok := mustUser(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, toUserDTO(user))
}

// handleLogout 让当前的票作废。
//
// 这个接口【故意】不挂 RequireAuth，和 logout 的语义有关：
// 退出应该「永远能成功」，哪怕票已经过期了 ——
// 挂上中间件的话，过期的票连退出都退不了，用户只能手动去删 Cookie。
//
// 它做两件事，缺一不可：
//  1. 从 sessions 表删掉这一行（服务端不再认这张票）
//  2. 让浏览器删掉 Cookie（客户端不再发这张票上来）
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

	// 让浏览器把这条 Cookie 丢掉。
	// 参数顺序：名字、值、有效期（秒）、路径、域名、secure、httpOnly。
	// 有效期传 -1 表示「立即过期」；value 传空串，顺手把内容也清掉。
	//
	// 路径和 httpOnly 必须和当初设置它时（handleLogin 里那一行）一致，
	// 否则浏览器会认为是「另一条 Cookie」，删不到原来那条。
	c.SetCookie(sessionCookieName, "", -1, "/", "", false, true)

	// 204 No Content：成功了，但没什么可告诉你的。
	// 注意不要用 200 + 空 JSON，前端那边还得处理一个空对象。
	c.Status(http.StatusNoContent)
}
