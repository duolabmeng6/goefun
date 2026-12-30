package core_test

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/core"
	"github.com/duolabmeng6/goefun/v2/file"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestFileHandles 检查两个入口共享文件号、读写位置、锁和关闭状态。
func TestFileHandles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "一行.txt")
	a := core.E打开文件(path, core.E改读)
	b := file.E打开文件(path)
	defer core.E关闭文件(a)
	defer file.E关闭文件(b)
	if a <= 0 || b <= 0 || a == b || !core.E写文本行(a, "甲", "乙") || file.E取文件长度(a) != 10 || core.E取文件长度(b) != 10 {
		t.Fatal("共享文件长度错误")
	}
	testcheck.Requiref(t, core.E锁住文件(a, 0, 5) && !file.E锁住文件(b, 1, 2) && core.E解锁文件(a, 0, 5), "两个入口未使用同一把锁")
	testcheck.Requiref(t, core.E读入一行(b) == "甲" && file.E读入一行(b) == "乙" && core.E是否在文件尾(b), "读取位置不一致")
	if !core.E移到文件首(a) || !core.E插入文本行(a, "前言") || file.E读入一行(a) != "前言" || core.E取读写位置(a) != 8 {
		t.Fatal("插入文本行失败")
	}
	if !core.E移动读写位置(a, 0) || !core.E删除数据(a, 8) || !core.E插入文本(a, "A") || core.E读入文本(a) != "A甲\r\n乙\r\n" {
		t.Fatal("插入删除位置错误")
	}
	if !core.E移到文件尾(a) || !core.E写出文本(a, "末") || !core.E移动读写位置(a, core.E文件尾, -3) || file.E读入文本(a, 3) != "末" {
		t.Fatal("文件尾追加失败")
	}
	core.E关闭文件(a)
	testcheck.Requiref(t, file.E取读写位置(a) == -1, "关闭状态未同步")
}

// TestMemoryRecords 验证统一入口对字节集和格式化数据的转发与清理。
func TestMemoryRecords(t *testing.T) {
	a := core.E打开内存文件()
	if a <= 0 || !core.E写出字节集(a, []byte{1}, []byte{3}) || !core.E移动读写位置(a, 1) || !core.E插入字节集(a, []byte{2}) || !core.E移到文件首(a) {
		t.Fatal("内存写入失败")
	}
	if got := core.E读入字节集(a, 5); !bytes.Equal(got, []byte{1, 2, 3}) {
		t.Fatalf("读到 %v", got)
	}
	testcheck.Requiref(t, core.E写出数据(a, "编号", 12) && core.E移动读写位置(a, 3), "记录写入失败")
	var name string
	var n int
	testcheck.Requiref(t, core.E读入数据(a, &name, &n) && name == "编号" && n == 12, "格式化记录不匹配")
	core.E关闭所有文件()
	testcheck.Requiref(t, file.E取文件长度(a) == -1, "未清理内存文件")
}
