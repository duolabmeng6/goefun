package middleware

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// BasicAuthMiddleware 创建 HTTP 基本认证中间件。缺少凭据或不匹配时返回 401，
// 并以配置的 realm 设置固定的 WWW-Authenticate 响应头。传输凭据时应使用 HTTPS。
func BasicAuthMiddleware(realm string, username, password string) gin.HandlerFunc {
	challenge := "Basic realm=" + strconv.Quote(realm)
	return func(c *gin.Context) {
		user, pass, ok := c.Request.BasicAuth()
		if !ok || user != username || pass != password {
			c.Header("WWW-Authenticate", challenge)
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Next()
	}
}
