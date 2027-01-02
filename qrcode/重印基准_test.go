package qrcode_test

import (
	"bytes"
	"testing"

	"github.com/duolabmeng6/goefun/v2/qrcode"
)

// Benchmark重印标签 分开测每次制码、已创建对象的重印和预览。校验放在计时区间外。
func Benchmark重印标签(b *testing.B) {
	const value = "青禾书店 · 取件码 000386"
	tool := qrcode.E二维码工具类{}
	q, err := qrcode.E二维码类{}.E创建(value, qrcode.E中级)
	if err != nil {
		b.Fatal(err)
	}
	for _, form := range []struct {
		name string
		size int
	}{{"货架", 128}, {"小票", 256}, {"门口", 768}} {
		want, err := tool.E生成二维码(value, form.size, qrcode.E中级)
		if err != nil || len(want) == 0 {
			b.Fatal(err)
		}
		b.Run(form.name+"/制码", func(b *testing.B) {
			var got []byte
			var err error
			for b.Loop() {
				got, err = tool.E生成二维码(value, form.size, qrcode.E中级)
				if err != nil {
					b.Fatal(err)
				}
			}
			if !bytes.Equal(got, want) {
				b.Fatal("生成结果不同")
			}
		})
		b.Run(form.name+"/重印", func(b *testing.B) {
			got := q.E生成二维码(form.size)
			for b.Loop() {
				got = q.E生成二维码(form.size)
			}
			if !bytes.Equal(got, want) {
				b.Fatal("重印结果不同")
			}
		})
	}
	b.Run("坐标", func(b *testing.B) {
		for b.Loop() {
			q.E取坐标数组()
		}
	})
	b.Run("终端", func(b *testing.B) {
		for b.Loop() {
			q.E取图像文本(false)
		}
	})
	b.Run("小终端", func(b *testing.B) {
		for b.Loop() {
			q.E取小图像文本(false)
		}
	})
}
