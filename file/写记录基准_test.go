package file_test

import (
	"bytes"
	"encoding/binary"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/file"
)

// Benchmark写记录 重复覆盖内存文件中的一条记录。准备数据和逐字节对照不计入循环。
func Benchmark写记录(b *testing.B) {
	order := binary.LittleEndian
	one := order.AppendUint32(nil, 0xfffffff9)
	const note = "订单编号"
	var raw []byte
	raw = append(raw, 0xac)
	raw = append(raw, one...)
	raw = append(append(raw, note...), 0)
	raw = order.AppendUint64(raw, math.Float64bits(0.125))
	raw = order.AppendUint32(raw, 1)
	raw = order.AppendUint16(raw, 60357)
	raw = order.AppendUint64(raw, math.Float64bits(25569.5))
	fields := []any{byte(0xac), -7, note, 0.125, true, uint16(60357), time.Unix(43200, 0)}
	group := []uint16{65535, 1, 60357}
	items := [3]uint16{65535, 1, 60357}
	encoded, err := binary.Append(nil, order, items)
	if err != nil {
		b.Fatal(err)
	}
	medium := strings.Repeat("字段 a\n", 25)
	txt := strings.Repeat("原始文本", 1024)
	for _, tc := range []struct {
		name string
		src  []any
		wire []byte
		fail bool
	}{
		{"整数", []any{-7}, one, false},
		{"订单", fields, raw, false},
		{"短文本", []any{note}, append([]byte(note), 0), false},
		{"中等文本", []any{medium}, append([]byte(medium), 0), false},
		{"长文本", []any{txt}, append([]byte(txt), 0), false},
		{"数组", []any{items}, encoded, false},
		{"数值切片", []any{group}, encoded, false},
		{"长字节集", []any{[]byte(txt)}, append(order.AppendUint32(nil, uint32(len(txt))), txt...), false},
		{"字节集", []any{[]byte(note)}, append(order.AppendUint32(nil, uint32(len(note))), note...), false},
		{"末尾失败", append(fields, "\x00"), raw, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			h := file.E打开内存文件()
			if h <= 0 {
				b.Fatal("创建文件失败")
			}
			defer file.E关闭文件(h)
			start := bytes.Repeat([]byte{0x82}, len(tc.wire))
			if !file.E写出字节集(h, start) {
				b.Fatal("准备输入失败")
			}
			for b.Loop() {
				if !file.E移到文件首(h) || file.E写出数据(h, tc.src...) == tc.fail {
					b.Fatal("写入结果不符")
				}
			}
			want := tc.wire
			pos := len(want)
			if tc.fail {
				want = start
				pos = 0
			}
			if file.E取读写位置(h) != pos || !file.E移到文件首(h) || !bytes.Equal(file.E读入字节集(h, len(want)+1), want) {
				b.Fatal("记录不符")
			}
		})
	}
}
