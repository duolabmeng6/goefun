package process_test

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

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/process"
)

// E运行 用相同的测试约定组织两个平台的命令入口。
var E运行 = struct {
	win func(string, bool) string
	mac func(string, bool, any) string
}{process.E运行_win, process.E运行_mac}

// 等待一毫秒并核对经过的时间。
func ExampleE延时() {
	start := time.Now()
	process.E延时(1)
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
	process.E运行_win("Write-Output 'Go'", true)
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
	process.E运行_mac("printf 'done' > status.txt", true, nil)
	b, err := os.ReadFile("status.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))
	// Output:
	// done
}

// TestE延时 使用单调时钟验证毫秒单位。
func TestE延时(t *testing.T) {
	start := time.Now()
	process.E延时(2)
	if elapsed := time.Since(start); elapsed < 2*time.Millisecond {
		t.Fatalf("只等待了 %v", elapsed)
	}
	process.E延时(0)
}

// TestE运行_win 在 Windows 检查本地输出，其他系统使用只回显标准输入的替身。
func TestE运行_win(t *testing.T) {
	if runtime.GOOS == "windows" {
		if out := process.E运行_win("Write-Output 'goefun-ok'\n", true); !strings.Contains(out, "goefun-ok") {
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
	if b, err := os.ReadFile(file); err != nil || string(b) != "ok" {
		t.Fatalf("内容 %q，错误 %v", b, err)
	}
}

// TestProcessOutput 核对回调的末行、同步完成和超过管道容量的错误输出。
func TestProcessOutput(t *testing.T) {
	var lines []string
	got := process.E运行_mac(`printf '甲\r\n乙'`, true, func(line string) { lines = append(lines, line) })
	testcheck.Requiref(t, got == "甲\n乙\n" && strings.Join(lines, ",") == "甲,乙", "输出 %q，回调 %v", got, lines)
	got = process.E运行_mac(`printf '%070000d' 0 >&2; exit 1`, true, nil)
	testcheck.Requiref(t, len(got) == 70000, "错误输出长度 %d", len(got))
	done := make(chan string, 1)
	if got := process.E运行_mac(`printf '完成'`, false, func(line string) { done <- line }); got != "" {
		t.Fatalf("异步返回 %q", got)
	}
	select {
	case line := <-done:
		testcheck.Requiref(t, line == "完成", "回调 %q", line)
	case <-time.After(5 * time.Second):
		t.Fatal("回调超时")
	}
}
