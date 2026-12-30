package core_test

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/core"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// E运行 用相同的测试约定组织两个平台的命令入口。
var E运行 = struct {
	win func(string, bool) string
	mac func(string, bool, any) string
}{core.E运行_win, core.E运行_mac}

// 等待一毫秒并核对经过的时间。
func ExampleE延时() {
	start := time.Now()
	core.E延时(1)
	fmt.Println(time.Since(start) >= time.Millisecond)
	// Output:
	// true
}

// 演示 PATH 中没有 PowerShell 时如何识别启动失败。
func ExampleE运行_win() {
	原路径 := os.Getenv("PATH")
	defer os.Setenv("PATH", 原路径)
	if err := os.Setenv("PATH", ""); err != nil {
		panic(err)
	}
	defer func() {
		err, ok := recover().(error)
		fmt.Println(ok && errors.Is(err, exec.ErrNotFound))
	}()
	core.E运行_win("Write-Output 'Go'", true)
	// Output:
	// true
}

// 在装有 bash 的环境执行本地写入，等待完成后读取临时文件。
func ExampleE运行_mac() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	原目录, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	if err := os.Chdir(目录); err != nil {
		panic(err)
	}
	defer os.Chdir(原目录)
	core.E运行_mac("printf 'done' > status.txt", true, nil)
	fmt.Println(core.E读入文本("status.txt"))
	// Output:
	// done
}

// TestE延时 使用单调时钟验证毫秒单位。
func TestE延时(t *testing.T) {
	start := time.Now()
	core.E延时(2)
	if elapsed := time.Since(start); elapsed < 2*time.Millisecond {
		t.Fatalf("只等待了 %v", elapsed)
	}
	core.E延时(0)
}

// TestE运行_win 在 Windows 检查本地输出，其他系统使用只回显标准输入的替身。
func TestE运行_win(t *testing.T) {
	if runtime.GOOS == "windows" {
		if out := core.E运行_win("Write-Output 'goefun-ok'\n", true); !strings.Contains(out, "goefun-ok") {
			t.Fatalf("PowerShell 输出 %q", out)
		}
		return
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "powershell")
	testcheck.NoError(t, os.WriteFile(file, []byte("#!/bin/sh\nread -r line\nprintf '%s' \"$line\"\n"), 0700))
	t.Setenv("PATH", dir)
	if got := E运行.win("goefun-ok\n", true); got != "goefun-ok" {
		t.Fatalf("输入回显 %q", got)
	}
}

// TestE运行_mac 等待本地 bash 命令完成后检查临时文件内容。
func TestE运行_mac(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("运行命令需要 bash")
	}
	file := filepath.Join(t.TempDir(), "result")
	t.Setenv("GOEFUN_COMMAND_RESULT", file)
	E运行.mac(`printf 'ok' > "$GOEFUN_COMMAND_RESULT"`, true, nil)
	checkFile(t, file, "ok")
}
