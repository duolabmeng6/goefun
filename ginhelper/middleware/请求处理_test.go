package middleware_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/ginhelper/jwt"
	"github.com/duolabmeng6/goefun/v2/ginhelper/middleware"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// TestBasicAuthMiddleware 凭据正确时继续处理，缺失或不匹配时拒绝并设置挑战头。
func TestBasicAuthMiddleware(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		value string
		want  int
	}{{"", 401}, {"wrong", 401}, {"demo", 200}} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest("GET", "/", nil)
		if tc.value != "" {
			c.Request.SetBasicAuth("user", tc.value)
		}
		middleware.BasicAuthMiddleware("docs", "user", "demo")(c)
		if rec.Code != tc.want || c.IsAborted() != (tc.want == 401) {
			t.Errorf("响应 %d，中止 %t", rec.Code, c.IsAborted())
		}
		testcheck.Checkf(t, tc.want != 401 || strings.HasPrefix(rec.Header().Get("WWW-Authenticate"), "Basic "), "缺少挑战头")
	}
}

// TestCrossMiddleware 预检请求中止，普通请求继续，并设置允许的方法。
func TestCrossMiddleware(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	for _, method := range []string{"OPTIONS", "POST"} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(method, "/", nil)
		middleware.CrossMiddleware()(c)
		if (rec.Code == 204) != (method == "OPTIONS") || c.IsAborted() != (method == "OPTIONS") {
			t.Errorf("方法 %s 状态 %d", method, rec.Code)
		}
		if rec.Header().Get("Access-Control-Allow-Origin") != "*" || !strings.Contains(rec.Header().Get("Access-Control-Allow-Methods"), "POST") {
			t.Error("预检头不完整")
		}
	}
}

// TestJwtVerifyMiddleware 验证请求头、Cookie 和未登录重定向三条路径。
func TestJwtVerifyMiddleware(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	for _, source := range []string{"header", "cookie", "missing"} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest("GET", "/home", nil)
		switch source {
		case "header":
			c.Request.Header.Set("Authorization", jwt.GenerateToken(42))
		case "cookie":
			c.Request.AddCookie(&http.Cookie{Name: "jwt", Value: jwt.GenerateToken(42)})
		}
		middleware.JwtVerifyMiddleware("/login")(c)
		if source == "missing" {
			if !c.IsAborted() || c.Writer.Status() != 302 || rec.Header().Get("Location") != "/login" {
				t.Errorf("未重定向 %d", c.Writer.Status())
			}
		} else if c.IsAborted() || c.GetString("uid") != "42" {
			t.Errorf("未加载 %s 中的编号", source)
		}
	}
}

// TestResponseWriterWrapper_Write 比较返回的长度、缓存与底层响应。
func TestResponseWriterWrapper_Write(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest("GET", "/api", nil)
	w := middleware.ResponseWriterWrapper{ResponseWriter: c.Writer, Body: new(bytes.Buffer), CamelCase: true}
	w.Header().Set("Content-Type", "application/json")
	n, err := w.Write([]byte(`{"item_id":8}`))
	want := `{"itemId":8}`
	if err != nil || n != len(want) || w.Body.String() != want || rec.Body.String() != want {
		t.Fatalf("写入 %d，缓存 %q，响应 %q，错误 %v", n, w.Body, rec.Body, err)
	}
	if n, err := w.Write([]byte("{")); n != 0 || err == nil || rec.Body.String() != want {
		t.Error("不完整 JSON 应拒绝写入")
	}
}

// TestResponseWriterWrapper_WriteString 比较返回的长度、缓存与底层响应。
func TestResponseWriterWrapper_WriteString(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest("GET", "/api", nil)
	w := middleware.ResponseWriterWrapper{ResponseWriter: c.Writer, Body: new(bytes.Buffer), CamelCase: true}
	w.Header().Set("Content-Type", "application/json")
	n, err := w.WriteString(`{"item_id":8}`)
	want := `{"item_id":8}`
	if err != nil || n != len(want) || w.Body.String() != want || rec.Body.String() != want {
		t.Fatalf("写入 %d，缓存 %q，响应 %q，错误 %v", n, w.Body, rec.Body, err)
	}
}

// TestJsonFormatMiddleware 只调整指定前缀下的字段名，分别检查两种转换方向。
func TestJsonFormatMiddleware(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		uri       string
		camel     bool
		key, want string
	}{
		{"/api/list", true, "first_name", `{"firstName":"Go"}`},
		{"/api", false, "firstName", `{"first_name":"Go"}`},
		{"/other", true, "first_name", `{"first_name":"Go"}`},
	} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest("GET", tc.uri, nil)
		middleware.JsonFormatMiddleware(tc.camel, "/api")(c)
		c.JSON(200, gin.H{tc.key: "Go"})
		if rec.Body.String() != tc.want {
			t.Errorf("路径 %s 得到 %s，期望 %s", tc.uri, rec.Body, tc.want)
		}
	}
}

// TestLoggerMiddleware 检查访问日志的落盘位置和请求内容。
func TestLoggerMiddleware(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	before, err := os.Getwd()
	testcheck.NoError(t, err)
	if err = os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() {
		testcheck.NoError(t, os.Chdir(before))
	}()
	defer zap.ReplaceGlobals(zap.L())
	r := gin.New()
	r.Use(middleware.LoggerMiddleware())
	r.GET("/demo", func(c *gin.Context) { c.String(200, "ok") })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("GET", "/demo?q=go", nil))
	b, err := os.ReadFile(filepath.Join(dir, "log", "gin.log"))
	if err != nil || rec.Code != 200 || !bytes.Contains(b, []byte("/demo?q=go")) || !bytes.Contains(b, []byte("GET")) {
		t.Errorf("状态 %d，日志 %s，错误 %v", rec.Code, b, err)
	}
}
