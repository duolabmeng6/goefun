package encoding_test

import (
	"io"
	"math/rand"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/duolabmeng6/goefun/v2/charset"
	"github.com/duolabmeng6/goefun/v2/encoding"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestGBK往返属性 以已知可表示字符的独立字节表为准，检查通用转码与专用双向转换。
func TestGBK往返属性(t *testing.T) {
	const alphabet = "中文国你好世界。， A0\n"
	codes := []string{"\xd6\xd0", "\xce\xc4", "\xb9\xfa", "\xc4\xe3", "\xba\xc3", "\xca\xc0", "\xbd\xe7", "\xa1\xa3", "\xa3\xac", " ", "A", "0", "\n"}
	letters := []rune(alphabet)
	r := rand.New(rand.NewSource(124))
	for n := 0; n < 400; n++ {
		var utf, gbk []byte
		for i := 0; i < n%64; i++ {
			ix := r.Intn(len(letters))
			utf = append(utf, string(letters[ix])...)
			gbk = append(gbk, codes[ix]...)
		}
		s, w := string(utf), string(gbk)
		if encoding.E文本编码转换(s, "UTF-8", "GBK") != w || encoding.E编码_utf8到gbk(s) != w ||
			encoding.E文本编码转换(w, "gbk", "utf-8") != s || encoding.E编码_gbk到utf8(w) != s {
			t.Fatalf("%q 与 %x 转码不一致", s, w)
		}
	}
}

// Test转码回退属性 覆盖所有单字节、截断序列与不可表示的有效文本，核对原始字节不变。
func Test转码回退属性(t *testing.T) {
	for i := 0; i < 256; i++ {
		for _, raw := range [][]byte{{byte(i)}, {byte(i), 0, 0xff, 'A', 0xe4, 0xb8}} {
			for _, codes := range [][2]string{
				{"utf-8", "UTF-8"}, {"GBK", "gbk"}, {"unknown", "utf-8"}, {"utf-8", "unknown"}, {"gbk", ""}, {"", ""},
			} {
				want := string(raw)
				for _, input := range []any{raw, want} {
					if got := encoding.E文本编码转换(input, codes[0], codes[1]); got != want || string(raw) != want {
						t.Fatalf("%q 到 %q，输入 %x，得到 %x，原切片 %x", codes[0], codes[1], want, got, raw)
					}
				}
			}
		}
		s := "中文" + string(rune(0x1f600+i)) + "A"
		if got := encoding.E文本编码转换(s, "utf-8", "gbk"); got != s {
			t.Fatalf("转换失败时得到 %q，期望 %q", got, s)
		}
	}
}

// Test检测后读取 对每种标记逐字节移动预读边界，用两条公开路径恢复同一行商品资料。
func Test检测后读取(t *testing.T) {
	for _, tc := range []struct{ name, header, line string }{
		{"utf8", "\xef\xbb\xbf", "A中"},
		{"utf16-le", "\xff\xfe", "A\x00\x2d\x4e"},
		{"utf16-be", "\xfe\xff", "\x00A\x4e\x2d"},
		{"utf32-le", "\xff\xfe\x00\x00", "A\x00\x00\x00\x2d\x4e\x00\x00"},
		{"utf32-be", "\x00\x00\xfe\xff", "\x00\x00\x00A\x00\x00\x4e\x2d"},
		{"gb18030", "\x84\x31\x95\x33", "A\xd6\xd0"},
	} {
		s := tc.header + tc.line
		for cut := len(tc.header); cut <= len(s); cut++ {
			data := []byte(s[:cut])
			label := charset.Mostlike(data)
			r, err := charset.NewReader(iotest.OneByteReader(strings.NewReader(s[cut:])), label, data)
			if label != tc.name || err != nil {
				t.Fatalf("%s 预读 %d 识别为 %q，错误 %v", tc.name, cut, label, err)
			}
			if got, err := io.ReadAll(r); err != nil || string(got) != "A中" || string(data) != s[:cut] {
				t.Fatalf("%s 预读 %d 得到 %q，错误 %v", label, cut, got, err)
			}
		}
		for _, name := range []string{"", tc.name} {
			testcheck.RequireEqualf(t, encoding.E文本编码转换(s, name, "utf-8"), "A中", "来源 %q 文件 %s", name, tc.name)
			testcheck.RequireEqualf(t, encoding.E文本编码转换(s, name, "gbk"), "A\xd6\xd0", "来源 %q 文件 %s 转为 GBK", name, tc.name)
		}
		if encoding.E文本编码转换(s, tc.name, "未知") != s || encoding.E文本编码转换(s, tc.name, tc.name) != s {
			t.Fatalf("%s 回退丢失标记", tc.name)
		}
	}
}

// Test整表转码 检查跨页汉字和长表结尾的失败，错误时应丢弃已经写入的半份结果。
func Test整表转码(t *testing.T) {
	for _, n := range []int{4093, 4094, 4095, 4096, 4097, 8191} {
		prefix := strings.Repeat("A", n)
		s, gbk := prefix+"中文", prefix+"\xd6\xd0\xce\xc4"
		if encoding.E编码_utf8到gbk(s) != gbk || encoding.E编码_gbk到utf8(gbk) != s || encoding.E文本编码转换(gbk, "gbk", "utf-8") != s {
			t.Fatalf("位置 %d 转码失败", n)
		}
		raw := "\ufeff" + s + "😀"
		if encoding.E文本编码转换(raw, "", "gbk") != raw || encoding.E编码_utf8到gbk(s+"😀") != "" {
			t.Fatalf("位置 %d 出错后返回部分结果", n)
		}
	}
}
