// 中间件：在真正的处理函数之前先跑的一道关卡。
package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"todoapi/internal/model"
)

// contextUserKey 是「把用户放进上下文时用的键」。
const contextUserKey = "currentUser"

// RequireAuth 检查登录票：有没有、是不是真的、过没过期。
func (s *Server) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 第一步：请求里带没带这张票
		token, err := c.Cookie(sessionCookieName)
		if err != nil || token == "" {
			writeError(c, http.StatusUnauthorized, "请先登录")
			c.Abort()
			return
		}

		// 第二步：票是不是真的、属于谁、过没过期。
		user, err := s.auth.UserByToken(token)
		if err != nil {
			writeErr(c, err)
			c.Abort()
			return
		}

		// 把查到的用户放进上下文：后面的处理函数直接取，不用再查一次库
		c.Set(contextUserKey, user)
		c.Next()
	}
}

// currentUser 从上下文里取出中间件放进来的用户。
func currentUser(c *gin.Context) (model.User, bool) {
	v, ok := c.Get(contextUserKey)
	if !ok {
		return model.User{}, false
	}

	// 上下文里存的是 any，取出来要还原成具体类型（类型断言）
	u, ok := v.(model.User)
	return u, ok
}

// mustUser 取当前登录用户，拿不到就直接写 401。
// 注：挂在 RequireAuth 后面的处理函数一定拿得到
func mustUser(c *gin.Context) (model.User, bool) {
	user, ok := currentUser(c)
	if !ok {
		writeError(c, http.StatusUnauthorized, "请先登录")
		return model.User{}, false
	}
	return user, true
}
