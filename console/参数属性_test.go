package console_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/console"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test调试参数属性 变长参数按位置展开，每次调用追加一个换行，空参数也占一行。
func Test调试参数属性(t *testing.T) {
	samples := []any{"汉字", "", 42, true, nil, []byte{1, 2, 3}, 1.25}
	labels := []string{"汉字", "", "int(42)", "bool(true)", "<nil>(<nil>)", "[]uint8([1 2 3])", "float64(1.25)"}
	var want strings.Builder
	got := captureOutput(t, func() {
		for width := 0; width <= len(samples); width++ {
			for start := 0; start+width <= len(samples); start++ {
				args := samples[start : start+width]
				console.E调试输出(args...)
				want.WriteString(strings.Join(labels[start:start+width], " ") + "\n")
				format := strings.Repeat("%v/", width)
				console.E调试输出格式化(format, args...)
				fmt.Fprintf(&want, format, args...)
			}
		}
	})
	testcheck.Requiref(t, got == want.String(), "变长参数的个数、次序或换行被改变")
}
