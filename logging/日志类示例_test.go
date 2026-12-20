package logging_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v2/logging"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

// 在临时目录初始化并在结束时恢复全局日志器。
func ExampleNew日志类() {
	defer zap.ReplaceGlobals(zap.L())
	dir, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "app.log")
	logger := logging.New日志类(file, "info")
	fmt.Println(logger.LoggerObj == zap.L())
	// Output:
	// true
}

// 在临时目录初始化并在结束时恢复全局日志器。
func ExampleE日志类_E初始化() {
	defer zap.ReplaceGlobals(zap.L())
	dir, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "app.log")
	var base logging.E日志类
	logger := base.E初始化(file, "error")
	fmt.Println(logger.LoggerObj == zap.L())
	// Output:
	// true
}

// 在内存中读取日志消息和附加字段。
func ExampleE日志类_Log() {
	core, records := observer.New(zap.DebugLevel)
	logger := logging.E日志类{Logger: zap.New(core).Sugar()}
	logger.Log("已加载", "任务", "导入")
	entry := records.All()[0]
	fmt.Println(entry.Message, entry.ContextMap()["任务"])
	// Output:
	// 已加载 导入
}

// 在内存中读取日志消息和附加字段。
func ExampleE日志类_E信息日志() {
	core, records := observer.New(zap.DebugLevel)
	logger := logging.E日志类{Logger: zap.New(core).Sugar()}
	logger.E信息日志("已完成", "任务", "导入")
	entry := records.All()[0]
	fmt.Println(entry.Message, entry.ContextMap()["任务"])
	// Output:
	// 已完成 导入
}

// 在内存中读取日志消息和附加字段。
func ExampleE日志类_E警告日志() {
	core, records := observer.New(zap.DebugLevel)
	logger := logging.E日志类{Logger: zap.New(core).Sugar()}
	logger.E警告日志("即将超时", "任务", "导入")
	entry := records.All()[0]
	fmt.Println(entry.Message, entry.ContextMap()["任务"])
	// Output:
	// 即将超时 导入
}

// 在内存中读取日志消息和附加字段。
func ExampleE日志类_E错误日志() {
	core, records := observer.New(zap.DebugLevel)
	logger := logging.E日志类{Logger: zap.New(core).Sugar()}
	logger.E错误日志("读取失败", "任务", "导入")
	entry := records.All()[0]
	fmt.Println(entry.Message, entry.ContextMap()["任务"])
	// Output:
	// 读取失败 导入
}
