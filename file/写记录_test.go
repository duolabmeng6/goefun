package file_test

import (
	"bytes"
	"encoding/binary"
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/file"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test记录末字段失败 校验失败时，已经编码的全部字段都不能覆盖原文件。
func Test记录末字段失败(t *testing.T) {
	type 自定义 uint32
	bad := []any{nil, "错\x00误", (*string)(nil), 自定义(8), [1]自定义{3}, []any{[]int{1}}, time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)}
	if strconv.IntSize == 64 {
		lo, hi, u := int64(math.MinInt32)-1, int64(math.MaxInt32)+1, uint64(math.MaxUint32)+1
		bad = append(bad, int(lo), int(hi), uint(u))
	}
	对照文件(t, func(t *testing.T, h int) {
		before := []byte("保留头部和末尾")
		testcheck.Requiref(t, file.E写出字节集(h, before), "准备文件失败")
		for _, n := range []int{0, 31, 63, 64, 127, 128, 255, 256, 4097, 65537} {
			payload := bytes.Repeat([]byte{0x41}, n)
			for _, last := range bad {
				if !file.E移动读写位置(h, 3) || file.E写出数据(h, "前缀", payload, []uint16{1, 2}, last) || file.E取读写位置(h) != 3 ||
					!file.E移到文件首(h) || !bytes.Equal(file.E读入字节集(h, len(before)+1), before) {
					t.Fatalf("长度 %d，末字段 %T 使文件或位置改变", n, last)
				}
			}
		}
	})
}

// Fuzz写记录 核对不同长度的文本、字节集、数组与任意浮点位模式。写出后立即检查非零起点与原始字节。
func Fuzz写记录(f *testing.F) {
	for _, n := range []int{0, 1, 31, 32, 63, 64, 127, 128, 255, 256, 4097, 65537} {
		f.Add(strings.Repeat("a", n), []byte{0, 0xff, 0x1a}, uint64(1)<<63)
	}
	f.Add("甲\x00乙", []byte{0x81, 3}, uint64(0))
	f.Add("\xff指令", bytes.Repeat([]byte("记录"), 85), uint64(0x7ff800007fc00721))
	f.Fuzz(func(t *testing.T, s string, raw []byte, bits uint64) {
		if len(raw)+len(s) > 128<<10 {
			t.Skip()
		}
		h := file.E打开内存文件()
		testcheck.Requiref(t, h > 0, "打开失败")
		defer file.E关闭文件(h)
		testcheck.Requiref(t, file.E写出字节集(h, []byte{22}), "写入前缀失败")
		flags := bits&1 != 0
		v := []uint16{uint16(bits), uint16(bits >> 24)}
		xs := [2]int{int(int32(bits)), int(int32(bits >> 32))}
		ok := file.E写出数据(h, int8(-1), raw, v, flags, xs, math.Float32frombits(uint32(bits)), math.Float64frombits(bits), s)
		if strings.IndexByte(s, 0) >= 0 {
			testcheck.Requiref(t, !ok && file.E取读写位置(h) == 1 && file.E取文件长度(h) == 1, "非法文本部分写入")
			return
		}
		order := binary.LittleEndian
		want := append(order.AppendUint32([]byte{22, 255}, uint32(len(raw))), raw...)
		want = order.AppendUint16(want, v[0])
		want = order.AppendUint16(want, v[1])
		want = order.AppendUint32(want, uint32(bits&1))
		want = order.AppendUint64(want, bits)
		want = order.AppendUint32(want, uint32(bits))
		want = order.AppendUint64(want, bits)
		want = append(append(want, s...), 0)
		if !ok || file.E取读写位置(h) != len(want) || !file.E移到文件首(h) || !bytes.Equal(file.E读入字节集(h, len(want)+1), want) {
			t.Fatalf("写入后记录不符，文本长度 %d、字节集长度 %d、位模式 %016x", len(s), len(raw), bits)
		}
	})
}

// Test写记录扩容 预留上限和前瞻字段数只影响分配。原文、字节集和数值的边界不能因此改变。
func Test写记录扩容(t *testing.T) {
	for _, n := range []int{255, 256, 257, 1<<20 - 1, 1 << 20, 1<<20 + 1} {
		header := strings.Repeat("z", n)
		for _, count := range []int{3, 16, 17} {
			h := file.E打开内存文件()
			testcheck.Requiref(t, h > 0, "创建文件失败")
			fields := []any{header, []byte{0xf1}, []int16{-2}, true}
			for len(fields) < count+1 {
				fields = append(fields, uint8(11))
			}
			want := append([]byte(header), 0, 1, 0, 0, 0, 0xf1, 0xfe, 0xff, 1, 0, 0, 0)
			want = append(want, bytes.Repeat([]byte{11}, count-3)...)
			if !file.E写出数据(h, fields...) || file.E取读写位置(h) != len(want) || !file.E移到文件首(h) || !bytes.Equal(file.E读入字节集(h, len(want)+1), want) {
				t.Errorf("长度 %d 后续 %d 字段的内容或位置不一致", n, count)
			}
			file.E关闭文件(h)
		}
	}
}
