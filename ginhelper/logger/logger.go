// Package logger 提供 Gin 访问日志和异常恢复中间件。
package logger

import (
	"github.com/duolabmeng6/goefun/v3/logging"
	"net"
	"net/http"
	"net/http/httputil"
	"os"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var 日志 *logging.E日志类

// E初始化Gin日志类 配置访问与恢复中间件共用的日志器，并替换全局 zap 日志器。应在处理请求前调用。文件级别可用 debug、info 或 error。
func E初始化Gin日志类(日志文件路径 string, 日志级别 string) {
	日志 = logging.New日志类(日志文件路径, 日志级别)
}

// GinLogger 返回在请求处理后写入方法、路径、查询参数、状态和耗时的中间件。须先调用 [E初始化Gin日志类]，避免将敏感信息放入查询参数。
func GinLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		开始时间 := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery
		c.Next()

		cost := time.Since(开始时间)
		日志.Log("gin",
			zap.Int("status", c.Writer.Status()),
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", query),
			zap.String("ip", c.ClientIP()),
			zap.String("user-agent", c.Request.UserAgent()),
			zap.String("errors", c.Errors.ByType(gin.ErrorTypePrivate).String()),
			zap.Duration("cost", cost),
		)
	}
}

// GinRecovery 返回捕获下游 panic 的中间件。须先调用 [E初始化Gin日志类]。
//
// 一般异常会中止请求并尝试返回 500。连接中断时只记录错误并中止。stack 为 true 时记录堆栈，日志可能包含请求头，应控制日志访问权限。
func GinRecovery(stack bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// Check for a broken connection, as it is not really a
				// condition that warrants a panic stack trace.
				var brokenPipe bool
				if ne, ok := err.(*net.OpError); ok {
					if se, ok := ne.Err.(*os.SyscallError); ok {
						if strings.Contains(strings.ToLower(se.Error()), "broken pipe") || strings.Contains(strings.ToLower(se.Error()), "connection reset by peer") {
							brokenPipe = true
						}
					}
				}

				httpRequest, _ := httputil.DumpRequest(c.Request, false)
				if brokenPipe {
					日志.E错误日志(c.Request.URL.Path,
						zap.Any("error", err),
						zap.String("request", string(httpRequest)),
					)
					// If the connection is dead, we can't write a status to it.
					c.Error(err.(error)) // nolint: errcheck
					c.Abort()
					return
				}

				if stack {
					日志.E错误日志("[Recovery from panic]",
						zap.Any("error", err),
						zap.String("request", string(httpRequest)),
						zap.String("stack", string(debug.Stack())),
					)
				} else {
					日志.E错误日志("[Recovery from panic]",
						zap.Any("error", err),
						zap.String("request", string(httpRequest)),
					)
				}
				c.AbortWithStatus(http.StatusInternalServerError)
			}
		}()
		c.Next()
	}
}
