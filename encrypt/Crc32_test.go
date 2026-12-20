package encrypt

import (
	"crypto/md5"
	"crypto/sha1"
	"fmt"
	"hash/crc32"
	"strconv"
	"testing"
)

// TestCrc32加密 对照字符串、字节切片及十六进制摘要文本的 IEEE 校验值。
func TestCrc32加密(t *testing.T) {
	for _, value := range []any{"pibigstar", []byte("pibigstar")} {
		if got := Crc32加密(value); got != 693191136 {
			t.Errorf("%T 的 CRC-32 为 %d，期望 693191136", value, got)
		}
	}
	sum, err := Md5加密("pibigstar")
	if err != nil {
		t.Fatal(err)
	}
	if Crc32加密(sum) != Crc32加密([]byte(sum)) {
		t.Error("相同内容的文本与字节切片应有相同校验值")
	}
}

type 摘要样本 struct{ N uint16 }

// Bytes 模拟带自定义字节转换的数据，确保摘要仍使用旧版的定宽二进制编码。
func (摘要样本) Bytes() []byte { return []byte("自定义字节") }

// Test摘要输入编码 对照同一输入应使用的原始字节，防止三种摘要误用通用值转换规则。
func Test摘要输入编码(t *testing.T) {
	check := func(input any, raw string) {
		t.Helper()
		b := []byte(raw)
		m, err := Md5加密(input)
		if err != nil || m != fmt.Sprintf("%x", md5.Sum(b)) ||
			Sha1加密(input) != fmt.Sprintf("%x", sha1.Sum(b)) || Crc32加密(input) != crc32.ChecksumIEEE(b) {
			t.Errorf("输入 %T(%v) 与旧版字节 %x 的摘要不符，错误 %v", input, input, b, err)
		}
	}
	check(nil, "")
	check([]byte(nil), "")
	check("中\x00文", "中\x00文")
	check(true, "\x01")
	check(-129, "\x7f")
	check(127, "\x7f")
	check(128, "\x80\x00")
	check(32768, "\x00\x80\x00\x00")
	check(uint(255), "\xff")
	check(uint(256), "\x00\x01")
	check(uint(65536), "\x00\x00\x01\x00")
	if strconv.IntSize == 64 {
		n := int64(1) << 32
		check(int(n), "\x00\x00\x00\x00\x01\x00\x00\x00")
		check(uint(n), "\x00\x00\x00\x00\x01\x00\x00\x00")
	}
	check(int16(-129), "\x7f\xff")
	check(float32(1), "\x00\x00\x80\x3f")
	check(摘要样本{1}, "\x01\x00")
	check([]int16{1, 2}, "\x01\x00\x02\x00")
	check([]int{1, 2}, "[1 2]")
	check(map[string]int{"x": 2}, "map[x:2]")
	check((*int32)(nil), "<nil>")
}
