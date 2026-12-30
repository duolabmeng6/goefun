package zlib_test

import (
	"bytes"
	std "compress/zlib"
	"io"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/zlib"
)

// Test压缩分界属性 对照标准库验证两种长度区间，短数据即使恰巧是合法流也应原样返回。
func Test压缩分界属性(t *testing.T) {
	stream := []byte{0x78, 0x9c, 0x62, 0x18, 0x60, 0, 0x18, 0, 0, 0x80, 0, 1}
	核对标准解压(t, stream, make([]byte, 128))
	for _, fn := range []func([]byte) ([]byte, error){zlib.Zlib压缩数据, zlib.Zlib解压数据} {
		if got, err := fn(nil); err != nil || got != nil {
			t.Fatal("nil 输入应返回 nil 和空错误")
		}
		for n := 0; n <= len(stream); n++ {
			input := stream[:n]
			got, err := fn(input)
			if err != nil || len(got) != n || cap(got) != cap(input) || &got[:cap(got)][0] != &stream[0] {
				t.Fatalf("%d 字节的原切片发生变化，错误 %v", n, err)
			}
		}
	}
	for _, n := range []int{13, 14, 63, 64, 65, 126, 127, 128, 129, 254, 255, 256, 257, 258, 259, 260, 261, 512, 1024, 65535} {
		for _, pattern := range []string{"\x00", "A", "\xff", "ab"} {
			input := bytes.Repeat([]byte(pattern), n)[:n]
			stream, err := zlib.Zlib压缩数据(input)
			testcheck.NoError(t, err)
			var reference bytes.Buffer
			w := std.NewWriter(&reference)
			if _, err := w.Write(input); err != nil {
				t.Fatal(err)
			}
			testcheck.NoError(t, w.Close())
			if reference.Len() >= 13 && !bytes.Equal(stream, reference.Bytes()) {
				t.Fatalf("原文 %d 字节，标准库输出 %d 字节，流内容被改动", n, reference.Len())
			}
			核对标准解压(t, stream, input)
			got, err := zlib.Zlib解压数据(stream)
			if err != nil || !bytes.Equal(got, input) {
				t.Errorf("原文 %d 字节，模式 %x，压缩 %d 字节，读回 %d 字节，错误 %v", n, pattern, len(stream), len(got), err)
			}
		}
	}
}

// 核对标准解压 用独立的标准库读取器确认数据流能还原原文并通过校验。
func 核对标准解压(t *testing.T, data, want []byte) {
	t.Helper()
	src := bytes.NewReader(data)
	r, err := std.NewReader(src)
	testcheck.NoError(t, err)
	defer r.Close()
	got, err := io.ReadAll(r)
	if err != nil || !bytes.Equal(got, want) || src.Len() != 0 {
		t.Fatalf("标准库解压后得到 %d 字节，剩余 %d 字节，错误 %v", len(got), src.Len(), err)
	}
}
