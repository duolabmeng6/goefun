package charset

import (
	"bytes"
	"math"
	"testing"

	"golang.org/x/text/transform"
)

// Test文字样本 逐字节验证各检测器接收本编码样本，且产生可排序的分数。
func Test文字样本(t *testing.T) {
	for _, tc := range []struct {
		name, sample string
		d            detect
	}{
		{"utf-8", "文", &unicodePrefix{name: "utf-8"}}, {"utf-16be", "\x4e\x2d", &unicodePrefix{name: "utf-16be"}}, {"utf-16le", "\x2d\x4e", &unicodePrefix{name: "utf-16le"}},
		{"utf-32be", "\x00\x00\x4e\x2d", &unicodePrefix{name: "utf-32be"}}, {"utf-32le", "\x2d\x4e\x00\x00", &unicodePrefix{name: "utf-32le"}},
		{"gbk", "\xb5\xc4", &gbk{}}, {"big5", "\xaa\xba", &big5{}}, {"gb18030", "\x81\x30\x81\x30", &gb18030{}},
		{"euc-jp", "\xa4\xce", &eucJP{}}, {"euc-kr", "\xc0\xcc", &eucKR{}}, {"shift-jis", "\x82\xcc", &shiftJIS{}},
		{"iso-2022-jp", "\x1b$B\x24\x4e\x1b(B", &iso2022JP{}}, {"hz-gb2312", "~{5D~}", &hzgb2312{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := check([]byte(tc.sample), []detect{tc.d})
			if len(got) != 1 || got[0].String() != tc.name {
				t.Fatalf("样本 %x 未被正确识别", tc.sample)
			}
			if score := got[0].Priority(); math.IsInf(score, 0) || math.IsNaN(score) {
				t.Errorf("无法排序的分数 %g", score)
			}
		})
	}
	if got := check([]byte{0xff}, []detect{&unicodePrefix{name: "utf-8"}, &gbk{}}); got != nil {
		t.Errorf("非法序列仍有候选 %v", got)
	}
}

// TestUTF32 分别核对两种字节序、跨平面字符、重置效果和目标缓冲区不足。
func TestUTF32(t *testing.T) {
	for _, tc := range []struct {
		name     string
		wire     []byte
		enc, dec transform.Transformer
	}{
		{"BE", []byte{0, 0, 0x4e, 0x2d, 0, 1, 0xf6, 0}, UTF32BE.NewEncoder(), UTF32BE.NewDecoder()},
		{"LE", []byte{0x2d, 0x4e, 0, 0, 0, 0xf6, 1, 0}, UTF32LE.NewEncoder(), UTF32LE.NewDecoder()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := []byte("中😀")
			for _, op := range []struct {
				transformer transform.Transformer
				input, want []byte
			}{
				{tc.enc, value, tc.wire}, {tc.dec, tc.wire, value},
			} {
				small := make([]byte, 1)
				if _, _, err := op.transformer.Transform(small, op.input, true); err != transform.ErrShortDst {
					t.Fatalf("小缓冲区返回 %v", err)
				}
				op.transformer.Reset()
				buf := make([]byte, 32)
				n, m, err := op.transformer.Transform(buf, op.input, true)
				if err != nil || m != len(op.input) || !bytes.Equal(buf[:n], op.want) {
					t.Fatalf("输入 %x，实际 %x，期望 %x，读入 %d，错误 %v", op.input, buf[:n], op.want, m, err)
				}
			}
		})
	}
}

// TestEUCJPFeed 核对扩展三字节、半角假名和错误续字节，确认完整字符之后能继续读取 ASCII。
func TestEUCJPFeed(t *testing.T) {
	for _, tc := range []struct {
		input []byte
		valid bool
	}{
		{[]byte{0x8f, 0xa2, 0xaf, 'A'}, true},
		{[]byte{0x8e, 0xb1, 'A'}, true},
		{[]byte{0x8f, 0x20}, false},
		{[]byte{0x8f, 0xa2, 0x20}, false},
		{[]byte{0x8e, 0xe0}, false},
		{[]byte{0xfe, 0x7f}, false},
	} {
		var detector eucJP
		valid := true
		for _, b := range tc.input {
			if !detector.Feed(b) {
				valid = false
				break
			}
		}
		if valid != tc.valid {
			t.Errorf("输入 %x 合法性 %t，期望 %t", tc.input, valid, tc.valid)
		}
	}
}
