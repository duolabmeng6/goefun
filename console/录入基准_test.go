package console_test

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/console"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Benchmark取货录入 每次从文件起点读取相同的完整一行，包括一次定位和校验。
func Benchmark取货录入(b *testing.B) {
	original := os.Stdin
	defer func() { os.Stdin = original }()
	for _, tc := range []struct{ title, line string }{
		{"收尾", ""}, {"取货码", "000386\r\n"}, {"备注", strings.Repeat("青禾书店", 255) + "\n"}, {"明细", strings.Repeat("青禾书店", 5120) + "\r\n"},
	} {
		b.Run(tc.title, func(b *testing.B) {
			in, err := os.CreateTemp(b.TempDir(), "pickup")
			testcheck.NoError(b, err)
			defer in.Close()
			testcheck.NoError(b, testcheck.ErrOf(in.WriteString(tc.line)))
			os.Stdin = in
			want := strings.TrimRight(tc.line, "\r\n")
			for b.Loop() {
				if _, err := in.Seek(0, io.SeekStart); err != nil {
					b.Fatal(err)
				}
				if got := console.E标准输入(); got != want {
					b.Fatalf("字节数 %d，期望 %d", len(got), len(want))
				}
			}
		})
	}
}
