package middleware_test

import (
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/duolabmeng6/goefun/v2/ginhelper/jwt"
	"github.com/duolabmeng6/goefun/v2/ginhelper/middleware"
)

// Test令牌来源属性 两种入口保留完整编号，非空请求头优先。无效时不得继续执行下游处理器。
func Test令牌来源属性(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.JwtVerifyMiddleware("/login"))
	r.GET("/", func(c *gin.Context) { c.String(200, c.GetString("uid")) })
	for _, id := range []int64{0, 1, -1, 1<<53 + 1, math.MaxInt64, math.MinInt64} {
		raw := jwt.GenerateToken(id)
		for _, tc := range []struct {
			header, cookie string
			valid          bool
		}{
			{raw, "", true}, {"", raw, true}, {raw, "invalid", true}, {"invalid", raw, false}, {"", "invalid", false}, {"", "", false},
		} {
			req := httptest.NewRequest("GET", "/", nil)
			req.Header.Set("Authorization", tc.header)
			req.AddCookie(&http.Cookie{Name: "jwt", Value: tc.cookie})
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if tc.valid {
				if rec.Code != 200 || rec.Body.String() != strconv.FormatInt(id, 10) {
					t.Fatalf("编号 %d 未原样传递", id)
				}
			} else if rec.Code != 302 || rec.Header().Get("Location") != "/login" {
				t.Fatalf("无效输入未重定向 %d", rec.Code)
			}
		}
	}
}
