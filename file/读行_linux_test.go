package file_test

import (
	"context"
	"flag"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/file"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test读行跨进程锁 将换行符中的 LF 单独锁定，子进程先读短行再读到预读块末端的 CR。
func Test读行跨进程锁(t *testing.T) {
	const first = "a\n"
	second := strings.Repeat("x", 127)
	data := first + second + "\r\n末行"
	locked := len(first) + len(second) + 1
	if args := flag.Args(); len(args) == 2 && args[0] == "子进程检查行尾锁" {
		h := file.E打开文件(args[1], file.E读入)
		testcheck.Requiref(t, h != 0, "读进程打开失败")
		defer file.E关闭文件(h)
		if file.E读入一行(h) != "a" || file.E读入一行(h) != second || file.E取读写位置(h) != locked {
			t.Fatal("CR 后的预读不能越过被锁定的 LF")
		}
		testcheck.Requiref(t, file.E读入一行(h) == "" && file.E取读写位置(h) == len(data), "从锁内读取应失败并移到末尾")
		return
	}
	path := fixtureFile(t, data)
	h := file.E打开文件(path)
	testcheck.Requiref(t, h != 0, "持锁进程打开失败")
	defer file.E关闭文件(h)
	testcheck.Requiref(t, file.E锁住文件(h, locked, 1), "锁定 LF 失败")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^Test读行跨进程锁$", "--", "子进程检查行尾锁", path)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("子进程失败 %v\n%s", err, out)
	}
}

// Test读行锁在首块内 下一行前的短行已提供读长提示。锁在内容里时应失败，锁在换行后时应读出整行。
func Test读行锁在首块内(t *testing.T) {
	const prefix = "头\n"
	const line = "下一条记录"
	data := prefix + line + "\r\n" + strings.Repeat("末行\n", 90)
	for _, tc := range []struct {
		offset int
		want   string
		pos    int
	}{
		{0, "", len(data)},
		{4, "", len(data)},
		{len(line), "", len(data)},
		{len(line) + 1, line, len(prefix) + len(line) + 1},
		{len(line) + 2, line, len(prefix) + len(line) + 2},
		{120, line, len(prefix) + len(line) + 2},
	} {
		path := fixtureFile(t, data)
		owner := file.E打开文件(path)
		h := file.E打开文件(path, file.E读入)
		testcheck.Requiref(t, owner != 0 && h != 0, "文件打开失败")
		t.Cleanup(func() {
			file.E关闭文件(h)
			file.E关闭文件(owner)
		})
		testcheck.Requiref(t, file.E读入一行(h) == "头" && file.E锁住文件(owner, len(prefix)+tc.offset, 1), "准备短行或锁失败")
		got := file.E读入一行(h)
		if pos := file.E取读写位置(h); got != tc.want || pos != tc.pos {
			t.Fatalf("锁相对位置 %d，得到 %q 和位置 %d，期望 %q 和 %d", tc.offset, got, pos, tc.want, tc.pos)
		}
	}
}
