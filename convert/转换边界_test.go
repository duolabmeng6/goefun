package convert_test

import (
	"bytes"
	"math"
	"testing"

	"github.com/duolabmeng6/goefun/v2/convert"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestScalarConversions 检查整数精度、无效输入和字节序列的边界。
func TestScalarConversions(t *testing.T) {
	for _, tc := range []struct {
		in   any
		want int64
	}{{"9223372036854775807", math.MaxInt64}, {"9223372036854775808", 0}, {int64(-100), -100}, {" -1.7 ", -1}, {"1e3", 1000}, {uint64(math.MaxUint64), 0}, {true, 1}, {false, 0}, {nil, 0}} {
		if got := convert.E到整数(tc.in); got != tc.want {
			t.Errorf("%v 得到 %d，期望 %d", tc.in, got, tc.want)
		}
	}
	if !bytes.Equal(convert.E到字节集([]int{0, 255}), []byte{0, 255}) || string(convert.E到字节集([]int{-1})) != "[-1]" || convert.E到文本(map[string]int{"a": 3}) != `{"a":3}` {
		t.Fatal("字节或 JSON 转换错误")
	}
}

// TestFieldMapping 结构体字段使用 JSON 标签，非法文本须返回错误。
func TestFieldMapping(t *testing.T) {
	var item struct {
		Count   int `json:"n"`
		Enabled bool
	}
	if err := convert.E到结构体(map[string]any{"n": "3", "enabled": "true"}, &item); err != nil || item.Count != 3 || !item.Enabled {
		t.Fatalf("得到 %+v，错误 %v", item, err)
	}
	testcheck.Requiref(t, convert.E到结构体(map[string]string{"n": "非法"}, &item) != nil, "非法整数被接受")
}
