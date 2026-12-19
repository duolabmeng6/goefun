package middleware

import (
	"github.com/gin-gonic/gin"
	"strconv"
)

// BasicAuthMiddleware 创建检查 HTTP 基本认证的中间件。缺少凭据或不匹配时写入 WWW-Authenticate 并返回 401。
//
// 仅适合受控演示。当前闭包会在缺少凭据时改写 realm，不适合并发共用。
func BasicAuthMiddleware(realm string, username, password string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头获取用户名和密码
		reqUsername, reqPassword, ok := c.Request.BasicAuth()
		if !ok {
			realm = strconv.Quote(realm)
			// 没有提供认证信息,返回401
			c.Writer.Header().Set("WWW-Authenticate", "Basic realm="+realm)
			c.AbortWithStatus(401)

			return
		}

		// 验证用户名和密码
		if reqUsername != username || reqPassword != password {
			// 用户名或密码错误
			c.Writer.Header().Set("WWW-Authenticate", "Basic realm="+realm)
			c.AbortWithStatus(401)
			return
		}

		// 认证成功,继续处理请求
		c.Next()
	}
}
