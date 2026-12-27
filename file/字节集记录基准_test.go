package file_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"testing"

	"github.com/duolabmeng6/goefun/v2/file"
)

// Benchmark字节集记录 对比首次写入和覆盖后的内存文件，核对长度前缀、读取位置和交付切片的容量。
func Benchmark字节集记录(b *testing.B) {
	for _, form := range []string{"原文", "改写"} {
		for _, n := range []int{0, 8, 240, 480, 481, 511, 512, 4096} {
			b.Run(fmt.Sprintf("%s/%d", form, n), func(b *testing.B) {
				h := file.E打开内存文件()
				if h <= 0 {
					b.Fatal("创建失败")
				}
				defer file.E关闭文件(h)
				src := bytes.Repeat([]byte{0x87}, n)
				raw := append(binary.LittleEndian.AppendUint32(nil, uint32(n)), src...)
				if !file.E写出字节集(h, raw) || form == "改写" && (!file.E移到文件首(h) || !file.E写出字节集(h, raw[:1])) {
					b.Fatal("准备记录失败")
				}
				var out []byte
				for b.Loop() {
					if !file.E移到文件首(h) || !file.E读入数据(h, &out) {
						b.Fatal("读取失败")
					}
				}
				ref, err := io.ReadAll(io.LimitReader(bytes.NewReader(src), int64(n)))
				if err != nil || out == nil || !bytes.Equal(ref, out) || cap(ref) != cap(out) || file.E取读写位置(h) != len(raw) {
					b.Fatalf("得到长度 %d 容量 %d，期望长度 %d 容量 %d，错误 %v", len(out), cap(out), len(ref), cap(ref), err)
				}
			})
		}
	}
}
