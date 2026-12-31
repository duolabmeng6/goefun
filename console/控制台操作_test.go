package console_test

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/duolabmeng6/goefun/v2/console"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// captureOutput 将短小的同步输出写入临时文件并恢复原标准输出。
func captureOutput(t *testing.T, fn func()) string {
	t.Helper()
	out, err := os.CreateTemp(t.TempDir(), "stdout")
	testcheck.NoError(t, err)
	defer out.Close()
	original := os.Stdout
	defer func() { os.Stdout = original }()
	os.Stdout = out
	fn()
	testcheck.NoError(t, testcheck.ErrOf(out.Seek(0, io.SeekStart)))
	b, err := io.ReadAll(out)
	testcheck.NoError(t, err)
	return string(b)
}

// 查看多个参数组成的切片。
func ExampleE标准输出() {
	console.E标准输出("第", 3, "行")
	// Output:
	// [第 3 行]
}

// 查看调试输出的类型信息。
func ExampleE调试输出() {
	console.E调试输出("数量", 3)
	// Output:
	// 数量 int(3)
}

// 按指定宽度打印编号。
func ExampleE调试输出格式化() {
	console.E调试输出格式化("编号 %03d\n", 7)
	// Output:
	// 编号 007
}

// 用管道模拟输入一行文字，无需手动输入。
func ExampleE标准输入() {
	读端, 写端, err := os.Pipe()
	if err != nil {
		panic(err)
	}
	defer 读端.Close()
	原输入 := os.Stdin
	defer func() { os.Stdin = 原输入 }()
	os.Stdin = 读端
	if _, err := 写端.WriteString("你好\n"); err != nil {
		panic(err)
	}
	if err := 写端.Close(); err != nil {
		panic(err)
	}
	fmt.Println(console.E标准输入())
	// Output:
	// 你好
}

// TestE标准输出 捕获标准输出并核对完整行及换行符。
func TestE标准输出(t *testing.T) {
	got := captureOutput(t, func() { console.E标准输出("第", 3, "行") })
	testcheck.Requiref(t, got == "[第 3 行]\n", "输出 %q", got)
}

// TestE调试输出 捕获标准输出并核对完整行及换行符。
func TestE调试输出(t *testing.T) {
	got := captureOutput(t, func() { console.E调试输出("数量", 3) })
	testcheck.Requiref(t, got == "数量 int(3)\n", "输出 %q", got)
}

// TestE调试输出格式化 捕获标准输出并核对完整行及换行符。
func TestE调试输出格式化(t *testing.T) {
	got := captureOutput(t, func() { console.E调试输出格式化("编号 %03d\n", 7) })
	testcheck.Requiref(t, got == "编号 007\n", "输出 %q", got)
}

// TestE标准输入 连续读取整批记录，包含空行、空格、超过扫描器默认限制的明细和没有换行的末项。
func TestE标准输入(t *testing.T) {
	old := os.Stdin
	defer func() { os.Stdin = old }()
	long := strings.Repeat("青禾书店 ", 8192)
	for _, tc := range []struct {
		content string
		want    []string
	}{
		{"000386\r\n原店\n", []string{"000386"}},
		{" 北 店 \r\n\n" + long + "\n自提\r", []string{" 北 店 ", "", long, "自提", "", ""}},
		{"\x00\r\r\n\xff\n", []string{"\x00\r", "\xff", ""}},
	} {
		in, err := os.CreateTemp(t.TempDir(), "stdin")
		testcheck.NoError(t, err)
		testcheck.NoError(t, testcheck.ErrOf(in.WriteString(tc.content)))
		testcheck.NoError(t, testcheck.ErrOf(in.Seek(0, io.SeekStart)))
		os.Stdin = in
		for i, want := range tc.want {
			got := console.E标准输入()
			if got != want {
				t.Fatalf("第 %d 行不符，读取 %d 字节，期望 %d 字节", i+1, len(got), len(want))
			}
		}
		testcheck.NoError(t, in.Close())
	}
}

// Test并发读管道 多个读者从一个管道取货，逐行检查没有遗漏或重复。
func Test并发读管道(t *testing.T) {
	in, out, err := os.Pipe()
	testcheck.NoError(t, err)
	defer in.Close()
	old := os.Stdin
	defer func() { os.Stdin = old }()
	os.Stdin = in
	const n = 1000
	done := make(chan error, 1)
	go func() {
		defer out.Close()
		for i := range n {
			if _, err := fmt.Fprintln(out, i); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	got := make([]string, n)
	var readers sync.WaitGroup
	for start := range 8 {
		readers.Go(func() {
			for i := start; i < n; i += 8 {
				got[i] = console.E标准输入()
			}
		})
	}
	readers.Wait()
	testcheck.NoError(t, <-done)
	seen := make([]bool, n)
	for _, line := range got {
		id, err := strconv.Atoi(line)
		if err != nil || id < 0 || id >= n || seen[id] {
			t.Fatalf("意外或重复行 %q", line)
		}
		seen[id] = true
	}
}
