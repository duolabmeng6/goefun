package charset

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"math/rand"
	"reflect"
	"testing"
	unicode8 "unicode/utf8"

	"golang.org/x/text/transform"
)

// TestUTF32分块属性 用独立的码点序列校验每一个拆分位置，包括字符内部、连续转换和空片段。
func TestUTF32分块属性(t *testing.T) {
	for _, tc := range []struct {
		name     string
		order    binary.AppendByteOrder
		enc, dec transform.Transformer
	}{
		{"BE", binary.BigEndian, UTF32BE.NewEncoder(), UTF32BE.NewDecoder()},
		{"LE", binary.LittleEndian, UTF32LE.NewEncoder(), UTF32LE.NewDecoder()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, input := range []string{"AB", "", "中😀文", "\x00\u007f\u0080\u07ff\u0800\ud7ff\ue000\ufffd\U0010ffff", "\ufeffab", "\xff\xe4\xb8"} {
				var encoded []byte
				for _, r := range input {
					encoded = tc.order.AppendUint32(encoded, uint32(r))
				}
				for _, op := range []struct {
					tr        transform.Transformer
					src, want []byte
				}{{tc.enc, []byte(input), encoded}, {tc.dec, encoded, []byte(string([]rune(input)))}} {
					for i := 0; i <= len(op.src); i++ {
						op.tr.Reset()
						dst := make([]byte, 2*len(op.want)+16)
						n, m, e := op.tr.Transform(dst, op.src[:i], false)
						if (e != nil && e != transform.ErrShortSrc) || m > i || n > len(op.want) {
							t.Fatalf("首段 %x 读 %d 写 %d，%v", op.src[:i], m, n, e)
						}
						k, l, e := op.tr.Transform(dst[n:], op.src[m:], true)
						if e != nil || m+l != len(op.src) || !bytes.Equal(dst[:n+k], op.want) {
							t.Fatalf("输入 %x 在 %d 拆分，得到 %x，期望 %x，错误 %v", op.src, i, dst[:n+k], op.want, e)
						}
					}
				}
			}
			for i := 1; i < 4; i++ {
				got, _, err := transform.Bytes(tc.dec, make([]byte, i))
				if err != nil || !bytes.Equal(got, bytes.Repeat([]byte(string(unicode8.RuneError)), i)) {
					t.Errorf("残余 %d 字节解码为 %x，错误 %v", i, got, err)
				}
			}
		})
	}
}

// Test候选得分属性 仅包含高频字对而无高频单字时，四种检测器也必须给出有限的分数。
func Test候选得分属性(t *testing.T) {
	for _, tc := range []struct {
		d    detect
		data string
	}{
		{&eucJP{}, "\xbf\xb7\xca\xb9"}, {&shiftJIS{}, "\x90\x56\x95\xb7"},
		{&iso2022JP{}, "\x1b$B\x3f\x37\x4a\x39\x1b(B"}, {&eucKR{}, "\xbc\xbc\xbf\xf9"},
	} {
		for n := 0; n < 40; n++ {
			for _, b := range []byte(tc.data) {
				if !tc.d.Feed(b) {
					t.Fatalf("%s 拒绝 %x", tc.d, tc.data)
				}
			}
			if score := tc.d.Priority(); math.IsNaN(score) || math.IsInf(score, 0) {
				t.Errorf("%s 第 %d 次评分 %v", tc.d, n+1, score)
				break
			}
		}
	}
}

// 核对候选 验证推测必定来自候选集合，且两种查询保持输入和候选顺序不变。
func 核对候选(t *testing.T, data []byte) {
	t.Helper()
	copyData := bytes.Clone(data)
	name := Mostlike(data)
	names := Possible(data)
	if !bytes.Equal(copyData, data) || !reflect.DeepEqual(names, Possible(copyData)) {
		t.Fatalf("输入或查询顺序变化 %x", data)
	}
	seen := map[string]bool{}
	for _, n := range names {
		if seen[n] || n == "" {
			t.Fatalf("候选重复或空白 %q", names)
		}
		seen[n] = true
	}
	if len(names) == 0 && name != "" || len(names) > 0 && !seen[name] {
		t.Fatalf("%x 的结果 %q 不在 %q 中", data, name, names)
	}
}

// Test编码选择属性 复查最低优先级候选、所有单字节和不同长度的随机输入。
func Test编码选择属性(t *testing.T) {
	核对候选(t, []byte{0xdc, 0x30, 0x81, 0x30, 0, 0xdc, 0x40})
	r := rand.New(rand.NewSource(92))
	for i := 0; i < 256; i++ {
		核对候选(t, []byte{byte(i)})
		b := make([]byte, i)
		r.Read(b)
		核对候选(t, b)
	}
}

// Fuzz候选编码 以曾触发最低分下标错误的序列及字节顺序标记为种子。
func Fuzz候选编码(f *testing.F) {
	for _, s := range []string{"", "\xdc\x30\x81\x30\x00\xdc\x40", "\xff\xfe\x00\x00", "\xbf\xb7\xca\xb9", "示例"} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 8192 {
			t.Skip()
		}
		核对候选(t, b)
	})
}

// Test前缀状态穷举 对照原有各字节区间，穷举五种编码的四个状态和 256 个输入。
// 每一行描述一个状态，未列出的输入必须被拒绝。
func Test前缀状态穷举(t *testing.T) {
	type edge struct{ lo, hi, next int }
	utf8Tail := func(next int) []edge { return []edge{{0x80, 0xbf, next}} }
	high := func(next int) []edge { return []edge{{0, 0xd7, next}, {0xd8, 0xdb, 2}, {0xe0, 0xff, next}} }
	tables := map[string][4][]edge{
		"utf-8":    {{{0, 0x7f, 0}, {0xc0, 0xdf, 1}, {0xe0, 0xef, 2}, {0xf0, 0xf7, 3}}, utf8Tail(0), utf8Tail(1), utf8Tail(2)},
		"utf-16be": {high(1), {{0, 255, 0}}, {{0, 255, 3}}, {{0xdc, 0xdf, 1}}},
		"utf-16le": {{{0, 255, 1}}, high(0), {{0, 255, 3}}, {{0xdc, 0xdf, 0}}},
		"utf-32be": {{{0, 0, 1}}, {{0, 0x1f, 2}}, {{0, 255, 3}}, {{0, 255, 0}}},
		"utf-32le": {{{0, 255, 1}}, {{0, 255, 2}}, {{0, 0x1f, 3}}, {{0, 0, 0}}},
	}
	for name, table := range tables {
		for state, edges := range table {
			for b := 0; b < 256; b++ {
				want := -1
				for _, e := range edges {
					if b >= e.lo && b <= e.hi {
						want = e.next
					}
				}
				d := unicodePrefix{name, byte(state)}
				if ok := d.Feed(byte(b)); ok != (want >= 0) || ok && int(d.step) != want {
					t.Fatalf("%s 状态 %d 输入 %02x，接受 %t，转入 %d，期望 %d", name, state, b, ok, d.step, want)
				}
			}
		}
	}
}

// 截短写入 用可控的写入长度和错误验证标记写入的失败路径。
type 截短写入 struct {
	n   int
	err error
}

// Write 只向调用者报告预设的写入结果，不实际存储数据。
func (w 截短写入) Write([]byte) (int, error) { return w.n, w.err }

// Test编码标记属性 核对标记的完整性、最长前缀、流式回读和底层错误。
func Test编码标记属性(t *testing.T) {
	for _, m := range marks {
		if got := checkbom([]byte(m.prefix)); got != m.name {
			t.Errorf("%q 对应 %s", m.key, got)
		}
		var b bytes.Buffer
		w, e := NeWriter(&b, m.key, true)
		if _, ok := Codec[m.key]; !ok {
			if e != ErrUnknown || b.Len() != 0 {
				t.Fatalf("未知编码 %s 提前写入", m.key)
			}
			continue
		}
		if e != nil || b.String() != m.prefix {
			t.Fatalf("%s 标记 %x 错误 %v", m.key, b.Bytes(), e)
		}
		if _, e = io.WriteString(w, "甲乙A"); e != nil {
			t.Fatal(e)
		}
		if e = w.(io.Closer).Close(); e != nil {
			t.Fatal(e)
		}
		data := b.Bytes()
		for cut := len(m.prefix); cut <= len(data); cut++ {
			r, e := NewReader(bytes.NewReader(data[cut:]), m.key, data[:cut])
			if e != nil {
				t.Fatal(e)
			}
			v, e := io.ReadAll(r)
			if e != nil || string(v) != "甲乙A" {
				t.Fatalf("%s 位置 %d 回读 %q 错误 %v", m.key, cut, v, e)
			}
		}
		for n := 0; n < len(m.prefix); n++ {
			for _, cause := range []error{nil, io.ErrClosedPipe} {
				want := cause
				if cause == nil {
					want = io.ErrShortWrite
				}
				if w, e := NeWriter(截短写入{n, cause}, m.key, true); w != nil || e != want {
					t.Errorf("%s 写 %d 得到 %v", m.key, n, e)
				}
			}
		}
	}
}
