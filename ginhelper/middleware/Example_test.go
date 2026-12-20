package middleware_test

import (
	"bytes"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v2/ginhelper/middleware"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// 用一次本地请求演示缺少凭据时的响应。
func ExampleBasicAuthMiddleware() {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest("GET", "/api", nil)
	middleware.BasicAuthMiddleware("demo", "reader", "example")(c)
	fmt.Println(rec.Code, c.IsAborted())
	// Output:
	// 401 true
}

// 跨域预检请求直接得到 204。
func ExampleCrossMiddleware() {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest("OPTIONS", "/api", nil)
	middleware.CrossMiddleware()(c)
	fmt.Println(rec.Code, rec.Header().Get("Access-Control-Allow-Origin"))
	// Output:
	// 204 *
}

// 缺少令牌的本地请求会被重定向。
func ExampleJwtVerifyMiddleware() {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest("GET", "/api", nil)
	middleware.JwtVerifyMiddleware("/login")(c)
	fmt.Println(c.Writer.Status(), rec.Header().Get("Location"))
	// Output:
	// 302 /login
}

// 核对缓存与实际响应中的小驼峰字段。
func ExampleResponseWriterWrapper_Write() {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest("GET", "/api", nil)
	w := middleware.ResponseWriterWrapper{ResponseWriter: c.Writer, Body: new(bytes.Buffer), CamelCase: true}
	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write([]byte(`{"item_id":8}`)); err != nil {
		panic(err)
	}
	fmt.Println(w.Body.String(), rec.Body.String())
	// Output:
	// {"itemId":8} {"itemId":8}
}

// 核对缓存与实际响应中的原始字符串。
func ExampleResponseWriterWrapper_WriteString() {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest("GET", "/api", nil)
	w := middleware.ResponseWriterWrapper{ResponseWriter: c.Writer, Body: new(bytes.Buffer), CamelCase: true}
	w.Header().Set("Content-Type", "application/json")
	if _, err := w.WriteString(`{"item_id":8}`); err != nil {
		panic(err)
	}
	fmt.Println(w.Body.String(), rec.Body.String())
	// Output:
	// {"item_id":8} {"item_id":8}
}

// 为指定前缀的 JSON 响应改用小驼峰字段名。
func ExampleJsonFormatMiddleware() {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest("GET", "/api", nil)
	middleware.JsonFormatMiddleware(true, "/api")(c)
	c.JSON(200, gin.H{"user_id": 7})
	fmt.Println(rec.Body.String())
	// Output:
	// {"userId":7}
}

// 在临时工作目录中记录一条本地请求。
func ExampleLoggerMiddleware() {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	dir, err := os.MkdirTemp("", "gin-log-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	before, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	if err = os.Chdir(dir); err != nil {
		panic(err)
	}
	defer func() {
		if err := os.Chdir(before); err != nil {
			panic(err)
		}
	}()
	defer zap.ReplaceGlobals(zap.L())
	sink, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		panic(err)
	}
	defer sink.Close()
	output := os.Stdout
	defer func() { os.Stdout = output }()
	os.Stdout = sink
	r := gin.New()
	r.Use(middleware.LoggerMiddleware())
	r.GET("/demo", func(c *gin.Context) { c.String(200, "ok") })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("GET", "/demo?q=go", nil))
	b, err := os.ReadFile(filepath.Join(dir, "log", "gin.log"))
	if err != nil {
		panic(err)
	}
	fmt.Fprintln(output, rec.Code, bytes.Contains(b, []byte("/demo?q=go")))
	// Output:
	// 200 true
}
