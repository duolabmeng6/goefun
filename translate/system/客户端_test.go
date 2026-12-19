package system

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Test系统翻译_工具路径 验证缺少命令时的错误，再用临时脚本核对原文及默认和自定义的语言编码。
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
	if out, err := svc.E翻译("hello", "en_US", "zh_CN"); err != nil || out != "text=hello&from=en_US&to=zh_CN" {
		t.Errorf("本地脚本输出 %q，错误 %v", out, err)
	}
	svc.E语言转转换键值["English"] = "custom-en"
	svc.E语言转转换键值["Simplified Chinese"] = "custom-zh"
	if out, err := svc.E翻译("hello", "en_US", "zh_CN"); err != nil || out != "text=hello&from=custom-en&to=custom-zh" {
		t.Errorf("自定义语言映射后脚本输出 %q，错误 %v", out, err)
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
