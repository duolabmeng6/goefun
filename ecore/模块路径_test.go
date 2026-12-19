package ecore

import (
	"path/filepath"
	"testing"
)

// TestSourceDirectory 检查源目录之前的路径被移除，普通路径使用斜线分隔。
func TestSourceDirectory(t *testing.T) {
	for _, tc := range []struct{ in, want string }{{"work/src/company/lib", "company/lib"}, {"work/app", "work/app"}} {
		if got := extractModuleName(filepath.FromSlash(tc.in)); got != tc.want {
			t.Errorf("路径 %q 得到 %q，期望 %q", tc.in, got, tc.want)
		}
	}
}
