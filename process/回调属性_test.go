package process_test

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v3/process"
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
