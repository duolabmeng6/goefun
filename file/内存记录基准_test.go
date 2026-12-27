package file_test

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/file"
)

// Benchmark内存记录 从相同的小端字节读取基本字段，区分初次写入、覆盖后的文件和读到末尾才发现的错误。
func Benchmark内存记录(b *testing.B) {
	order := binary.LittleEndian
	one := order.AppendUint32(nil, 0x892134AF)
	const note = "出库\x1a订单"
	raw := append([]byte{0x83}, one...)
	raw = append(append(raw, note...), 0)
	raw = order.AppendUint64(raw, math.Float64bits(0.125))
	raw = order.AppendUint32(raw, 0xffffffff)
	raw = order.AppendUint16(raw, 61441)
	day := order.AppendUint64(nil, math.Float64bits(25569.5))
	text := append(bytes.Repeat([]byte("中文\n"), 1024), 0)
	for _, form := range []string{"首次", "改写"} {
		b.Run(form, func(b *testing.B) {
			var single int32
			var id byte
			var msg string
			var num int
			var value float64
			var flag bool
			var end uint16
			var clock time.Time
			args := []any{&id, &num, &msg, &value, &flag, &end}
			for _, tc := range []struct {
				name  string
				raw   []byte
				dst   []any
				ok    bool
				check func() bool
			}{
				{"单个整数", one, []any{&single}, true, func() bool { return uint32(single) == order.Uint32(one) }},
				{"订单", raw, args, true, func() bool {
					return id == 0x83 && uint32(num) == order.Uint32(one) && msg == note && value == 0.125 && flag && end == 61441
				}},
				{"时间", day, []any{&clock}, true, func() bool { return clock == time.Unix(43200, 0).UTC() }},
				{"长文本", text, []any{&msg}, true, func() bool { return msg == string(text[:len(text)-1]) }},
				{"缺末字节", raw[:len(raw)-1], args, false, func() bool { return id == 0 && num == 0 && msg == "" && value == 0 && !flag && end == 0 }},
				{"缺终止符", text[:len(text)-1], []any{&msg}, false, func() bool { return msg == "" }},
			} {
				b.Run(tc.name, func(b *testing.B) {
					id, num, msg, value, flag, end = 0, 0, "", 0, false, 0
					h := file.E打开内存文件()
					if h <= 0 {
						b.Fatal("创建失败")
					}
					defer file.E关闭文件(h)
					if !file.E写出字节集(h, tc.raw) || form == "改写" && (!file.E移到文件首(h) || !file.E写出字节集(h, tc.raw[:1])) {
						b.Fatal("准备记录失败")
					}
					for b.Loop() {
						if !file.E移到文件首(h) || file.E读入数据(h, tc.dst...) != tc.ok {
							b.Fatal("读入返回值不符")
						}
					}
					pos := 0
					if tc.ok {
						pos = len(tc.raw)
					}
					if file.E取读写位置(h) != pos || !tc.check() {
						b.Fatal("结果或位置不符")
					}
				})
			}
		})
	}
}
