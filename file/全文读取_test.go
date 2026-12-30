package file_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v2/file"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test全文读取属性 按路径读取必须原样保留所有字节，结果不随后续读取、修改和删除而改变。
func Test全文读取属性(t *testing.T) {
	name := filepath.Join(t.TempDir(), "快照.txt")
	unit := []byte("全文\x00\x1a\r\n\xff\x80🌿\xe4\xb8")
	data := bytes.Repeat(unit, 1+(1<<20)/len(unit))
	sizes := []int{0, 1, 2, 63, 255, 409, 410, 511, 512, 513, 4095, 4096, 4097, 65535, 65536, 65537, 1 << 20}
	results := make([]string, len(sizes))
	for i, n := range sizes {
		testcheck.NoError(t, os.WriteFile(name, data[:n], 0600))
		got := file.E读入文本(name)
		testcheck.Requiref(t, got == string(data[:n]) && file.E读入文本(name, n) == "", "%d 字节的路径读取结果或长度参数行为不符", n)
		results[i] = got
		other := file.E读入文件(name)
		testcheck.Requiref(t, bytes.Equal(other, data[:n]), "%d 字节另读内容不同", n)
		clear(other)
		testcheck.Requiref(t, got == string(data[:n]), "%d 字节的返回文本与可修改切片共享", n)
	}
	testcheck.NoError(t, os.Remove(name))
	testcheck.Requiref(t, file.E读入文本(name) == "", "打开失败应返回空串")
	for i, n := range sizes {
		testcheck.Requiref(t, results[i] == string(data[:n]), "原文件改写或移除后，%d 字节的快照发生变化", n)
	}
}

// Benchmark按路径读取全文 分别计量小文件和多种大小的完整读取，计时结束后核对原始字节。
func Benchmark按路径读取全文(b *testing.B) {
	for _, n := range []int{64, 4096, 256 << 10, 4 << 20} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			data := bytes.Repeat([]byte("中文\x00\xff"), n/8)
			path := filepath.Join(b.TempDir(), "全文.txt")
			if err := os.WriteFile(path, data, 0600); err != nil {
				b.Fatal(err)
			}
			b.SetBytes(int64(len(data)))
			b.ReportAllocs()
			var got string
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				got = file.E读入文本(path)
			}
			b.StopTimer()
			if got != string(data) {
				b.Fatal("读取结果不一致")
			}
		})
	}
}
