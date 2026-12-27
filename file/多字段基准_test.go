package file_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"slices"
	"testing"

	"github.com/duolabmeng6/goefun/v2/file"
)

// Benchmark多字段数值 在两个数值切片的前后分别写入标记，中间使用文本分隔，核对小端字节和各字段。
func Benchmark多字段数值(b *testing.B) {
	for _, n := range []int{1, 4096, 32769} {
		a, c := make([]int32, n), make([]float64, n)
		for i := range n {
			a[i] = int32(i*65537 - 31)
			c[i] = float64(i*17) / 31
		}
		const head = byte(0xad)
		const middle = "示例"
		const tail = uint16(0x1234)
		raw := []byte{head}
		for _, x := range a {
			raw = binary.LittleEndian.AppendUint32(raw, uint32(x))
		}
		raw = append(append(raw, middle...), 0)
		raw, err := binary.Append(raw, binary.LittleEndian, c)
		if err != nil {
			b.Fatal(err)
		}
		raw = binary.LittleEndian.AppendUint16(raw, tail)
		for _, op := range []string{"读", "写", "往返", "截断"} {
			b.Run(fmt.Sprintf("%d/%s", n, op), func(b *testing.B) {
				h := file.E打开内存文件()
				if h <= 0 {
					b.Fatal("打开失败")
				}
				defer file.E关闭文件(h)
				data := raw
				if op == "写" || op == "往返" {
					data = make([]byte, len(raw))
				}
				if op == "截断" {
					data = data[:len(data)-1]
				}
				if !file.E写出字节集(h, data) {
					b.Fatal("准备失败")
				}
				var id byte
				var s string
				var end uint16
				x, y := make([]int32, n), make([]float64, n)
				b.ReportAllocs()
				for b.Loop() {
					if !file.E移到文件首(h) {
						b.Fatal("定位失败")
					}
					if (op == "写" || op == "往返") && !file.E写出数据(h, head, a, middle, c, tail) {
						b.Fatal("写入失败")
					}
					if op == "往返" && !file.E移到文件首(h) {
						b.Fatal("回到文件首失败")
					}
					if op != "写" && file.E读入数据(h, &id, &x, &s, &y, &end) == (op == "截断") {
						b.Fatal("读入返回值错误")
					}
				}
				if op == "截断" {
					if file.E取读写位置(h) != 0 || id != 0 || end != 0 || s != "" || x[0] != 0 || y[0] != 0 {
						b.Fatal("失败后未回滚")
					}
					return
				}
				if file.E取读写位置(h) != len(raw) {
					b.Fatal("位置错误")
				}
				if op != "写" && (id != head || end != tail || s != middle || !slices.Equal(x, a) || !slices.Equal(y, c)) {
					b.Fatal("字段错误")
				}
				if !file.E移到文件首(h) || !bytes.Equal(raw, file.E读入字节集(h, len(raw)+1)) {
					b.Fatal("原始字节错误")
				}
			})
		}
	}
}
