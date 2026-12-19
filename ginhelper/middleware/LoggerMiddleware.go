package middleware

import (
	"fmt"
	"github.com/duolabmeng6/goefun/v3/logging"
	"github.com/gin-gonic/gin"
	"time"
)

// LoggerMiddleware 创建写入 ./log/gin.log 和控制台的访问日志中间件，并替换全局 zap 日志器。记录查询串、状态码和耗时，避免在地址中放置敏感值。
func LoggerMiddleware() gin.HandlerFunc {
	// 关闭gin的日志
	//gin.DisableConsoleColor()
	日志 := logging.New日志类("./log/gin.log", "info")

	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		rawQuery := ""
		if c.Request.URL.RawQuery != "" {
			rawQuery = "?" + c.Request.URL.RawQuery
		}
		日志.E信息日志(
			"remoteIp", c.ClientIP(),
			"method", c.Request.Method,
			"url", c.Request.URL.Path+rawQuery,
			"status", c.Writer.Status(),
			"cost", fmt.Sprintf("%dms", time.Since(start).Milliseconds()),
		)
	}
}
