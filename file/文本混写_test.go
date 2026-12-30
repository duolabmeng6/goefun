package file_test

import (
	"encoding/binary"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/file"
)

// Test写入混合文本 检查各数字的默认格式、未知类型跳过、时区和分行规则。
func Test写入混合文本(t *testing.T) {
	type 订单 int
	moment := time.Date(2030, 12, 31, 23, 14, 19, 123456789, time.FixedZone("CST", 28800))
	items := []any{int8(-128), int16(-32768), int32(-1), int64(math.MinInt64), -9, uint8(255), uint16(65535), uint32(math.MaxUint32), uint64(math.MaxUint64), uint(0), math.Copysign(0, -1), float32(1.23), math.SmallestNonzeroFloat64, math.Inf(1), math.NaN()}
	var expected []string
	for _, x := range items {
		expected = append(expected, fmt.Sprint(x))
	}
	items = append(items, nil, []byte("略"), 订单(1), uintptr(7), moment, "", true, false, "0386")
	expected = append(expected, "2030-12-31 23:14:19", "", "真", "假", "0386")
	for _, tc := range []struct {
		write  func(int, ...any) bool
		sep    string
		insert bool
	}{
		{file.E写出文本, "", false}, {file.E插入文本, "", true},
		{file.E写文本行, "\r\n", false}, {file.E插入文本行, "\r\n", true},
	} {
		h := file.E打开内存文件()
		defer file.E关闭文件(h)
		if !file.E写出文本(h, "ab") || !file.E移动读写位置(h, 1) || tc.write(h, 订单(5)) || !tc.write(h, items...) {
			t.Fatal("参数转换结果错误")
		}
		want := "a" + strings.Join(expected, tc.sep) + tc.sep
		pos := len(want)
		if tc.insert {
			want += "b"
			pos = 1
		}
		if file.E取读写位置(h) != pos || !file.E移到文件首(h) || string(file.E读入字节集(h, len(want)+1)) != want {
			t.Fatalf("写入或位置不符，期望 %q，位置 %d", want, pos)
		}
	}
}

// Benchmark写入票据 对照初写内存文件、重复覆盖和磁盘写入，计时结束后读取原始字节。
func Benchmark写入票据(b *testing.B) {
	at := time.Date(2026, 12, 30, 11, 18, 55, 0, time.UTC)
	order := []any{"订单", 386, true, 25.6, at}
	long := strings.Repeat("待取件 0386\n", 4096)
	prefix := binary.LittleEndian.AppendUint32(nil, uint32(len(long)))
	for _, tc := range []struct {
		name   string
		write  func(int, ...any) bool
		fields []any
		want   string
	}{
		{"取件码", file.E写出文本, []any{"0386"}, "0386"},
		{"订单", file.E写出文本, order, "订单386真25.62026-12-30 11:18:55"},
		{"订单行", file.E写文本行, order, "订单\r\n386\r\n真\r\n25.6\r\n2026-12-30 11:18:55\r\n"},
		{"长文本", file.E写出文本, []any{long}, long},
		{"长行", file.E写文本行, []any{long}, long + "\r\n"},
		{"文本记录", file.E写出数据, []any{long}, long + "\x00"},
		{"字节记录", file.E写出数据, []any{[]byte(long)}, string(prefix) + long},
	} {
		for _, mode := range []string{"内存覆盖", "内存首次", "磁盘覆盖"} {
			b.Run(mode+"/"+tc.name, func(b *testing.B) {
				h := 0
				if mode == "磁盘覆盖" {
					h = file.E打开文件(filepath.Join(b.TempDir(), "票据"), file.E改读)
				} else {
					h = file.E打开内存文件()
				}
				defer func() { file.E关闭文件(h) }()
				for b.Loop() {
					if mode == "内存首次" {
						file.E关闭文件(h)
						h = file.E打开内存文件()
					} else if !file.E移到文件首(h) {
						b.Fatal("定位失败")
					}
					if !tc.write(h, tc.fields...) {
						b.Fatal("写入失败")
					}
				}
				if !file.E移到文件首(h) || string(file.E读入字节集(h, len(tc.want)+1)) != tc.want {
					b.Fatal("输出与预期不符")
				}
			})
		}
	}
}
