package logging_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/logging"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

// TestNew日志类 检查全局日志器和文件输出阈值。
func TestNew日志类(t *testing.T) {
	defer zap.ReplaceGlobals(zap.L())
	file := filepath.Join(t.TempDir(), "test.log")
	logger := logging.New日志类(file, "info")
	if zap.L() != logger.LoggerObj || logger.Logger == nil {
		t.Fatal("日志器未初始化")
	}
	logger.E信息日志("记录信息")
	logger.E错误日志("记录错误")
	data, err := os.ReadFile(file)
	if err != nil || !bytes.Contains(data, []byte("记录错误")) {
		t.Fatalf("文件内容 %s，错误 %v", data, err)
	}
	if got := bytes.Contains(data, []byte("记录信息")); got != true {
		t.Fatalf("信息级日志过滤不符 %s", data)
	}
}

// TestE日志类_E初始化 检查全局日志器和文件输出阈值。
func TestE日志类_E初始化(t *testing.T) {
	defer zap.ReplaceGlobals(zap.L())
	file := filepath.Join(t.TempDir(), "test.log")
	var base logging.E日志类
	logger := base.E初始化(file, "error")
	if zap.L() != logger.LoggerObj || logger.Logger == nil {
		t.Fatal("日志器未初始化")
	}
	logger.E信息日志("记录信息")
	logger.E错误日志("记录错误")
	data, err := os.ReadFile(file)
	if err != nil || !bytes.Contains(data, []byte("记录错误")) {
		t.Fatalf("文件内容 %s，错误 %v", data, err)
	}
	if got := bytes.Contains(data, []byte("记录信息")); got != false {
		t.Fatalf("信息级日志过滤不符 %s", data)
	}
}

// TestE日志类_Log 验证结构化日志的级别、内容和字段。
func TestE日志类_Log(t *testing.T) {
	core, records := observer.New(zap.DebugLevel)
	logger := logging.E日志类{Logger: zap.New(core).Sugar()}
	logger.Log("记录", "name", "test")
	if records.Len() != 1 {
		t.Fatalf("收到 %d 条日志", records.Len())
	}
	entry := records.All()[0]
	if entry.Level != zap.InfoLevel || entry.Message != "记录" || entry.ContextMap()["name"] != "test" {
		t.Fatalf("日志不符 %+v", entry)
	}
}

// TestE日志类_E信息日志 验证结构化日志的级别、内容和字段。
func TestE日志类_E信息日志(t *testing.T) {
	core, records := observer.New(zap.DebugLevel)
	logger := logging.E日志类{Logger: zap.New(core).Sugar()}
	logger.E信息日志("记录", "name", "test")
	if records.Len() != 1 {
		t.Fatalf("收到 %d 条日志", records.Len())
	}
	entry := records.All()[0]
	if entry.Level != zap.InfoLevel || entry.Message != "记录" || entry.ContextMap()["name"] != "test" {
		t.Fatalf("日志不符 %+v", entry)
	}
}

// TestE日志类_E警告日志 验证结构化日志的级别、内容和字段。
func TestE日志类_E警告日志(t *testing.T) {
	core, records := observer.New(zap.DebugLevel)
	logger := logging.E日志类{Logger: zap.New(core).Sugar()}
	logger.E警告日志("记录", "name", "test")
	if records.Len() != 1 {
		t.Fatalf("收到 %d 条日志", records.Len())
	}
	entry := records.All()[0]
	if entry.Level != zap.WarnLevel || entry.Message != "记录" || entry.ContextMap()["name"] != "test" {
		t.Fatalf("日志不符 %+v", entry)
	}
}

// TestE日志类_E错误日志 验证结构化日志的级别、内容和字段。
func TestE日志类_E错误日志(t *testing.T) {
	core, records := observer.New(zap.DebugLevel)
	logger := logging.E日志类{Logger: zap.New(core).Sugar()}
	logger.E错误日志("记录", "name", "test")
	if records.Len() != 1 {
		t.Fatalf("收到 %d 条日志", records.Len())
	}
	entry := records.All()[0]
	if entry.Level != zap.ErrorLevel || entry.Message != "记录" || entry.ContextMap()["name"] != "test" {
		t.Fatalf("日志不符 %+v", entry)
	}
}
