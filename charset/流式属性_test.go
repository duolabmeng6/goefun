package charset

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"math/rand"
	"reflect"
	"regexp"
	"testing"
	unicode8 "unicode/utf8"

	"github.com/duolabmeng6/goefun/v2/internal/bom"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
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
		rules *prefixRules
		data  string
	}{
		{eucJP, "\xbf\xb7\xca\xb9"}, {shiftJIS, "\x90\x56\x95\xb7"},
		{iso2022JP, "\x1b$B\x3f\x37\x4a\x39\x1b(B"}, {eucKR, "\xbc\xbc\xbf\xf9"},
	} {
		d := detector{prefixRules: tc.rules}
		for n := 0; n < 40; n++ {
			for _, b := range []byte(tc.data) {
				if !d.scan([]byte{b}) {
					t.Fatalf("%s 拒绝 %x", d.name, tc.data)
				}
			}
			if score := d.Priority(); math.IsNaN(score) || math.IsInf(score, 0) {
				t.Errorf("%s 第 %d 次评分 %v", d.name, n+1, score)
				break
			}
		}
	}
}

// TestShiftJIS单字节 核对字典中每个字符都占两个字节，单字节字符隔断“新聞”字对。
func TestShiftJIS单字节(t *testing.T) {
	for key := range shiftJIS.index {
		if hi, lo := key>>16, key&0xffff; lo <= 0xff || hi != 0 && hi <= 0xff {
			t.Fatalf("字典项 %08x 含单字节字符，不能跳过查表", key)
		}
	}
	for _, b := range []byte{0, 'A', 0x7f, 0xa1, 0xdf} {
		data := []byte{0x90, 0x56, b, 0x95, 0xb7}
		if got := check(data, []*prefixRules{shiftJIS}, nil); len(got) != 1 || got[0].score != 0 {
			t.Errorf("%x 应被接受且得 0 分，实际 %v", data, got)
		}
	}
}

// 样本得分 逐字节计算候选的分数，用负无穷表示拒绝样本。
func 样本得分(r *prefixRules, data []byte) float64 {
	d := detector{prefixRules: r}
	for _, b := range data {
		if !d.scan([]byte{b}) {
			return math.Inf(-1)
		}
	}
	return d.Priority()
}

// 核对候选 按标记、分组和得分核实首选，检查输入与结果顺序是否稳定，返回候选集合。
func 核对候选(t *testing.T, data []byte) map[string]bool {
	t.Helper()
	copyData := bytes.Clone(data)
	name := Mostlike(data)
	want := bom.Detect(copyData).Name
	for _, group := range [][]*prefixRules{primary[:], fallback[:]} {
		if want != "" {
			break
		}
		best := math.Inf(-1)
		for _, r := range group {
			if score := 样本得分(r, copyData); score > best {
				want, best = r.name, score
			}
		}
	}
	if name != want {
		t.Fatalf("%x 的首选为 %q，逐字节评分应选 %q", copyData, name, want)
	}
	if got := MostlikeString(string(copyData)); got != want {
		t.Fatalf("字符串 %x 的首选为 %q，逐字节评分应选 %q", copyData, got, want)
	}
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
	return seen
}

// Test中文候选排序 验证同一段文字用 HZ 和 GBK 编码后得分相同，且分组可使 Mostlike 与 Possible 的首项不同。
func Test中文候选排序(t *testing.T) {
	// “的的的一在人了有中是年和大不工上地市要出行作”的 HZ 字节全是 ASCII，也是合法的 UTF-8。
	hz := []byte("~{5D5D5DR;TZHKAKSPVPJGDj:M4s2;9$IO5XJPR*3vPPWw~}")
	gb := bytes.Clone(hz[2 : len(hz)-2])
	for i := range gb {
		gb[i] |= 0x80
	}
	for _, data := range [][]byte{bytes.Repeat(hz, 2), bytes.Repeat(gb, 2), append([]byte("ABC"), hz...)} {
		for i := range data {
			核对候选(t, data[:i+1])
		}
	}
	want := 样本得分(gbk, gb)
	for _, n := range []int{1, 2} {
		h, g := bytes.Repeat(hz, n), bytes.Repeat(gb, n)
		if hs, gs := 样本得分(hzgb2312, h), 样本得分(gbk, g); hs != want || gs != want || want <= 0 {
			t.Fatalf("重复 %d 次，HZ 得分 %g，GBK 得分 %g，期望正分 %g", n, hs, gs, want)
		}
		if got, names := Mostlike(h), Possible(h); got != "hz-gb2312" || len(names) < 2 || names[0] != got || names[1] != "utf-8" {
			t.Fatalf("%q 首选 %s，候选 %q，期望 HZ 排在 UTF-8 之前", h, got, names)
		}
		if got, names := Mostlike(g), Possible(g); got != "utf-16be" || len(names) < 2 || names[0] != "gbk" || names[1] != got {
			t.Fatalf("%x 首选 %s，候选 %q，期望首选 UTF-16BE，GBK 分数更高", g, got, names)
		}
	}
}

// Test传统编码前缀 穷举各前缀的下一字节，核对 Possible 是否保留对应编码。
func Test传统编码前缀(t *testing.T) {
	const ascii, euc = `\x00-\x7f`, `\xa1-\xfe`
	const gbLead, gbTail = `\x81-\xfe`, `@-~\x80-\xfe`
	for name, prefixes := range map[string]map[string]string{
		"gbk":       {"": ascii + gbLead, "\xb5": gbTail},
		"big5":      {"": ascii + `\xa1-\xf9`, "\xaa": "@-~" + euc},
		"gb18030":   {"": ascii + gbLead, "\x81": "0-9" + gbTail, "\x81\x30": gbLead, "\x81\x30\x81": "0-9"},
		"euc-kr":    {"": ascii + euc, "\xc0": euc},
		"euc-jp":    {"": ascii + `\x8e\x8f` + euc, "\x8e": `\xa1-\xde`, "\xa4": euc, "\x8f": euc, "\x8f\xa1": euc},
		"shift-jis": {"": ascii + `\x81-\x9f\xa1-\xef`, "\x82": `@-~\x80-\xfc`},
		"iso-2022-jp": {
			"": ascii + `\xa1-\xdf`, "\x1b": `\x1b($`, "\x1b\x1b": `\x1b($`, "\x1b(": "BJ", "\x1b$": "@B",
			"\x1b(J": `\x1b!-~`, "\x1b$B": `\x1b!-~`, "\x1b(J!": "!-~", "\x1b$B$": "!-~",
		},
		"hz-gb2312": {"": ascii, "~": "~{", "~{": "!-w~", "~{~": "}", "~{5": "!-~"},
	} {
		for prefix, class := range prefixes {
			allowed := regexp.MustCompile("[" + class + "]")
			for b := 0; b < 256; b++ {
				data := append([]byte(prefix), byte(b))
				want := allowed.MatchString(string(rune(b)))
				if got := 核对候选(t, data)[name]; got != want {
					t.Fatalf("%x 的候选是否包含 %s，得到 %t，期望 %t", data, name, got, want)
				}
			}
		}
	}
}

// Test编码选择属性 复查空样本的同分顺序、最低优先级候选、所有单字节和不同长度的随机输入。
func Test编码选择属性(t *testing.T) {
	want := []string{"utf-8", "utf-16be", "utf-16le", "utf-32be", "utf-32le", "hz-gb2312", "gbk", "big5", "euc-kr", "euc-jp", "shift-jis", "iso-2022-jp", "gb18030"}
	if got := Possible(nil); !reflect.DeepEqual(got, want) {
		t.Fatalf("空样本候选 %q，期望 %q", got, want)
	}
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
	f.Add(bytes.Repeat([]byte("中文🌱"), 32))
	f.Add([]byte("~{5DR;TZHKAKSPVPJG~}"))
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
	tables := map[*prefixRules][4][]edge{
		utf8Rules: {{{0, 0x7f, 0}, {0xc0, 0xdf, 1}, {0xe0, 0xef, 2}, {0xf0, 0xf7, 3}}, utf8Tail(0), utf8Tail(1), utf8Tail(2)},
		utf16BE:   {high(1), {{0, 255, 0}}, {{0, 255, 3}}, {{0xdc, 0xdf, 1}}},
		utf16LE:   {{{0, 255, 1}}, high(0), {{0, 255, 3}}, {{0xdc, 0xdf, 0}}},
		utf32BE:   {{{0, 0, 1}}, {{0, 0x1f, 2}}, {{0, 255, 3}}, {{0, 255, 0}}},
		utf32LE:   {{{0, 255, 1}}, {{0, 255, 2}}, {{0, 0x1f, 3}}, {{0, 0, 0}}},
	}
	for rules, table := range tables {
		for state, edges := range table {
			for b := 0; b < 256; b++ {
				want := -1
				for _, e := range edges {
					if b >= e.lo && b <= e.hi {
						want = e.next
					}
				}
				d := detector{prefixRules: rules, state: byte(state)}
				if ok := d.scan([]byte{byte(b)}); ok != (want >= 0) || ok && int(d.state) != want {
					t.Fatalf("%s 状态 %d 输入 %02x，接受 %t，转入 %d，期望 %d", rules.name, state, b, ok, d.state, want)
				}
				if score := d.Priority(); score != 0 {
					t.Fatalf("%s 状态 %d 输入 %02x 得分 %g，期望 0", rules.name, state, b, score)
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
	for _, m := range bom.Marks {
		if got := bom.Detect([]byte(m.Prefix)).Name; got != m.Name {
			t.Errorf("%q 对应 %s", m.Key, got)
		}
		var b bytes.Buffer
		w, e := NeWriter(&b, m.Key, true)
		if _, ok := Codec[m.Key]; !ok {
			testcheck.Requiref(t, e == ErrUnknown && b.Len() == 0, "未知编码 %s 提前写入", m.Key)
			continue
		}
		if e != nil || b.String() != m.Prefix {
			t.Fatalf("%s 标记 %x 错误 %v", m.Key, b.Bytes(), e)
		}
		if _, e = io.WriteString(w, "甲乙A"); e != nil {
			t.Fatal(e)
		}
		if e = w.(io.Closer).Close(); e != nil {
			t.Fatal(e)
		}
		data := b.Bytes()
		for cut := len(m.Prefix); cut <= len(data); cut++ {
			r, e := NewReader(bytes.NewReader(data[cut:]), m.Key, data[:cut])
			if e != nil {
				t.Fatal(e)
			}
			v, e := io.ReadAll(r)
			testcheck.Requiref(t, e == nil && string(v) == "甲乙A", "%s 位置 %d 回读 %q 错误 %v", m.Key, cut, v, e)
		}
		for n := 0; n < len(m.Prefix); n++ {
			for _, cause := range []error{nil, io.ErrClosedPipe} {
				want := cause
				if cause == nil {
					want = io.ErrShortWrite
				}
				if w, e := NeWriter(截短写入{n, cause}, m.Key, true); w != nil || e != want {
					t.Errorf("%s 写 %d 得到 %v", m.Key, n, e)
				}
			}
		}
	}
}
