package httpbody_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/duolabmeng6/goefun/v2/internal/httpbody"
)

// 从未声明长度的响应中读取完整内容。
func ExampleReadAll() {
	data, err := httpbody.ReadAll(strings.NewReader("门店清单"), -1)
	fmt.Println(string(data), err)
	// Output: 门店清单 <nil>
}

// TestReadAll 声明长度只用于估算容量。提前中断要保留读到的字节，归还临时块不能覆盖旧结果。
func TestReadAll(t *testing.T) {
	stopped := errors.New("连接中断")
	for _, n := range []int{0, 512, 513, 32767, 32768, 32769, 65535, 65536, 65537, 17 << 16, (4 << 20) + 1} {
		want := bytes.Repeat([]byte{byte(n + 1)}, n)
		for _, hint := range []int64{-1, 0, int64(n), 513, 4 << 20, 1 << 40} {
			input := bytes.NewReader(want)
			got, err := httpbody.ReadAll(input, hint)
			if got == nil || err != nil || !bytes.Equal(got, want) {
				t.Fatalf("声明 %d，收取 %d/%d，错误 %v", hint, len(got), n, err)
			}
			partial, err := httpbody.ReadAll(io.MultiReader(bytes.NewReader(want), iotest.ErrReader(stopped)), hint)
			if !errors.Is(err, stopped) || !bytes.Equal(partial, want) {
				t.Fatalf("声明 %d，中断时收取 %d/%d，错误 %v", hint, len(partial), n, err)
			}
			clear(partial)
			if !bytes.Equal(got, want) {
				t.Fatal("结果相互覆盖")
			}
		}
	}
}
