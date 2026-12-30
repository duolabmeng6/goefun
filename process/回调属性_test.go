package process_test

import (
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

// Test等待回调属性 核对不同长度、空行、CRLF、未终止末行及失败退出时的输出顺序。
func Test等待回调属性(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("当前平台无 bash")
	}
	for _, n := range []int{0, 1, 16, 4095, 4096, 4097, 65535, 65536, 65537} {
		for _, exit := range []int{0, 3} {
			command := fmt.Sprintf(`printf '甲\r\n\n'; printf '%%*s' %d ''; printf '乙'; printf '失败' >&2; exit %d`, n, exit)
			events := []string{}
			got := process.E运行_mac(command, true, func(line string) { events = append(events, line) })
			want := "甲\n\n" + strings.Repeat(" ", n) + "乙"
			if len(events) != 3 || strings.Join(events, "\n") != want {
				t.Fatalf("长度 %d 退出 %d，回调顺序错误", n, exit)
			}
			want += "\n"
			if exit != 0 {
				want += "失败"
			}
			if got != want {
				t.Fatalf("长度 %d 退出 %d，实际 %d 字节，期望 %d 字节", n, exit, len(got), len(want))
			}
		}
	}
}

// Test原始输出属性 用只回显输入的替身核对字节，不把任何样本作为命令解释。
func Test原始输出属性(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Log("Windows 由 TestE运行_win 直接验证 PowerShell")
		return
	}
	dir := t.TempDir()
	echo := filepath.Join(dir, "powershell")
	testcheck.NoError(t, os.WriteFile(echo, []byte("#!/bin/sh\nexec /bin/cat\n"), 0700))
	t.Setenv("PATH", dir)
	for _, n := range []int{0, 1, 4095, 4096, 65535, 65536, 65537} {
		for _, suffix := range []string{"", "\r\n", "\xff\x00\x81", "中文🌱\n尾"} {
			input := strings.Repeat("a", n) + suffix
			if got := process.E运行_win(input, true); got != input {
				t.Fatalf("%d 字节附加 %q，得到 %d 字节", n, suffix, len(got))
			}
		}
	}
}

// Test异步回调属性 验证命令返回值和按序的后台回调，含空行、非零退出以及超过管道容量的末行。
func Test异步回调属性(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("当前平台无 bash")
	}
	for _, n := range []int{0, 4096, 65537} {
		for _, code := range []int{0, 3} {
			result := make(chan string, 4)
			command := fmt.Sprintf(`printf '甲\r\n\n'; printf '%%*s' %d ''; printf '乙'; exit %d`, n, code)
			out := process.E运行_mac(command, false, func(line string) { result <- line })
			if out != "" {
				t.Fatalf("异步启动返回 %q", out)
			}
			for i, want := range []string{"甲", "", strings.Repeat(" ", n) + "乙"} {
				select {
				case got := <-result:
					if got != want {
						t.Fatalf("长度 %d 退出 %d，第 %d 行得到 %d 字节", n, code, i, len(got))
					}
				case <-time.After(5 * time.Second):
					t.Fatalf("长度 %d 退出 %d，第 %d 行等待超时", n, code, i)
				}
			}
		}
	}
}
