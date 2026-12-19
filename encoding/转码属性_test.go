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
