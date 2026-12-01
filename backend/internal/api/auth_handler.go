// 认证相关的接口。这一轮只有注册。
package api

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"todoapi/internal/model"
	"todoapi/internal/store"
)

// handleRegister 注册一个新账号。
//
// 流程：校验输入 → 算密码哈希 → 存库 → 返回 201。
// 这一轮不自动登录，客户端注册完还得自己走登录。
func (s *Server) handleRegister(c *gin.Context) {
	var in model.AuthInput
	if err := c.ShouldBindJSON(&in); err != nil {
		writeError(c, http.StatusBadRequest, "请求体不是合法的 JSON")
		return
	}

	in.Username = strings.TrimSpace(in.Username)
	if in.Username == "" {
		writeError(c, http.StatusBadRequest, "用户名不能为空")
		return
	}
	if len([]byte(in.Password)) < 8 {
		writeError(c, http.StatusBadRequest, "密码至少 8 位")
		return
	}

	// GenerateFromPassword 做三件事：
	//   1. 自动生成随机盐（salt）
	//   2. 用 bcrypt 算法把密码 + 盐 算成一串固定格式的哈希
	//   3. 把盐和参数一起编进结果里，形如 $2a$10$...
	// 所以数据库里只存这一串就够，不需要另存盐。
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("密码哈希失败：%v", err)
		writeError(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}

	user, err := store.CreateUser(s.db, in.Username, string(hash))
	if errors.Is(err, store.ErrUsernameTaken) {
		// 409 Conflict：请求本身没问题，只是和现有资源冲突了
		writeError(c, http.StatusConflict, "用户名已被占用")
		return
	}
	if err != nil {
		log.Printf("创建用户失败：%v", err)
		writeError(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}

	c.JSON(http.StatusCreated, user)
}

// handleLogin 校验用户名和密码，成功则签发票据（写进 Cookie）。
func (s *Server) handleLogin(c *gin.Context) {
	var in model.AuthInput
	if err := c.ShouldBindJSON(&in); err != nil {
		writeError(c, http.StatusBadRequest, "请求体不是合法的 JSON")
		return
	}

	in.Username = strings.TrimSpace(in.Username)
	if in.Username == "" || in.Password == "" {
		writeError(c, http.StatusBadRequest, "用户名和密码都不能为空")
		return
	}

	user, hash, err := store.GetUserByUsername(s.db, in.Username)

	// 「用户不存在」和「密码不对」对外说同一句话。
	// 如果分开说，别人就能拿用户名列表一个个试，判断哪些账号真实存在。
	if errors.Is(err, store.ErrUserNotFound) {
		writeError(c, http.StatusUnauthorized, "用户名或密码错误")
		return
	}
	if err != nil {
		log.Printf("查询用户失败：%v", err)
		writeError(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}

	// CompareHashAndPassword 会从哈希串里自己解析出盐和参数，
	// 用同样的算法把候选密码算一遍，再比结果。所以不需要我们另外存盐。
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)); err != nil {
		writeError(c, http.StatusUnauthorized, "用户名或密码错误")
		return
	}


	
	// 密码对了。签一张票，存进 sessions 表。
	token, err := store.CreateSession(s.db, user.ID, sessionTTL)
	if err != nil {
		log.Printf("创建会话失败：%v", err)
		writeError(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}



	// 把票交给浏览器：一行 Set-Cookie 响应头。
	// 参数依次是：名字、值、有效期（秒）、路径、域名（空 = 当前域）、secure、httpOnly。
	//
	// httpOnly=true：JS 用 document.cookie 读不到它 ——
	//                万一页面被注入恶意脚本，脚本也偷不走这张票。
	// secure=false： 现在跑的是 http；上线换 https 时必须改成 true，
	//                否则这张票会以明文在网络上来回走。
	c.SetCookie(sessionCookieName, token, int(sessionTTL.Seconds()), "/", "", false, true)


	
	// 登录这种关键动作，服务端要留一行日志（审计用）。
	// 只记用户名，不记票号 —— 日志泄露等于票泄露。
	log.Printf("用户 %s 登录成功，已签发票据", user.Username)

	c.JSON(http.StatusOK, user)
}

// handleMe 回答「我现在是谁」。
//
// 它挂在 RequireAuth 后面，所以能走到这里的请求，票已经验过了，
// 而且用户已经在上下文里了 —— 直接取出来返回即可。
// 前端刷新页面时，第一件事就是问它。
func (s *Server) handleMe(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		writeError(c, http.StatusUnauthorized, "请先登录")
		return
	}
	c.JSON(http.StatusOK, user)
}

// handleLogout 让当前的票作废。
//
// 这个接口【故意】不挂 RequireAuth，和 logout 的语义有关：
// 退出应该「永远能成功」，哪怕票已经过期了 ——
// 挂上中间件的话，过期的票连退出都退不了，用户只能手动去删 Cookie。
//
// 它做两件事，缺一不可：
//   1. 从 sessions 表删掉这一行（服务端不再认这张票）
//   2. 让浏览器删掉 Cookie（客户端不再发这张票上来）
func (s *Server) handleLogout(c *gin.Context) {
	token, err := c.Cookie(sessionCookieName)

	// 没带票也照常往下走：可能用户点的两次退出，
	// 第一次已经把票删了。这种情况下"清 Cookie"这一步仍然要做。
	if err == nil && token != "" {
		if err := store.DeleteSession(s.db, token); err != nil {
			log.Printf("删除会话失败：%v", err)
			writeError(c, http.StatusInternalServerError, "服务器内部错误")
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
