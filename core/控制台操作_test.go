package core_test

import (
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/duolabmeng6/goefun/v2/console"
	"github.com/duolabmeng6/goefun/v2/core"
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
	core.E标准输出("第", 3, "行")
	// Output:
	// [第 3 行]
}

// 查看调试输出的类型信息。
func ExampleE调试输出() {
	core.E调试输出("数量", 3)
	// Output:
	// 数量 int(3)
}

// 按指定宽度打印编号。
func ExampleE调试输出格式化() {
	core.E调试输出格式化("编号 %03d\n", 7)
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
	fmt.Println(core.E标准输入())
	// Output:
	// 你好
}

// TestE标准输出 捕获标准输出并核对完整行及换行符。
func TestE标准输出(t *testing.T) {
	got := captureOutput(t, func() { core.E标准输出("第", 3, "行") })
	testcheck.Requiref(t, got == "[第 3 行]\n", "输出 %q", got)
}

// TestE调试输出 捕获标准输出并核对完整行及换行符。
func TestE调试输出(t *testing.T) {
	got := captureOutput(t, func() { core.E调试输出("数量", 3) })
	testcheck.Requiref(t, got == "数量 int(3)\n", "输出 %q", got)
}

// TestE调试输出格式化 捕获标准输出并核对完整行及换行符。
func TestE调试输出格式化(t *testing.T) {
	got := captureOutput(t, func() { core.E调试输出格式化("编号 %03d\n", 7) })
	testcheck.Requiref(t, got == "编号 007\n", "输出 %q", got)
}

// TestE标准输入 验证统一入口与领域包共享同一份预读内容，保留末行和输入结束语义。
func TestE标准输入(t *testing.T) {
	in, err := os.CreateTemp(t.TempDir(), "stdin")
	testcheck.NoError(t, err)
	defer in.Close()
	testcheck.NoError(t, testcheck.ErrOf(in.WriteString("首行\r\n领域包\n末行")))
	testcheck.NoError(t, testcheck.ErrOf(in.Seek(0, io.SeekStart)))
	old := os.Stdin
	defer func() { os.Stdin = old }()
	os.Stdin = in
	testcheck.RequireEqualf(t, core.E标准输入(), "首行", "首行")
	testcheck.Equal(t, console.E标准输入(), "领域包")
	testcheck.Equal(t, core.E标准输入(), "末行")
	testcheck.RequireEqualf(t, core.E标准输入(), "", "输入结束后读取")
}
