// 中间件：在真正的处理函数之前先跑的一道关卡。
package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"todoapi/internal/model"
)

// contextUserKey 是「把用户放进上下文时用的键」。
// 抽成常量，写错时只有一处要改。
const contextUserKey = "currentUser"

// RequireAuth 检查登录票：有没有、是不是真的、过没过期。
//
// 中间件的形状是固定的：接收 gin.Context，做判断，然后二选一 ——
//
//	c.Next()  → 放行，继续走后面的处理函数
//	c.Abort() → 拦下，后面的处理函数不执行（别忘了再 return）
func (s *Server) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 第一步：请求里带没带这张票
		token, err := c.Cookie(sessionCookieName)
		if err != nil || token == "" {
			writeError(c, http.StatusUnauthorized, "请先登录")
			c.Abort()
			return
		}

		// 第二步：票是不是真的、属于谁、过没过期
		user, ok, err := s.auth.UserByToken(token)
		if err != nil {
			writeErr(c, err)
			c.Abort()
			return
		}
		if !ok {
			// 票不存在或已过期，对外都说「过期」—— 不告诉对方票号格式对不对
			writeError(c, http.StatusUnauthorized, "登录已过期，请重新登录")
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
//
// 挂在 RequireAuth 后面的处理函数一定拿得到 —— 拿不到只可能是漏挂了中间件。
// 这里仍然老实检查一遍：少了它，user.ID 会是 0，所有查询都会悄悄对到
// 「临时主人」那批数据上，比直接报错难查得多。
//
// 它和 currentUser 都住在中间件文件里，因为它们是同一个关注点：
// 「上下文里的用户怎么放、怎么取」。
func mustUser(c *gin.Context) (model.User, bool) {
	user, ok := currentUser(c)
	if !ok {
		writeError(c, http.StatusUnauthorized, "请先登录")
		return model.User{}, false
	}
	return user, true
}
