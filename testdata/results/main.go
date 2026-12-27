// 此客户端由维护脚本分别在两版模块的根目录中构建，只读写本次生成的数据。
package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v2/core"
)

var writer = bufio.NewWriter(os.Stdout)

// record 用 Go 字面量保留损坏字节、空值、整数宽度与切片内容。
func record(group string, values ...any) {
	if _, err := fmt.Fprintf(writer, "%s %#v\n", group, values); err != nil {
		panic(err)
	}
}

// traceText 记录截取、分割、查找、定长覆盖、变长替换和码点转换。
func traceText() {
	g := rand.New(rand.NewSource(20261227))
	pieces := []string{
		"", "a", "A", "k", "K", "ſ", "s", "$1", "[x]", "\x00", "\r\n", "甲乙",
		"🌱", "a\u0301", "�", "\xff", "\xc2", "\x80", "\xe2\x82", "\x80\x80", "\xed\xa0\x80",
	}
	for i := 0; i < 1500; i++ {
		var buf strings.Builder
		for n := g.Intn(56); n > 0; n-- {
			buf.WriteString(pieces[g.Intn(len(pieces))])
		}
		s := buf.String()
		sub := pieces[g.Intn(len(pieces))]
		rep := pieces[g.Intn(len(pieces))]
		offset := g.Intn(utf8.RuneCountInString(s)+5) - 2
		count := g.Intn(8) - 2
		record("文本",
			core.E取文本长度(s),
			core.E取文本左边(s, int64(count)),
			core.E取文本右边(s, int64(count)),
			core.E取文本中间(s, int64(offset), int64(count)),
			core.E文本删中间(s, int64(offset), int64(count)),
			core.E文本首字母改大写(s),
			core.E文本颠倒(s),
		)
		record("换行", core.E文本自动换行("  "+s+"  "+sub+" \r\n"+s+" "+rep+" ", offset, rep))
		record("删空", core.E删全部空(" \u3000"+s+"\t"+sub+"\u2002"+rep+"\n"))
		record("全半角", core.E到全角(s+" "+rep), core.E到半角("Ａ"+s+"　"+sub+"\uff00"))
		parts := core.E分割文本(s, sub)
		record("分割", parts, cap(parts))
		record("匹配",
			core.E寻找文本(s, sub, offset, i%2 == 0),
			core.E倒找文本(s, sub, offset, i%2 == 0),
			core.E子文本替换(s, sub, rep, offset, count, i%2 == 0),
			core.E文本替换(s, offset, count, rep),
		)
		percent := float64(-1)
		score := core.E文本相似文本(s, sub+rep, &percent)
		record("相似", score, math.Float64bits(percent))
	}
	for _, n := range []int{math.MinInt, -1, 0, 1, 127, 128, 129, 1023, 1024, 1025, 4095, 4096, 4097, 8192, 8193, 32768} {
		record("空格", core.E取空白文本(n), core.E取重复文本(n, " "), core.E取重复文本(n, "甲a"))
	}
	for _, sep := range []string{"::", "\r\n", "甲", "a", "aa", "aba", "\xff\x80"} {
		for _, n := range []int{127, 128, 1023, 1024, 1025, 4096} {
			s := sep + strings.Repeat("a"+sep, n) + sep
			parts := core.E分割文本(s, sep)
			record("分割", parts, cap(parts))
		}
	}
	// 起始两个字与后续内容不同，不会被识别为周期。每个尾部均独立对照。
	para := "正文" + strings.Repeat("细雨，春江。", 50000)
	for _, n := range []int{8190, 8193, 3<<18 - 3, 3 << 18, 3<<18 + 3} {
		for _, tail := range []string{"", "END", "🌱", "\xe0\xa0\x80", "\xed\xa0\x80", "\xff\xc2"} {
			v := para[:n] + tail
			record("三字节", core.E取文本长度(v), core.E寻找文本(v, "END", 1, false), core.E取文本中间(v, int64(n/3-4), 10), core.E取文本右边(v, 12))
		}
	}
	for _, unit := range pieces[1:] {
		s := strings.Repeat(unit, 8221/len(unit)+1) + "尾\xe2\x82"
		for _, k := range []int64{127, 128, 511, 512, 513, 2047, 2048, 2049, math.MaxInt64} {
			record("长文",
				core.E取文本长度(s),
				core.E取文本左边(s, k),
				core.E取文本右边(s, k),
				core.E取文本中间(s, 13, k),
				core.E文本删中间(s, k, 7),
				core.E文本替换(s, int(k), 2, "测\xff"),
				core.E文本颠倒(s),
			)
		}
	}
}

// traceRepairs 覆盖短块、跨块和整段损坏，逐字节保留公开操作的输出。
func traceRepairs() {
	src := rand.New(rand.NewSource(68))
	for _, n := range []int{31, 32, 61, 62, 63, 64, 65, 66, 67, 4099, 4102, 8194} {
		for _, span := range []int{1, 2, 4, 8, 32, 256} {
			data := []byte(strings.Repeat("a中文💡�", n/14+1)[:n])
			for i := 0; i < n; i += span {
				data[i+src.Intn(min(span, n-i))] = 0xff
			}
			s := "首" + string(data)
			record("分段修复", core.E文本颠倒(s), core.E文本首字母改大写(s), core.E文本删左边(s, 1), core.E文本替换(s, 2, 1, "\x80"))
		}
	}
}

// tracePeriods 检查重复段末尾的残缺字节、可能补齐的尾部，以及切口两侧的修改。
func tracePeriods() {
	for _, unit := range []string{"a\x80甲", "\x80\xc2", "x\xe2\x82", "末\xf0", "例\xff\ufffd", "e\u0301🦉", "\xfe\xff"} {
		prefix := strings.Repeat(unit, 16384/len(unit)+1)
		for _, tail := range []string{"", "尾", "\xac", "\x90\x80\x80", "\x80\x80"} {
			s := prefix + tail
			n := utf8.RuneCountInString(s)
			record("重复段", core.E取文本长度(s), core.E文本首字母改大写(s), core.E文本颠倒(s), core.E文本替换(s, n/2, 2, "\x80🌏"), core.E取文本右边(s, 17))
		}
	}
}

// traceReplacements 在重复片段前后插入不同内容，观察未命中、限次和大小写混排的完整输出。
func traceReplacements() {
	for _, tc := range []struct{ unit, old, next string }{
		{"条码、编码和号码", "取件码", "订单号"},
		{"订单和取件码", "取件码", "订单号"},
		{"aCtIvE/Active", "active", "$1test"},
		{"ababA", "ABA", "aab"},
		{"ab\xff", "ab\xff", "\xffBA"},
	} {
		block := strings.Repeat(tc.unit, 2048/len(tc.unit)+1)
		s := "不同" + tc.unit + block + "!" + block[:len(block)-1] + tc.old
		for _, n := range []int{1, 3, 31, 125, -1, math.MinInt} {
			for _, exact := range []bool{true, false} {
				record("批量替换", core.E子文本替换(s, tc.old, tc.next, 2, n, exact))
			}
		}
	}
}

// traceScalars 记录内置标量转文本、数值和整数，按位输出浮点结果。
func traceScalars() {
	g := rand.New(rand.NewSource(5752))
	for i := 0; i < 1024; i++ {
		x := g.Uint64()
		if i < 64 {
			x = uint64(1)<<i + 1
		}
		for _, v := range []any{
			int(x), int8(x), int16(x), int32(x), int64(x),
			uint(x), uint8(x), uint16(x), uint32(x), x, uintptr(x),
			math.Float32frombits(uint32(x)), math.Float64frombits(x), i%2 == 0, []byte(strconv.FormatUint(x, 10)),
		} {
			record("转换", core.E到文本(v), math.Float64bits(core.E到数值(v)), core.E到整数(v))
		}
	}
}

// traceRandomText 交错生成定长文本、姓氏和打乱后的码点，保留下一次随机数。
func traceRandomText() {
	for _, seed := range []int64{1, -37, 28753, math.MinInt64, math.MaxInt64} {
		core.E置随机数种子(seed)
		for _, n := range []int{-1, 0, 1, 2, 6, 16, 31, 32, 63, 64, 65, 127, 128, 129, 4096} {
			for kind := -1; kind <= 3; kind++ {
				s := strings.Repeat("x\xff甲🌱e\u0301", max(0, n/6))
				record("随机文本",
					core.E文本取随机字母(n, kind),
					core.E文本取随机字母和数字(n),
					core.E文本取随机数字(n),
					core.E文本取随机姓氏(),
					core.E文本随机文本(s),
					core.E取随机数(math.MinInt, math.MaxInt),
				)
			}
		}
		for range 1024 {
			record("姓氏", core.E文本取随机姓氏())
		}
	}
}

// traceArrays 核对抽样、原地打乱、移除，记录共享切片尾部、长度、容量和下一次取数。
func traceArrays() {
	for _, n := range []int{0, 1, 2, 3, 4, 8, 9, 16, 63, 64, 65, 127, 128, 129, 255, 256, 257, 511, 512, 1024, 4096, 65536, 131072} {
		counts := []int{-1, 0, 1, 4, 8, 9, 16, 32, 63, 64, 65, n / 2, n, n + 1}
		if n > 4096 {
			counts = []int{n / 2}
		}
		for _, k := range counts {
			core.E置随机数种子(83281 + int64(n+k))
			buf := make([]string, n+2)
			for i := range buf {
				if i%17 != 0 {
					buf[i] = strconv.Itoa(i % 457)
				}
			}
			a := core.NewStrArrayFrom(buf[1:n+1], k%2 == 0)
			draws := a.Rands(k)
			record("读取", draws, buf, core.E取随机数(math.MinInt, math.MaxInt))
			same := a.Shuffle() == a
			record("打乱", same, buf, core.E取随机数(math.MinInt, math.MaxInt))
			removed := a.PopRands(k)
			record("移除", removed, len(a.Array), cap(a.Array), buf, core.E取随机数(math.MinInt, math.MaxInt))
		}
	}
}

// traceRankBoundary 在块号位数变化的两侧记录每个原下标、共享切片尾部和下一次随机数。
// 每个下标都编码成等长的五位十六进制字符串，串联后仍能无歧义还原原顺序。
func traceRankBoundary() {
	input := make([]string, 131073)
	for i := range input {
		input[i] = fmt.Sprintf("%05x", i)
	}
	for _, n := range []int{4096, 4097, 8192, 8193, 32768, 32769, 65535, 65536, 65537, 131071, 131072, 131073} {
		for _, k := range []int{65, n - 1, n} {
			src := slices.Clone(input[:n])
			a := core.NewStrArrayFrom(src[:n:n], k%2 == 0)
			core.E置随机数种子(12345 + int64(n)*23 + int64(k))
			chosen := a.PopRands(k)
			record("移除分界", n, k, len(chosen), cap(chosen), len(a.Array), cap(a.Array),
				strings.Join(chosen, ""), strings.Join(src, ""), slices.Equal(a.Array, src[:n-k]), core.E取随机数(math.MinInt, math.MaxInt))
		}
	}
}

// traceBlockCounts 逐项记录块内前缀表的容量和抽取数量切换点两侧的可见结果。
func traceBlockCounts() {
	data := make([]string, 513*64)
	for i := range data {
		data[i] = fmt.Sprintf("%04x", i)
	}
	for _, blocks := range []int{5, 64, 382, 383, 512, 513} {
		n := blocks*64 - 17
		for _, k := range []int{16*blocks - 1, 16 * blocks, 16*blocks + 1} {
			src := slices.Clone(data[:n])
			a := core.NewStrArrayFrom(src[:n:n], k%2 == 0)
			core.E置随机数种子(65201 + int64(n+k))
			picked := a.PopRands(k)
			record("块内前缀", n, k, len(picked), cap(picked), strings.Join(picked, ""), len(a.Array), cap(a.Array), strings.Join(src, ""), slices.Equal(a.Array, src[:n-k]), core.E取随机数(math.MinInt, math.MaxInt))
		}
	}
}

// traceStringArray 同时保留列表的带引号文本、源切片与数组内容，逐字节核对转义。
func traceStringArray() {
	var all []string
	for i := range 256 {
		all = append(all, string([]byte{byte(i)}))
	}
	inputs := [][]string{nil, {}, all, {"", "订单 📦", "\x00\n\t\x7f", "\u2028\ufffd", "\xe2\x82", "\xff", "\u00a0", "\\\""}}
	for _, n := range []int{1, 7, 8, 9, 63, 64, 127, 128, 129, 4096} {
		x := strings.Repeat("A", n)
		inputs = append(inputs, []string{x + "\n", x + "\x80", strings.Repeat("中", n), strings.Repeat("\x01", n)})
	}
	for _, values := range inputs {
		for _, safe := range []bool{false, true} {
			data := slices.Clone(values)
			a := core.NewStrArrayFrom(data, safe)
			record("数组文本", safe, a.String(), a.Array, data)
		}
	}
}

// traceSumValues 区分每个字符串和字节集的整数转换，记录整批求和时本机整数的溢出行为。
func traceSumValues() {
	targets := []string{"0", "-0", "-1", "  +7", "-.99", "1.2_3e2", "0x1.ep1", "0x1p2", "1_000", "\ufffd", "\xff", "\u00a0\t42\u3000", "-9223372036854775808", "9223372036854775807", "9223372036854775808", "-9223372036854775809", "1e", "1e9999999999999999999", "NaN", "Inf"}
	for _, width := range []int{1, 8, 16, 17, 18, 19, 20, 21, 23, 31, 32, 33, 63, 128, 512, 10000} {
		digits := strings.Repeat("9", width)
		for _, x := range []string{digits, "-" + digits, "+" + digits, "." + digits, digits + "e-" + strconv.Itoa(width-1), " 1." + digits + "e5\t", digits + "x", "1" + strings.Repeat("0", width) + "e-" + strconv.Itoa(width)} {
			targets = append(targets, x)
		}
	}
	for i, x := range targets {
		v := core.E到整数(x)
		w := core.E到整数([]byte(x))
		a := core.NewStrArrayFrom([]string{x}, i%2 == 0)
		record("逐项转换", i, len(x), v, w, a.Sum())
	}
	for _, n := range []int{0, 1, 2, 13, 19, 20, len(targets)} {
		inputs := slices.Clone(targets[:n])
		a := core.NewStrArrayFrom(inputs, n%2 == 0)
		record("数组求和", n, a.Sum(), len(a.Array), cap(a.Array), slices.Equal(inputs, targets[:n]))
	}
}

// traceSparse 在两种下标表切换的两侧记录完整读取结果，并核对原数组及下一次随机值。
func traceSparse() {
	input := make([]string, 1<<19)
	for i := range input {
		input[i] = strconv.Itoa(i)
	}
	work := slices.Clone(input)
	for _, n := range []int{65*128 - 1, 65 * 128, 1 << 17, 1 << 18, 1<<18 + 1, 1 << 19} {
		a := core.NewStrArrayFrom(work[:n], n%2 == 0)
		for _, k := range []int{64, 65, n / 512, n / 128, n/128 + 1, n / 32, n/32 + 1} {
			core.E置随机数种子(-(9353*int64(n) + int64(k)))
			got := a.Rands(k)
			record("稀疏读取", n, k, got, cap(got), slices.Equal(a.Array, input[:n]), slices.Equal(work, input), core.E取随机数(math.MinInt, math.MaxInt))
		}
	}
}

// traceSlice 对照写入字节、完整与截断的读取结果、目标切片是否换存储及原切片的位模式。
func traceSlice[T any](src []T) {
	if _, byteSlice := any(src).([]byte); !byteSlice {
		traceGroups(src)
	}
	h := core.E打开内存文件()
	if h <= 0 {
		panic("无法打开内存文件")
	}
	ok := core.E写出数据(h, src)
	pos := core.E取读写位置(h)
	end := core.E取文件长度(h)
	core.E移到文件首(h)
	b := core.E读入字节集(h, end)
	core.E关闭文件(h)
	record("写入", fmt.Sprintf("%T", src), ok, pos, end, b)
	for size := range len(b) + 1 {
		h = core.E打开内存文件()
		if h <= 0 || !core.E写出字节集(h, b[:size]) || !core.E移到文件首(h) {
			panic("无法准备测试片段")
		}
		old := slices.Clone(src)
		slices.Reverse(old)
		dst := old
		got := core.E读入数据(h, &dst)
		same := len(dst) > 0 && &dst[0] == &old[0]
		record("读入", size, got, core.E取读写位置(h), dst == nil, cap(dst), same, wireBytes(dst), wireBytes(old))
		core.E关闭文件(h)
	}
	// 混合记录含未对齐的数值起点。末字段少一个字节时，已读切片也必须保持不变。
	h = core.E打开内存文件()
	if h <= 0 || !core.E写出数据(h, byte(0x23), src, uint16(0x3281)) || !core.E移到文件首(h) {
		panic("准备混合记录失败")
	}
	raw := core.E读入字节集(h, core.E取文件长度(h))
	core.E关闭文件(h)
	for _, size := range []int{1, len(raw) - 1, len(raw)} {
		h = core.E打开内存文件()
		if h <= 0 || !core.E写出字节集(h, raw[:size]) || !core.E移到文件首(h) {
			panic("准备混合记录前缀失败")
		}
		old := slices.Clone(src)
		slices.Reverse(old)
		dst := old
		head, tail := byte(7), uint16(9)
		ok := core.E读入数据(h, &head, &dst, &tail)
		same := len(dst) > 0 && &dst[0] == &old[0]
		record("混合数值", fmt.Sprintf("%T", src), size, raw, ok, head, tail, core.E取读写位置(h), dst == nil, cap(dst), same, wireBytes(dst), wireBytes(old))
		core.E关闭文件(h)
	}
}

// traceGroups 对照跨 64 KiB 边界的原文和改写文件，记录全部字节的相等性以及目标切片的存储变化。
func traceGroups[T any](sample []T) {
	var zero T
	chunk := (64 << 10) / binary.Size(zero)
	for _, n := range []int{chunk - 1, chunk, chunk + 1, chunk + 2, chunk + 3} {
		src := make([]T, n)
		for i := range src {
			src[i] = sample[i%len(sample)]
		}
		data := wireBytes(src)
		raw := append(append([]byte{0x7f}, data...), 1, 2)
		for _, edit := range []bool{false, true} {
			for _, count := range []int{len(raw) - 1, len(raw)} {
				h := core.E打开内存文件()
				if h <= 0 || !core.E写出字节集(h, raw[:count]) || !core.E移到文件首(h) || edit && (!core.E写出字节集(h, raw[:1]) || !core.E移到文件首(h)) {
					panic("无法准备数值分组")
				}
				old := make([]T, n+1)
				dst := old[:n]
				start, end := byte(9), uint16(9)
				ok := core.E读入数据(h, &start, &dst, &end)
				want := data
				if count < len(raw) {
					want = make([]byte, len(data))
				}
				record("数值分组", fmt.Sprintf("%T", src), n, edit, count, ok, start, end, core.E取读写位置(h),
					len(dst), cap(dst), len(dst) > 0 && &dst[0] == &old[0], slices.Equal(wireBytes(dst), want),
					slices.Equal(wireBytes(old), make([]byte, (n+1)*binary.Size(zero))))
				core.E关闭文件(h)
			}
		}
	}
}

// wireBytes 用标准库保留负零及 NaN 的有效载荷。
func wireBytes(v any) []byte {
	b, err := binary.Append(nil, binary.LittleEndian, v)
	if err != nil {
		panic(err)
	}
	return b
}

// traceBlobs 对照带长度前缀的短字节集，记录容量、尾部、原有切片与文件内容。
func traceBlobs() {
	for _, n := range []int{0, 1, 8, 31, 128, 240, 479, 480, 481, 482, 510, 511, 512, 513, 1024, 4096} {
		src := make([]byte, n)
		for i := range src {
			src[i] = byte(i*73 + 22)
		}
		wire := append(binary.LittleEndian.AppendUint32(nil, uint32(n)), src...)
		for _, edit := range []bool{false, true} {
			for _, count := range []int{len(wire) - 1, len(wire)} {
				h := core.E打开内存文件()
				if h <= 0 || !core.E写出字节集(h, wire[:count]) || !core.E移到文件首(h) || edit && (!core.E写出字节集(h, wire[:1]) || !core.E移到文件首(h)) {
					panic("无法准备字节集")
				}
				old := []byte{0x5e, 0x5f}
				dst := old
				ok := core.E读入数据(h, &dst)
				pos := core.E取读写位置(h)
				tail := dst[len(dst):cap(dst)]
				equal, zero := slices.Equal(src, dst), slices.Equal(tail, make([]byte, len(tail)))
				if ok {
					clear(dst[:cap(dst)])
				}
				intact := core.E移到文件首(h) && slices.Equal(wire[:count], core.E读入字节集(h, len(wire)))
				record("字节集记录", n, edit, count, ok, pos, dst == nil, len(dst), cap(dst), equal, zero, old, intact)
				core.E关闭文件(h)
			}
		}
	}
}

// traceFiles 遍历九类定宽切片和不同换行位置，磁盘数据仅使用本次生成的临时文件。
func traceFiles() {
	traceBlobs()
	traceSlice([]int8{-128, 0, 1, 127})
	traceSlice([]int16{math.MinInt16, -1, 0, math.MaxInt16})
	traceSlice([]uint16{0, 1, 0x1234, math.MaxUint16})
	traceSlice([]int32{math.MinInt32, -1, 1, math.MaxInt32})
	traceSlice([]uint32{0, 1, 0x12345678, math.MaxUint32})
	traceSlice([]int64{math.MinInt64, -1, 0, math.MaxInt64})
	traceSlice([]uint64{0, 1, 0x123456789abcdef0, math.MaxUint64})
	traceSlice([]float32{math.Float32frombits(1 << 31), math.Float32frombits(0x7fc04001), float32(math.Inf(-1)), 0.5})
	traceSlice([]float64{math.Copysign(0, -1), math.Float64frombits(0x7ff8000000000005), math.Inf(1), 0.75})
	traceSlice([]byte{0, 0, 1, 255})
	dir, err := os.MkdirTemp("", "goefun-file-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "lines")
	for _, n := range []int{0, 1, 63, 126, 127, 128, 129, 255, 256, 511, 512, 4095, 4096, 4097, 65535} {
		s := "\r\n单行\r\n" + strings.Repeat("x", n) + "\r\n\r甲\n乙\x00丙\x1a丁\r\n\xff末"
		if err := os.WriteFile(path, []byte(s), 0600); err != nil {
			panic(err)
		}
		record("整读", n, core.E读入文本(path))
		h := core.E打开文件(path, core.E读入)
		if h <= 0 {
			panic("无法打开临时文件")
		}
		for range 9 {
			line := core.E读入一行(h)
			record("逐行", n, line, core.E取读写位置(h), core.E是否在文件尾(h))
		}
		core.E关闭文件(h)
	}
	// 在同一个文件号上多次重写后续数据，读长提示不能替代重新读取。
	head := "首行\n"
	if err := os.WriteFile(path, []byte(head+strings.Repeat("旧行\n", 2000)), 0600); err != nil {
		panic(err)
	}
	h := core.E打开文件(path, core.E读入)
	if h == 0 {
		panic("打开临时文件失败")
	}
	defer core.E关闭文件(h)
	record("变化起点", core.E读入一行(h), core.E取读写位置(h))
	for _, n := range []int{0, 1, 126, 127, 128, 255, 514, 1031, 2065, 4094, 4095, 4096, 4097, 8192} {
		for _, sep := range []string{"\r\n", "\r", "\n"} {
			row := strings.Repeat("a", n)
			body := head + row + sep
			if err := os.WriteFile(path, []byte(body+strings.Repeat("尾行\n", 650)), 0600); err != nil {
				panic(err)
			}
			record("变化读行", n, sep, core.E读入一行(h), core.E取读写位置(h))
			head = body
		}
	}
	for _, s := range []string{"短", "短追加\r\n尾", "短追加\r\n尾行", ""} {
		if err := os.WriteFile(path, []byte(s), 0600); err != nil {
			panic(err)
		}
		record("截短追加", core.E读入一行(h), core.E取读写位置(h), core.E是否在文件尾(h))
	}
}

// traceMemory 在相同内容的只读原文与可编辑内存文件上检查两类标记和读后位置。
func traceMemory() {
	for _, n := range []int{0, 1, 511, 512, 1023, 1024, 1025, 2047, 2048, 2049, 3072, 4095, 4096, 4097, 5120, 8192, 9216} {
		for _, sep := range []string{"\r", "\r\n", "\n", "\x00", "\x1a"} {
			s := strings.Repeat("x", n) + sep + strings.Repeat("行", 1600) + "\r\n\x00"
			for _, bytesMode := range []bool{false, true} {
				h := core.E打开内存文件()
				var ok bool
				if bytesMode {
					ok = core.E写出字节集(h, []byte(s))
				} else {
					ok = core.E写出文本(h, s)
				}
				if !ok || !core.E移到文件首(h) {
					panic("无法准备内存文件")
				}
				line := core.E读入一行(h)
				after := core.E取读写位置(h)
				if !core.E移到文件首(h) {
					panic("无法复位")
				}
				text := core.E读入文本(h)
				record("内存", n, sep, bytesMode, line, after, text, core.E取读写位置(h))
				core.E关闭文件(h)
			}
		}
	}
}

// traceMemoryFields 保留每个目标的值、长度、容量和位置，覆盖校验失败与重复目标。
func traceMemoryFields() {
	for _, n := range []int{0, 1, 480, 481, 511, 512, 513, 4095, 4096, 4097, 16385} {
		data := []byte(strings.Repeat("a", n))
		raw := append([]byte{0xd2, 0xf1, 'a', 26, 0xff, 0}, binary.LittleEndian.AppendUint32(nil, uint32(n))...)
		raw = append(raw, data...)
		raw = binary.LittleEndian.AppendUint64(raw, math.Float64bits(25569.25))
		raw = append(raw, 1, 0, 2, 3, 4, 5, 6, 7, 8, 9)
		for _, edit := range []bool{false, true} {
			for _, limit := range []int{0, 2, 5, 9, 10 + n, 17 + n, len(raw) - 2, len(raw) - 1, len(raw)} {
				h := core.E打开内存文件()
				if h <= 0 || !core.E写出字节集(h, []byte{7}, raw[:limit]) || edit && (!core.E移到文件首(h) || !core.E写出字节集(h, []byte{8})) || !core.E移动读写位置(h, 1) {
					panic("无法准备混合内存记录")
				}
				x, s := byte(33), "原文"
				blob := []byte{1, 2}
				var date time.Time
				a := []int32{1, 2}
				ok := core.E读入数据(h, &x, &x, &s, &blob, &date, &a)
				record("内存记录", n, edit, limit, ok, core.E取读写位置(h), x, s, blob == nil, cap(blob), blob, date.UnixMicro(), a)
				core.E关闭文件(h)
			}
		}
	}
}

// traceWrites 在非零位置覆盖已有内容，比较成功、末字段非法和嵌套数组三种记录的完整字节。
func traceWrites() {
	for _, n := range []int{0, 1, 7, 31, 32, 63, 64, 127, 128, 253, 255, 256, 257, 511, 512, 1025, 4097, 16385} {
		data := []byte(strings.Repeat("a", n))
		fields := []any{int32(-7), data, []int16{-1, 32767}, true, "甲\x1a", time.Unix(43200, 0), math.Float64frombits(0x7ff8000000001234)}
		for i, calls := range [][]any{fields, append(fields, "\x00"), {[2][2]int16{{-1, 5}, {32, -42}}, data, string(data), byte(7)}, {[]any{[]int{1}}}} {
			h := core.E打开内存文件()
			if h <= 0 || !core.E写出文本(h, "abcdefghijklmnop") || !core.E移动读写位置(h, 3) {
				panic("无法准备写入记录")
			}
			ok := core.E写出数据(h, calls...)
			pos := core.E取读写位置(h)
			count := core.E取文件长度(h)
			if !core.E移到文件首(h) {
				panic("无法复位")
			}
			record("记录写入", n, i, ok, pos, count, core.E读入字节集(h, count+1))
			core.E关闭文件(h)
		}
	}
}

// main 执行所有固定输入并检查输出错误。
func main() {
	traceText()
	traceRepairs()
	tracePeriods()
	traceReplacements()
	traceScalars()
	traceRandomText()
	traceArrays()
	traceRankBoundary()
	traceBlockCounts()
	traceStringArray()
	traceSumValues()
	traceSparse()
	traceFiles()
	traceMemory()
	traceMemoryFields()
	traceWrites()
	if err := writer.Flush(); err != nil {
		panic(err)
	}
}
