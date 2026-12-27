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
)

// Test读行跨进程锁 将换行符中的 LF 单独锁定，子进程先读短行再读到预读块末端的 CR。
func Test读行跨进程锁(t *testing.T) {
	const first = "a\n"
	second := strings.Repeat("x", 127)
	data := first + second + "\r\n末行"
	locked := len(first) + len(second) + 1
	if args := flag.Args(); len(args) == 2 && args[0] == "子进程检查行尾锁" {
		h := file.E打开文件(args[1], file.E读入)
		if h == 0 {
			t.Fatal("读进程打开失败")
		}
		defer file.E关闭文件(h)
		if file.E读入一行(h) != "a" || file.E读入一行(h) != second || file.E取读写位置(h) != locked {
			t.Fatal("CR 后的预读不能越过被锁定的 LF")
		}
		if file.E读入一行(h) != "" || file.E取读写位置(h) != len(data) {
			t.Fatal("从锁内读取应失败并移到末尾")
		}
		return
	}
	path := fixtureFile(t, data)
	h := file.E打开文件(path)
	if h == 0 {
		t.Fatal("持锁进程打开失败")
	}
	defer file.E关闭文件(h)
	if !file.E锁住文件(h, locked, 1) {
		t.Fatal("锁定 LF 失败")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^Test读行跨进程锁$", "--", "子进程检查行尾锁", path)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("子进程失败 %v\n%s", err, out)
	}
}
