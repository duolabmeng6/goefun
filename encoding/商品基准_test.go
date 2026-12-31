package encoding_test

import (
	"bufio"
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/charset"
	"github.com/duolabmeng6/goefun/v2/encoding"
)

// Benchmark导入商品 读入不同长度的门店资料，核对每种读取方式的字节内容。
func Benchmark导入商品(b *testing.B) {
	for _, n := range []int{1, 1024} {
		text := strings.Repeat("编号,000386,青禾书店,9.80\r\n", n)
		gbk := strings.Repeat("\xb1\xe0\xba\xc5,000386,\xc7\xe0\xba\xcc\xca\xe9\xb5\xea,9.80\r\n", n)
		size := "单行"
		if n > 1 {
			size = "整表"
		}
		for _, tc := range []struct {
			name, codec, raw string
			pre              int
		}{
			{"直接", "utf-8", text, 0},
			{"预读", "utf-8", text, 9},
			{"带标记", "utf-8", "\xef\xbb\xbf" + text, 4},
			{"中文", "gbk", gbk, 3},
		} {
			b.Run(size+"/"+tc.name, func(b *testing.B) {
				data := []byte(tc.raw)
				var got []byte
				for b.Loop() {
					r, e := charset.NewReader(bytes.NewReader(data[tc.pre:]), tc.codec, data[:tc.pre])
					if e != nil {
						b.Fatal(e)
					}
					got, e = io.ReadAll(r)
					if e != nil {
						b.Fatal(e)
					}
				}
				if string(got) != text {
					b.Fatal("读回原文失败")
				}
			})
		}
		b.Run(size+"/逐行", func(b *testing.B) {
			var count int
			for b.Loop() {
				in, e := charset.NewReader(strings.NewReader(text), "utf-8", nil)
				if e != nil {
					b.Fatal(e)
				}
				s := bufio.NewScanner(in)
				count = 0
				for s.Scan() {
					count++
				}
				if e = s.Err(); e != nil {
					b.Fatal(e)
				}
			}
			if count != n {
				b.Fatal("缺行", count)
			}
		})
		for _, tc := range []struct {
			name, in, out string
			f             func(string) string
		}{
			{"专用编码", text, gbk, encoding.E编码_utf8到gbk},
			{"专用解码", gbk, text, encoding.E编码_gbk到utf8},
			{"通用编码", text, gbk, func(s string) string { return encoding.E文本编码转换(s, "utf-8", "gbk") }},
			{"通用解码", gbk, text, func(s string) string { return encoding.E文本编码转换(s, "gbk", "utf-8") }},
		} {
			b.Run(size+"/"+tc.name, func(b *testing.B) {
				var got string
				for b.Loop() {
					got = tc.f(tc.in)
				}
				if got != tc.out {
					b.Fatal("转换有误")
				}
			})
		}
	}
}
