package file_test

import (
	"os"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/file"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test读行外部变化 每次读取前用独立的文件句柄改写尚未消费的输入，检查位置、尾部截短和再次追加。
func Test读行外部变化(t *testing.T) {
	const prefix = "开始\n"
	path := fixtureFile(t, prefix+strings.Repeat("旧行\r\n", 500))
	h := file.E打开文件(path, file.E读入)
	testcheck.Requiref(t, h != 0, "打开失败")
	defer file.E关闭文件(h)
	rewrite := func(s string) {
		t.Helper()
		testcheck.NoError(t, os.WriteFile(path, []byte(s), 0600))
	}
	read := func(line string, pos int) {
		t.Helper()
		got := file.E读入一行(h)
		if at := file.E取读写位置(h); got != line || at != pos {
			t.Fatalf("得到 %q 和位置 %d，期望 %q 和 %d", got, at, line, pos)
		}
	}
	read("开始", len(prefix))
	first := prefix + "新行\r\n"
	rewrite(first + strings.Repeat("第二行\n", 128))
	read("新行", len(first))
	next := "改写\x00\x1a\xff"
	second := first + next + "\r"
	rewrite(second + strings.Repeat("a", 300))
	read(next, len(second))
	// 上一行以单独的 CR 结束，此次写入的 LF 必须保留为空行。
	rewrite(second + "\n末行")
	read("", len(second)+1)
	read("末行", len(second+"\n末行"))
	rewrite("ab")
	read("", 2)
	rewrite("ab最后\r\n")
	read("最后", len("ab最后\r\n"))
	testcheck.Requiref(t, file.E是否在文件尾(h), "末行读取后未到文件尾")
}

// Test读行追加跨界 在已知的旧文件尾后补齐 CRLF 或汉字，检查旧长度不会变成截断位置。
func Test读行追加跨界(t *testing.T) {
	const head = "首行\n"
	for _, n := range []int{1, 2, 63, 126, 127, 128, 129, 4095, 4096} {
		body := strings.Repeat("x", n-1)
		for _, tail := range []struct{ before, after, line string }{
			{"\r", "\n", body},
			{"\xe7", "\x94\xb2\r\n", body + "甲"},
			{"x", "下一段\n", body + "x下一段"},
		} {
			start := head + body + tail.before
			path := fixtureFile(t, start)
			h := file.E打开文件(path, file.E读入)
			testcheck.Requiref(t, h != 0, "打开失败")
			t.Cleanup(func() { file.E关闭文件(h) })
			testcheck.Requiref(t, file.E读入一行(h) == "首行", "首行读取失败")
			full := start + tail.after
			testcheck.NoError(t, os.WriteFile(path, []byte(full+"附录"), 0600))
			if got := file.E读入一行(h); got != tail.line || file.E取读写位置(h) != len(full) || file.E读入一行(h) != "附录" {
				t.Fatalf("原有余量 %d，追加 %q 后正文或位置错误", n, tail.after)
			}
		}
	}
}

// Fuzz磁盘读行 对照逐字节模型，在同一文件号上交替验证行长变化、短读和结束位置。
func Fuzz磁盘读行(f *testing.F) {
	for _, s := range []string{
		"", "\r\n\r\n\x1a\x00\xff",
		"头\n" + strings.Repeat("记录\r\n", 80),
		"a\n" + strings.Repeat("x", 127) + "\r\n末行",
		strings.Repeat("a", 2046) + "\r" + strings.Repeat("乙", 2048) + "\n",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 64<<10 {
			t.Skip()
		}
		// 先读一个短行，使任意输入都有机会成为第二次读取的首块。
		m := 文件模型{内容: "首行\n" + s}
		h := file.E打开文件(fixtureFile(t, m.内容), file.E读入)
		testcheck.Requiref(t, h != 0, "打开失败")
		defer file.E关闭文件(h)
		for j := 0; j < 128; j++ {
			atEnd := m.位置 == len(m.内容)
			want := m.读文本(true, len(m.内容))
			got := file.E读入一行(h)
			if pos := file.E取读写位置(h); got != want || pos != m.位置 {
				t.Fatalf("第 %d 行读到 %d 字节、位置 %d，期望 %d、%d", j+1, len(got), pos, len(want), m.位置)
			}
			if atEnd {
				break
			}
		}
	})
}
