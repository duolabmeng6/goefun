package logger_test

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/duolabmeng6/goefun/v2/ginhelper/logger"
)

// Test恢复日志隐私属性 无论是否记录恢复堆栈，都不转储原始请求头、凭据参数或异常原文。
func Test恢复日志隐私属性(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	defer zap.ReplaceGlobals(zap.L())
	gin.SetMode(gin.TestMode)
	for _, stack := range []bool{false, true} {
		path := filepath.Join(t.TempDir(), "请求.log")
		logger.E初始化Gin日志类(path, "info")
		router := gin.New()
		router.Use(logger.GinLogger(), logger.GinRecovery(stack))
		router.GET("/demo", func(*gin.Context) { panic("privateMarker-error") })
		for _, name := range []string{"access_token", "PASSWORD", "sessionId", "Api-Key", "%63ookie"} {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/demo?q=go&"+name+"=privateMarker-value", nil)
			for _, header := range []string{"Authorization", "Cookie", "X-API-Key", "User-Agent"} {
				req.Header.Set(header, "privateMarker-header")
			}
			router.ServeHTTP(rec, req)
			if rec.Code != 500 {
				t.Fatalf("状态 %d", rec.Code)
			}
		}
		data, err := os.ReadFile(path)
		if err != nil || bytes.Contains(data, []byte("privateMarker")) || !bytes.Contains(data, []byte("q=go")) || !bytes.Contains(data, []byte("REDACTED")) {
			t.Fatal("日志缺失、意外暴露敏感值或丢失普通参数", err)
		}
	}
}
