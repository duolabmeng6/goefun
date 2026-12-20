package core_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/core"
)

// Benchmark子文本替换 核对原文、批量替换及整读后替换的完整结果，替换串中的 $1 应按原样写入。
func Benchmark子文本替换(b *testing.B) {
	const line = "杭州门店 取件码 123456，当天有效。\n"
	const changed = "杭州门店 订单号 123456，当天有效。\n"
	const count = 4096
	batch, renamed := strings.Repeat(line, count), strings.Repeat(changed, count)
	letters := strings.Repeat("Go gO go GO\n", count)
	prefix := strings.Repeat("a", 16384)
	for _, tc := range []struct {
		name, s, old, next  string
		start, n            int
		sensitive, fromFile bool
		want                string
	}{
		{"单条", line, "取件码", "订单号", 1, -1, false, false, changed},
		{"标点", "0.5+0.5", ".", "$1", 0, 1, false, false, "0$15+0.5"},
		{"中文批量", batch, "取件码", "订单号", 1, -1, false, false, renamed},
		{"中文未命中", batch, "会员号", "订单号", 1, -1, false, false, batch},
		{"中文限次", batch, "取件码", "订单号", 1, 1, false, false, changed + batch[len(line):]},
		{"指定起点", batch, "取件码", "订单号", len(line) + 1, -1, false, false, line + renamed[len(changed):]},
		{"区分大小写", batch, "取件码", "订单号", 1, -1, true, false, renamed},
		{"大小写折叠", letters, "go", "$1", 1, -1, false, false, strings.Repeat("$1 $1 $1 $1\n", count)},
		{"字母限次", letters, "go", "$1", 1, 1, false, false, "$1" + letters[2:]},
		{"字母未命中", letters, "kit", "X", 1, -1, false, false, letters},
		{"宽度不同", "KkK ſsS", "k", "◎", 1, -1, false, false, "◎◎◎ ſsS"},
		{"替代字符", "甲\xff\xfe\uFFFD乙", "\uFFFD", "?", 1, -1, false, false, "甲???乙"},
		{"无效查找串", "甲\xff乙", "\xff", "?", 1, -1, false, false, "甲\xff乙"},
		{"读文件后替换", batch, "取件码", "订单号", 1, -1, false, true, renamed},
		{"固定前缀未命中", batch, "订单KO", "X", 1, -1, false, false, batch},
		{"长共同前缀32", prefix, strings.Repeat("A", 31) + "B", "X", 1, -1, false, false, prefix},
		{"长共同前缀33", prefix, strings.Repeat("A", 32) + "B", "X", 1, -1, false, false, prefix},
		{"仅末尾命中", batch + "gO", "go", "$1", 1, -1, false, false, batch + "$1"},
		{"读文件后折叠", letters, "go", "$1", 1, -1, false, true, strings.Repeat("$1 $1 $1 $1\n", count)},
	} {
		var path string
		if tc.fromFile {
			path = filepath.Join(b.TempDir(), "记录.txt")
			if err := os.WriteFile(path, []byte(tc.s), 0600); err != nil {
				b.Fatal(err)
			}
		}
		b.Run(tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				v := tc.s
				if tc.fromFile {
					v = core.E读入文本(path)
				}
				if got := core.E子文本替换(v, tc.old, tc.next, tc.start, tc.n, tc.sensitive); got != tc.want {
					b.Fatalf("第 %d 次替换结果不符，得到 %d 字节，期望 %d 字节", i+1, len(got), len(tc.want))
				}
			}
		})
	}
}
