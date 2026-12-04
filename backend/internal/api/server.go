// Package api 是接口层：负责和 HTTP 打交道。
//
// 它的三件事：读请求（参数、请求体）、调用 store、写响应（状态码、JSON）。
// 它不写 SQL —— 那些都在 store 包里。
package api

import (
	"github.com/gin-gonic/gin"

	"todoapi/internal/service"
)

const (
	// 票放在哪个 Cookie 里。
	// 名字带项目前缀是有原因的：localhost 上的 Cookie 不区分端口，
	// 你机器上别的本地项目如果也叫 sid，两边会互相覆盖。
	//
	// 有效期（TTL）不在这里：它属于业务规则，住在 service.Auth 里。
	sessionCookieName = "todo_sid"
)

// Server 持有它需要的一切依赖。
//
// 现在只有业务层：auth（认证）和 memo（待办）。
// 注意：连 store 都不在了 —— 接口层不认识数据库。
type Server struct {
	auth *service.Auth
	memo *service.Memo
}

// NewServer 是构造函数：把依赖装进来。
func NewServer(auth *service.Auth, memo *service.Memo) *Server {
	return &Server{auth: auth, memo: memo}
}

// Router 把所有路由集中注册在一个地方。
// 想找「这个地址归谁管」，只看这一个函数就够了。
func (s *Server) Router() *gin.Engine {
	// gin.Default() 自带 Logger（请求日志）和 Recovery（panic 兜底）两个中间件
	r := gin.Default()

	api := r.Group("/api")
	{
		api.GET("/health", s.handleHealth)

		// 公开接口：不需要登录就能访问
		auth := api.Group("/auth")
		{
			auth.POST("/register", s.handleRegister)
			auth.POST("/login", s.handleLogin)

			// logout 也放在公开组里，故意不挂 RequireAuth：
			// 票过期之后，用户仍然应该能「退出」并清掉那条废 Cookie。
			// 挂上的话，401 会挡在 handleLogout 前面，Cookie 就永远清不掉。
			auth.POST("/logout", s.handleLogout)

			// 要登录的接口：RequireAuth 挂在前面，先验票，再交给 handleMe
			auth.GET("/me", s.RequireAuth(), s.handleMe)
		}

		// 要登录的接口：整个分组挂上 RequireAuth，
		// 组里每条路由都会先过这一关。
		memos := api.Group("/memos", s.RequireAuth())
		{
			memos.GET("", s.handleList)
			memos.POST("", s.handleCreate)
			memos.PUT("/:id", s.handleUpdate)
			memos.DELETE("/:id", s.handleDelete)
		}
	}

	return r
}
