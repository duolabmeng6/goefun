package logger_test

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/ginhelper/logger"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// TestE初始化Gin日志类 验证全局日志器切换与文件级别过滤。
func TestE初始化Gin日志类(t *testing.T) {
	previous := zap.L()
	defer zap.ReplaceGlobals(previous)
	file := filepath.Join(t.TempDir(), "access.log")
	logger.E初始化Gin日志类(file, "error")
	testcheck.Requiref(t, zap.L() != previous, "未设置全局日志器")
	zap.L().Info("filtered")
	zap.L().Error("recorded")
	b, err := os.ReadFile(file)
	if err != nil || bytes.Contains(b, []byte("filtered")) || !bytes.Contains(b, []byte("recorded")) {
		t.Fatalf("级别过滤异常 %s，错误 %v", b, err)
	}
}

// TestGinLogger 核对访问路径、查询串和成功响应。
func TestGinLogger(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	defer zap.ReplaceGlobals(zap.L())
	dir := t.TempDir()
	file := filepath.Join(dir, "access.log")
	logger.E初始化Gin日志类(file, "info")
	r := gin.New()
	r.Use(logger.GinLogger())
	r.GET("/demo", func(c *gin.Context) { c.String(200, "ok") })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("GET", "/demo?q=go", nil))
	data, err := os.ReadFile(file)
	testcheck.NoError(t, err)
	if rec.Code != 200 || !bytes.Contains(data, []byte("/demo")) || !bytes.Contains(data, []byte("q=go")) {
		t.Fatalf("状态 %d，日志 %s", rec.Code, data)
	}
}

// TestGinRecovery 确认异常返回 500，启用堆栈后日志包含相应字段。
func TestGinRecovery(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	defer zap.ReplaceGlobals(zap.L())
	dir := t.TempDir()
	file := filepath.Join(dir, "access.log")
	logger.E初始化Gin日志类(file, "info")
	r := gin.New()
	r.Use(logger.GinRecovery(true))
	r.GET("/demo", func(c *gin.Context) { panic("演示异常") })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("GET", "/demo?q=go", nil))
	data, err := os.ReadFile(file)
	testcheck.NoError(t, err)
	if rec.Code != 500 || !bytes.Contains(data, []byte("[Recovery from panic]")) || !bytes.Contains(data, []byte("stack")) {
		t.Fatalf("状态 %d，日志 %s", rec.Code, data)
	}
}
