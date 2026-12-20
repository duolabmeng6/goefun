package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/duolabmeng6/goefun/v2/ginhelper/middleware"
)

// Test认证提示属性 同一实例的每次挑战头只引用一次配置，前序请求、并发和凭据是否缺失不改变结果。
func Test认证提示属性(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	for _, realm := range []string{"", "docs", "说明 文档", `文"档\测试`, "换行\n不应产生新头"} {
		handler := middleware.BasicAuthMiddleware(realm, "local", "demo")
		want := "Basic realm=" + strconv.Quote(realm)
		check := func(i int) bool {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest("GET", "/", nil)
			switch i % 3 {
			case 1:
				c.Request.SetBasicAuth("local", "different")
			case 2:
				c.Request.SetBasicAuth("local", "demo")
			}
			handler(c)
			challenge := rec.Header().Get("WWW-Authenticate")
			if i%3 == 2 {
				return rec.Code == http.StatusOK && !c.IsAborted() && challenge == ""
			}
			return rec.Code == http.StatusUnauthorized && c.IsAborted() && challenge == want
		}
		for i := 0; i < 12; i++ {
			if !check(i) {
				t.Fatalf("第 %d 次响应不符合固定提示", i+1)
			}
		}
		var g sync.WaitGroup
		for i := 0; i < 48; i++ {
			g.Add(1)
			go func(n int) {
				defer g.Done()
				if !check(n) {
					t.Errorf("第 %d 次并发响应错误", n)
				}
			}(i)
		}
		g.Wait()
	}
}
