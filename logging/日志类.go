// Package logging 使用 zap 记录结构化日志，并支持按大小轮换日志文件。
package logging

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
	"os"
)

// E日志类 持有 zap 的结构化日志器及其简化接口。
type E日志类 struct {
	Logger    *zap.SugaredLogger
	LoggerObj *zap.Logger
}

// New日志类 初始化同时写入标准输出与滚动文件的 JSON 日志器，并替换进程的 zap 全局日志器。
//
// 日志级别控制文件输出，选项见 [E日志类.E初始化]。
func New日志类(日志文件路径 string, 日志级别 string) *E日志类 {
	var log E日志类
	v := log.E初始化(日志文件路径, 日志级别)
	return v
}

// E初始化 配置日志器并返回接收者，同时替换 zap 全局日志器。
//
// 文件阈值接受 debug、info 或 error，其他值按 info 处理。控制台从 debug 开始输出。达到 1024 MB 时轮换，最多保留三份压缩备份。
//
// 警告和错误附带调用栈。初始化不验证文件是否可写。
func (this *E日志类) E初始化(日志文件路径 string, 日志级别 string) *E日志类 {
	hook := lumberjack.Logger{
		Filename:   日志文件路径, // ⽇志⽂件路径
		MaxSize:    1024,   // megabytes
		MaxBackups: 3,      // 最多保留3个备份
		MaxAge:     365,    //days
		Compress:   true,   // 是否压缩 disabled by default
	}
	fileWriter := zapcore.AddSync(&hook)
	var highPriority zapcore.Level
	switch 日志级别 {
	case "debug":
		highPriority = zap.DebugLevel
	case "info":
		highPriority = zap.InfoLevel
	case "error":
		highPriority = zap.ErrorLevel
	default:
		highPriority = zap.InfoLevel
	}

	//配置日志的格式
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.TimeKey = "time"
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	encoderConfig.EncodeDuration = zapcore.SecondsDurationEncoder
	encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	encoderConfig.CallerKey = "caller"
	consoleEncoder := zapcore.NewJSONEncoder(encoderConfig)

	//consoleEncoder := zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())
	consoleDebugging := zapcore.Lock(os.Stdout)
	lowPriority := zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
		return lvl >= zapcore.DebugLevel
	})
	core := zapcore.NewTee(
		// 打印在控制台
		zapcore.NewCore(consoleEncoder, consoleDebugging, lowPriority),
		// 打印在文件中
		zapcore.NewCore(consoleEncoder, fileWriter, highPriority),
	)

	//代码的位置也可以输出
	//Logger := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
	this.LoggerObj = zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1), zap.AddStacktrace(zapcore.WarnLevel))
	this.Logger = this.LoggerObj.Sugar()

	// 替换全局log
	zap.ReplaceGlobals(this.LoggerObj)
	return this
}

// Log 写入一条信息级日志，消息之后的参数按键、值配对，键应为字符串。
func (this *E日志类) Log(msg string, keysAndValues ...interface{}) {
	//this.Logger.Info(msg, fields...)
	this.Logger.Infow(msg, keysAndValues...)
}

// E错误日志 写入一条错误级日志。消息之后的参数按键值对传入，该方法不会主动退出进程。
func (this *E日志类) E错误日志(msg string, keysAndValues ...interface{}) {
	//this.Logger.Info(msg, fields...)
	this.Logger.Errorw(msg, keysAndValues...)
}

// E警告日志 写入一条警告级日志。消息之后的参数按键值对传入，默认配置会附带调用栈。
func (this *E日志类) E警告日志(msg string, keysAndValues ...interface{}) {
	//this.Logger.Info(msg, fields...)
	this.Logger.Warnw(msg, keysAndValues...)
}

// E信息日志 写入一条信息级日志，可在消息后依次传入字符串键和对应值。
func (this *E日志类) E信息日志(msg string, keysAndValues ...interface{}) {
	//this.Logger.Info(msg, fields...)
	this.Logger.Infow(msg, keysAndValues...)
}
