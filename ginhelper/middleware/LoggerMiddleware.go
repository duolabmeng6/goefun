package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/duolabmeng6/goefun/v3/internal/requestlog"
	"github.com/duolabmeng6/goefun/v3/logging"
)

// LoggerMiddleware 为 ./log/gin.log 和控制台配置访问日志并替换全局 zap 日志器。
// 记录请求方法、地址、状态和耗时。常见凭据字段会被隐藏，避免将敏感值放入路径或查询参数。
func LoggerMiddleware() gin.HandlerFunc {
	log := logging.New日志类("./log/gin.log", "info")
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		address := c.Request.URL.Path
		if query := requestlog.Query(c.Request.URL.RawQuery); query != "" {
			address += "?" + query
		}
		log.E信息日志("gin",
			"remoteIp", c.ClientIP(),
			"method", c.Request.Method,
			"url", address,
			"status", c.Writer.Status(),
			"cost", fmt.Sprintf("%dms", time.Since(start).Milliseconds()),
		)
	}
}
