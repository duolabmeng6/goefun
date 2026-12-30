//go:build linux || windows

package file_test

import (
	"context"
	"flag"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/file"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestProcessLocks 通过独立子进程验证共享限制、阻止重写和跨进程区域锁。
func TestProcessLocks(t *testing.T) {
	if args := flag.Args(); len(args) == 3 && args[0] == "子进程检查文件锁" {
		path, mode := args[1], args[2]
		if mode == "禁止写" {
			testcheck.Requiref(t, file.E打开文件(path, file.E重写) == 0, "其他进程仍可重写文件")
			h := file.E打开文件(path, file.E读入)
			defer file.E关闭文件(h)
			testcheck.Requiref(t, h != 0 && file.E读入文本(h) == "abcdef", "禁止写不应妨碍读取")
			return
		}
		h := file.E打开文件(path)
		defer file.E关闭文件(h)
		if h == 0 || file.E锁住文件(h, 1, 2) || !file.E移动读写位置(h, 1) || file.E写出文本(h, "z") || len(file.E读入字节集(h, 1)) != 0 {
			t.Fatal("其他进程仍可读写锁定区域")
		}
		testcheck.Requiref(t, file.E移动读写位置(h, 4) && file.E写出文本(h, "X"), "不相关区域被锁定")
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
	testcheck.Requiref(t, h != 0, "共享打开失败")
	child("禁止写")
	file.E关闭文件(h)
	h = file.E打开文件(path, file.E读入)
	testcheck.Requiref(t, file.E锁住文件(h, 1, 2), "只读文件加锁失败")
	child("区域")
	testcheck.Requiref(t, file.E解锁文件(h, 1, 2), "解锁失败")
	file.E关闭文件(h)
	if got := file.E读入文本(path); got != "abcdXf" {
		t.Fatalf("意外修改 %q", got)
	}
}

// Test单字段跨进程锁 对照单独读取与通用解码，检查短尾块的预读、目标和位置。
func Test单字段跨进程锁(t *testing.T) {
	const locked = 65537
	if args := flag.Args(); len(args) == 2 && args[0] == "子进程检查数值锁" {
		h := file.E打开文件(args[1], file.E读入)
		testcheck.Requiref(t, h != 0, "读进程打开失败")
		defer file.E关闭文件(h)
		// Windows 对整个预读区间检查锁。Linux 只返回锁之前的可读部分。
		for _, tc := range []struct {
			start, size int
			want        bool
		}{
			{locked - 1, 1, runtime.GOOS != "windows"},
			{0, locked, runtime.GOOS != "windows"},
			{locked - 4096, 4096, true},
			{0, 65536, true},
			{locked - 1, 2, false},
			{locked, 1, false},
			{locked + 1, 1, true},
		} {
			for _, single := range []bool{false, true} {
				if !file.E移动读写位置(h, tc.start) {
					t.Fatalf("移动到 %d 失败", tc.start)
				}
				old := make([]int8, tc.size)
				dst := old
				args := []any{&dst}
				if !single {
					// 加一个不消费数据的字段，只让解码走通用路径。
					var empty []int8
					args = append(args, &empty)
				}
				ok := file.E读入数据(h, args...)
				pos := file.E取读写位置(h)
				if ok != tc.want || len(dst) != tc.size {
					t.Fatalf("位置 %d 长度 %d 单字段 %v 返回 %v 长度 %d，期望 %v 长度 %d", tc.start, tc.size, single, ok, len(dst), tc.want, tc.size)
				}
				if !ok {
					if pos != tc.start || &dst[0] != &old[0] || dst[0] != 0 {
						t.Fatalf("位置 %d 长度 %d 单字段 %v 失败后未回滚", tc.start, tc.size, single)
					}
					continue
				}
				if pos != tc.start+tc.size || dst[0] != 'a' || dst[len(dst)-1] != 'a' {
					t.Fatalf("位置 %d 长度 %d 单字段 %v 读入结果不符，位置 %d", tc.start, tc.size, single, pos)
				}
			}
		}
		return
	}
	path := fixtureFile(t, strings.Repeat("a", locked+2))
	h := file.E打开文件(path)
	defer file.E关闭文件(h)
	testcheck.Requiref(t, h != 0 && file.E锁住文件(h, locked, 1), "锁定记录之后的字节失败")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^Test单字段跨进程锁$", "--", "子进程检查数值锁", path)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("子进程失败 %v\n%s", err, out)
	}
}
