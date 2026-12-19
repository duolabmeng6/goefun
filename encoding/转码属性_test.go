package encoding_test

import (
	"math/rand"
	"testing"

	"github.com/duolabmeng6/goefun/v3/encoding"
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
