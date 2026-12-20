//go:build linux || windows

package file_test

import (
	"context"
	"flag"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/file"
)

// TestProcessLocks 通过独立子进程验证共享限制、阻止重写和跨进程区域锁。
func TestProcessLocks(t *testing.T) {
	if args := flag.Args(); len(args) == 3 && args[0] == "子进程检查文件锁" {
		path, mode := args[1], args[2]
		if mode == "禁止写" {
			if file.E打开文件(path, file.E重写) != 0 {
				t.Fatal("其他进程仍可重写文件")
			}
			h := file.E打开文件(path, file.E读入)
			defer file.E关闭文件(h)
			if h == 0 || file.E读入文本(h) != "abcdef" {
				t.Fatal("禁止写不应妨碍读取")
			}
			return
		}
		h := file.E打开文件(path)
		defer file.E关闭文件(h)
		if h == 0 || file.E锁住文件(h, 1, 2) || !file.E移动读写位置(h, 1) || file.E写出文本(h, "z") || len(file.E读入字节集(h, 1)) != 0 {
			t.Fatal("其他进程仍可读写锁定区域")
		}
		if !file.E移动读写位置(h, 4) || !file.E写出文本(h, "X") {
			t.Fatal("不相关区域被锁定")
		}
		return
	}
	path := fixtureFile(t, "abcdef")
	child := func(mode string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestProcessLocks$", "--", "子进程检查文件锁", path, mode)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("子进程失败 %v\n%s", err, out)
		}
	}
	h := file.E打开文件(path, file.E读入, file.E禁止写)
	if h == 0 {
		t.Fatal("共享打开失败")
	}
	child("禁止写")
	file.E关闭文件(h)
	h = file.E打开文件(path, file.E读入)
	if !file.E锁住文件(h, 1, 2) {
		t.Fatal("只读文件加锁失败")
	}
	child("区域")
	if !file.E解锁文件(h, 1, 2) {
		t.Fatal("解锁失败")
	}
	file.E关闭文件(h)
	if got := file.E读入文本(path); got != "abcdXf" {
		t.Fatalf("意外修改 %q", got)
	}
}
