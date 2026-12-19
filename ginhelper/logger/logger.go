// Package logger 提供 Gin 访问日志和异常恢复中间件。
package logger

import (
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/duolabmeng6/goefun/v3/internal/requestlog"
	"github.com/duolabmeng6/goefun/v3/logging"
)

var 日志 atomic.Pointer[logging.E日志类]

// E初始化Gin日志类 配置访问与恢复中间件共用的日志器，并替换全局 zap 日志器。应在处理请求前调用。文件级别可用 debug、info 或 error。
func E初始化Gin日志类(日志文件路径 string, 日志级别 string) {
	日志.Store(logging.New日志类(日志文件路径, 日志级别))
}

// GinLogger 返回在请求处理后写入方法、路径、查询参数、状态和耗时的中间件。
// 应先调用 [E初始化Gin日志类]。常见凭据参数会被隐藏，敏感信息仍应避免进入地址。
func GinLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path, query := c.Request.URL.Path, c.Request.URL.RawQuery
		c.Next()
		if log := 日志.Load(); log != nil {
			log.Log("gin",
				zap.Int("status", c.Writer.Status()),
				zap.String("method", c.Request.Method),
				zap.String("path", path),
				zap.String("query", requestlog.Query(query)),
				zap.String("ip", c.ClientIP()),
				zap.Int("errors", len(c.Errors.ByType(gin.ErrorTypePrivate))),
				zap.Duration("cost", time.Since(start)),
			)
		}
	}
}

// GinRecovery 返回捕获下游 panic 的中间件。应先调用 [E初始化Gin日志类]。
//
// 一般异常会中止请求并尝试返回 500。连接中断时只记录错误并中止。
// 恢复日志记录异常类型、方法和路由模板。stack 为 true 时另附恢复现场堆栈。
func GinRecovery(stack bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			value := recover()
			if value == nil {
				return
			}
			err, _ := value.(error)
			broken := errors.Is(err, syscall.EPIPE) || errors.Is(err, syscall.ECONNRESET)
			if log := 日志.Load(); log != nil {
				fields := []any{"type", fmt.Sprintf("%T", value), "method", c.Request.Method, "path", c.FullPath()}
				if stack && !broken {
					fields = append(fields, "stack", string(debug.Stack()))
				}
				log.E错误日志("[Recovery from panic]", fields...)
			}
			if broken {
				_ = c.Error(err)
				c.Abort()
				return
			}
			c.AbortWithStatus(http.StatusInternalServerError)
		}()
		c.Next()
	}
}
