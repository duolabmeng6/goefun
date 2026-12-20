package core_test

import (
	"bytes"
	"encoding/binary"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/core"
)

// Benchmark格式数据 比较定宽数值切片、单项记录与长度前缀字节集，循环结束后逐项核对内容。
func Benchmark格式数据(b *testing.B) {
	for _, n := range []int{1, 4096, 65536} {
		name := map[int]string{1: "单项", 4096: "一批", 65536: "大批"}[n]
		values, buf := make([]int32, n), make([]byte, n*4)
		for i := range values {
			values[i] = int32(i*65537 - 31)
			binary.LittleEndian.PutUint32(buf[i*4:], uint32(values[i]))
		}
		for _, op := range []string{"写", "读", "往返", "磁盘往返", "截断", "字节集"} {
			if n != 4096 && (op == "磁盘往返" || op == "字节集") {
				continue
			}
			b.Run(name+"/"+op, func(b *testing.B) {
				var h int
				if op == "磁盘往返" {
					h = core.E打开文件(filepath.Join(b.TempDir(), "数值.bin"), core.E改读)
				} else {
					h = core.E打开内存文件()
				}
				if h <= 0 {
					b.Fatal("创建失败")
				}
				defer core.E关闭文件(h)
				start := buf
				if op == "截断" {
					start = start[:len(start)-1]
				}
				if !core.E写出字节集(h, start) {
					b.Fatal("准备失败")
				}
				dst := make([]int32, n)
				var body []byte
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if !core.E移到文件首(h) {
						b.Fatal("定位失败")
					}
					switch op {
					case "截断":
						if core.E读入数据(h, &dst) || core.E取读写位置(h) != 0 {
							b.Fatal("截断没有回滚")
						}
					case "字节集":
						if !core.E写出数据(h, buf) || !core.E移到文件首(h) || !core.E读入数据(h, &body) {
							b.Fatal("字节集失败")
						}
					default:
						if op != "读" && !core.E写出数据(h, values) {
							b.Fatal("写失败")
						}
						if op != "写" && (op != "读" && !core.E移到文件首(h) || !core.E读入数据(h, &dst)) {
							b.Fatal("读失败")
						}
					}
				}
				b.StopTimer()
				switch op {
				case "字节集":
					if !bytes.Equal(body, buf) {
						b.Fatal("字节集不一致")
					}
				case "写":
					if !core.E移到文件首(h) || !bytes.Equal(core.E读入字节集(h, len(buf)+1), buf) {
						b.Fatal("写出的字节不一致")
					}
				default:
					if len(dst) != n {
						b.Fatal("长度错误")
					}
					for i, v := range dst {
						want := values[i]
						if op == "截断" {
							want = 0
						}
						if v != want {
							b.Fatalf("下标 %d 得到 %d，期望 %d", i, v, want)
						}
					}
				}
			})
		}
	}
}
