package logging_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/logging"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// checkFile 核对初始化、全局对象和两种消息的文件输出。
func checkFile(t *testing.T, logger *logging.E日志类, file string, info bool) {
	t.Helper()
	testcheck.Requiref(t, zap.L() == logger.LoggerObj && logger.Logger != nil, "日志器未初始化")
	logger.E信息日志("记录信息")
	logger.E错误日志("记录错误")
	data, err := os.ReadFile(file)
	if err != nil || !bytes.Contains(data, []byte("记录错误")) {
		t.Fatalf("文件内容 %s，错误 %v", data, err)
	}
	if got := bytes.Contains(data, []byte("记录信息")); got != info {
		t.Fatalf("信息级日志过滤不符 %s", data)
	}
}

// TestNew日志类 核对构造函数按信息级别打开文件。
func TestNew日志类(t *testing.T) {
	defer zap.ReplaceGlobals(zap.L())
	file := filepath.Join(t.TempDir(), "test.log")
	checkFile(t, logging.New日志类(file, "info"), file, true)
}

// TestE日志类_E初始化 核对接收者初始化后按错误级别过滤消息。
func TestE日志类_E初始化(t *testing.T) {
	defer zap.ReplaceGlobals(zap.L())
	file := filepath.Join(t.TempDir(), "test.log")
	var base logging.E日志类
	checkFile(t, base.E初始化(file, "error"), file, false)
}

// checkEntry 确认一次调用只产生一条记录，核对级别、消息和结构化字段。
func checkEntry(t *testing.T, write func(*logging.E日志类, string, ...any), level zapcore.Level) {
	t.Helper()
	core, records := observer.New(zap.DebugLevel)
	logger := logging.E日志类{Logger: zap.New(core).Sugar()}
	write(&logger, "记录", "name", "test")
	if records.Len() != 1 {
		t.Fatalf("收到 %d 条日志", records.Len())
	}
	entry := records.All()[0]
	if entry.Level != level || entry.Message != "记录" || entry.ContextMap()["name"] != "test" {
		t.Fatalf("日志不符 %+v", entry)
	}
}

// TestE日志类_Log 验证默认信息日志。
func TestE日志类_Log(t *testing.T) {
	checkEntry(t, (*logging.E日志类).Log, zap.InfoLevel)
}

// TestE日志类_E信息日志 验证信息日志。
func TestE日志类_E信息日志(t *testing.T) {
	checkEntry(t, (*logging.E日志类).E信息日志, zap.InfoLevel)
}

// TestE日志类_E警告日志 验证警告日志。
func TestE日志类_E警告日志(t *testing.T) {
	checkEntry(t, (*logging.E日志类).E警告日志, zap.WarnLevel)
}

// TestE日志类_E错误日志 验证错误日志。
func TestE日志类_E错误日志(t *testing.T) {
	checkEntry(t, (*logging.E日志类).E错误日志, zap.ErrorLevel)
}
