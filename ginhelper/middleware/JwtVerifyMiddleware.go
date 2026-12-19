package middleware

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/duolabmeng6/goefun/v3/ginhelper/jwt"
)

// JwtVerifyMiddleware 从 Authorization 头或名为 jwt 的 Cookie 获取原始令牌。有效时将十进制用户编号字符串写入上下文的 uid。
//
// 缺失或验证返回无效时重定向至 RedirectUrl。固定密钥仅适用于本地演示，不能用来验证实际用户身份。
func JwtVerifyMiddleware(RedirectUrl string) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.GetHeader("Authorization")
		if raw == "" {
			raw, _ = c.Cookie("jwt")
		}
		auth, valid := jwt.ParseToken(raw)
		if !valid {
			c.Redirect(302, RedirectUrl)
			c.Abort()
			return
		}
		c.Set("uid", strconv.FormatInt(auth.Uid, 10))
		c.Next()
	}
}
