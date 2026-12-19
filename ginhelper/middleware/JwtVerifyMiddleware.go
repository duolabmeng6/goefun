package middleware

import (
	"github.com/duolabmeng6/goefun/v3/ginhelper/jwt"
	"github.com/gin-gonic/gin"
	"strconv"
)

// JwtVerifyMiddleware 从 Authorization 头或名为 jwt 的 Cookie 获取原始令牌。有效时将十进制用户编号字符串写入上下文的 uid。
//
// 缺失或验证返回无效时重定向至 RedirectUrl。仅用于本地示例，受 jwt.ParseToken 的固定密钥和无效输入处理限制。
func JwtVerifyMiddleware(RedirectUrl string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取Authorization
		authorization := c.GetHeader("Authorization")
		if authorization == "" {
			//从 cookie 中获取  jwt
			authorization, _ = c.Cookie("jwt")
		}
		if authorization == "" {
			//跳转到登录页面
			c.Redirect(302, RedirectUrl)
			c.Abort()
			return
		}
		auth, valid := jwt.ParseToken(authorization)
		if valid {
			c.Set("uid", strconv.FormatInt(auth.Uid, 10))
			c.Next()
		} else {
			c.Redirect(302, RedirectUrl)
			c.Abort()
		}
	}
}
