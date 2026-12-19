package ecore

import (
	"runtime"
	"strings"
	"testing"
)

func TestE运行_mac(t *testing.T) {
	//command := "ping www.baidu.com"
	command := "ls -al"
	wait := true
	output := E运行_mac(command, wait, func(line string) {
		t.Log("??x", line)
	})
	t.Log("??", output)
	//  add  more  tests  here
}

func TestE运行_win(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("仅在 Windows 上运行 PowerShell")
	}
	if out := E运行_win("Write-Output 'goefun-ok'\n", true); !strings.Contains(out, "goefun-ok") {
		t.Fatalf("PowerShell 输出异常 %q", out)
	}
}
