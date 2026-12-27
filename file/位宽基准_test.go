package file_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/file"
)

// Benchmark数值位宽 用同一数量的元素读取原文或覆盖可编辑文件，末尾包含不足一组的元素。
func Benchmark数值位宽(b *testing.B) {
	读写位宽[int8](b)
	读写位宽[int16](b)
	读写位宽[int32](b)
	读写位宽[int64](b)
	读写位宽[float32](b)
	读写位宽[float64](b)
}

// 读写位宽 通过标准库生成输入并在计时后按原始位模式核对，包含难以用相等比较的浮点数。
func 读写位宽[T any](b *testing.B) {
	var v T
	const n = 16387
	raw := make([]byte, binary.Size(v)*n)
	for i := range raw {
		raw[i] = byte(i*59 + i/13)
	}
	src := make([]T, n)
	if _, err := binary.Decode(raw, binary.LittleEndian, src); err != nil {
		b.Fatal(err)
	}
	for _, op := range []string{"读", "写"} {
		b.Run(fmt.Sprintf("%T/%s", v, op), func(b *testing.B) {
			h := file.E打开内存文件()
			if h <= 0 {
				b.Fatal("创建文件失败")
			}
			defer file.E关闭文件(h)
			init := raw
			if op == "写" {
				init = make([]byte, len(raw))
			}
			if !file.E写出字节集(h, init) {
				b.Fatal("准备文件失败")
			}
			dst := make([]T, n)
			for b.Loop() {
				if !file.E移到文件首(h) {
					b.Fatal("定位失败")
				}
				if op == "读" {
					if !file.E读入数据(h, &dst) {
						b.Fatal("读取失败")
					}
				} else if !file.E写出数据(h, src) {
					b.Fatal("写入失败")
				}
			}
			if file.E取读写位置(h) != len(raw) {
				b.Fatal("位置错误")
			}
			if op == "读" {
				got, err := binary.Append(nil, binary.LittleEndian, dst)
				if err != nil || !bytes.Equal(got, raw) {
					b.Fatal("读取的数值不符")
				}
			} else if !file.E移到文件首(h) || !bytes.Equal(file.E读入字节集(h, len(raw)+1), raw) {
				b.Fatal("写入的内容不符")
			}
		})
	}
}
