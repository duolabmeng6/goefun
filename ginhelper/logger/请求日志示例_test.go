package logger_test

import (
	"bytes"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v2/ginhelper/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// 初始化日志器并在示例结束时恢复 zap 全局设置。
func ExampleE初始化Gin日志类() {
	dir, err := os.MkdirTemp("", "gin-log-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	previous := zap.L()
	defer zap.ReplaceGlobals(previous)
	file := filepath.Join(dir, "access.log")
	logger.E初始化Gin日志类(file, "info")
	fmt.Println(zap.L() != previous)
	// Output:
	// true
}

// 把本地请求的路径记录到临时文件。
func ExampleGinLogger() {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	dir, err := os.MkdirTemp("", "gin-log-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	defer zap.ReplaceGlobals(zap.L())
	sink, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		panic(err)
	}
	defer sink.Close()
	output := os.Stdout
	defer func() { os.Stdout = output }()
	os.Stdout = sink
	file := filepath.Join(dir, "access.log")
	logger.E初始化Gin日志类(file, "info")
	r := gin.New()
	r.Use(logger.GinLogger())
	r.GET("/demo", func(c *gin.Context) { c.String(200, "ok") })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("GET", "/demo?q=go", nil))
	b, err := os.ReadFile(file)
	if err != nil {
		panic(err)
	}
	fmt.Fprintln(output, rec.Code, bytes.Contains(b, []byte("/demo")))
	// Output:
	// 200 true
}

// 捕获受控异常并检查 500 响应和错误记录。
func ExampleGinRecovery() {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	dir, err := os.MkdirTemp("", "gin-log-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	defer zap.ReplaceGlobals(zap.L())
	sink, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		panic(err)
	}
	defer sink.Close()
	output := os.Stdout
	defer func() { os.Stdout = output }()
	os.Stdout = sink
	file := filepath.Join(dir, "access.log")
	logger.E初始化Gin日志类(file, "info")
	r := gin.New()
	r.Use(logger.GinRecovery(false))
	r.GET("/demo", func(c *gin.Context) { panic("演示异常") })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("GET", "/demo?q=go", nil))
	b, err := os.ReadFile(file)
	if err != nil {
		panic(err)
	}
	fmt.Fprintln(output, rec.Code, bytes.Contains(b, []byte("[Recovery from panic]")))
	// Output:
	// 500 true
}
