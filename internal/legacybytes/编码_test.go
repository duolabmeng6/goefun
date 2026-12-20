package legacybytes_test

import (
	"bytes"
	"fmt"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v3/internal/legacybytes"
)

// 同一个数作为 int 和 uint 时所需的空间不同。
func ExampleEncode() {
	fmt.Printf("%x %x\n", legacybytes.Encode(128), legacybytes.Encode(uint(128)))
	// Output: 8000 80
}

// TestEncode 核对变长边界、定宽小端序和不能二进制写入的输入。
func TestEncode(t *testing.T) {
	for _, tc := range []struct {
		in   any
		want []byte
	}{
		{nil, nil}, {"汉", []byte("汉")}, {[]byte{5}, []byte{5}},
		{127, []byte{127}}, {128, []byte{128, 0}}, {-257, []byte{255}},
		{32768, []byte{0, 128, 0, 0}}, {uint(255), []byte{255}}, {uint(256), []byte{0, 1}},
		{uint16(1), []byte{1, 0}}, {[]int16{1, -2}, []byte{1, 0, 254, 255}},
		{(*int32)(nil), []byte("<nil>")}, {[]int{1, 2}, []byte("[1 2]")},
	} {
		if got := legacybytes.Encode(tc.in); !bytes.Equal(got, tc.want) || (got == nil) != (tc.want == nil) {
			t.Errorf("%T(%v) = %x，期望 %x", tc.in, tc.in, got, tc.want)
		}
	}
	if strconv.IntSize == 64 {
		v := uint64(1) << 32
		if got := legacybytes.Encode(uint(v)); !bytes.Equal(got, []byte{0, 0, 0, 0, 1, 0, 0, 0}) {
			t.Errorf("超过 32 位的无符号数 = %x", got)
		}
	}
}
