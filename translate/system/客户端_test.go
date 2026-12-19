package system

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Test系统翻译_工具路径 先验证缺少命令的错误，再用临时脚本核对本地输出。
func Test系统翻译_工具路径(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	svc := New系统翻译()
	if out, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || out != "" {
		t.Error("缺少命令时应报错")
	}
	if runtime.GOOS == "windows" {
		return
	}
	if err := os.WriteFile(filepath.Join(dir, "osascript"), []byte("#!/bin/sh\nprintf '%s' \"$3\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if out, err := svc.E翻译("hello", "en_US", "zh_CN"); err != nil || !strings.HasPrefix(out, "text=hello&from=") {
		t.Errorf("本地脚本输出 %q，错误 %v", out, err)
	}
}

// 用包内固定响应演示调用，示例不启动快捷指令。
func ExampleE系统翻译_E翻译() {
	old := 执行翻译
	defer func() { 执行翻译 = old }()
	执行翻译 = func(_ string) ([]byte, error) { return []byte("你好"), nil }
	out, err := New系统翻译().E翻译("hello", "en_US", "zh_CN")
	if err != nil {
		panic(err)
	}
	fmt.Println(out)
	// Output:
	// 你好
}
