package utf8scan_test

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"strings"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v2/internal/utf8scan"
)

// ExampleAvailable 在支持向量计数时同时统计码点和损坏字节。
func ExampleAvailable() {
	s := strings.Repeat("甲", 2048)
	if utf8scan.Available() {
		n, bad := utf8scan.CountAndErrors(s)
		fmt.Println(n, bad == 0)
	} else {
		fmt.Println(utf8.RuneCountInString(s), utf8.ValidString(s))
	}
	// Output: 2048 true
}

// ExampleCount 统计混排文本的码点数。
func ExampleCount() {
	fmt.Println(utf8scan.Count("Go语言🌱"))
	// Output: 5
}

// ExampleCountAndErrors 区分合法的替代字符和损坏字节。
func ExampleCountAndErrors() {
	fmt.Println(utf8scan.CountAndErrors("甲�\xff"))
	// Output: 3 1
}

// ExampleInvalidBytes 统计截断序列中的损坏字节。
func ExampleInvalidBytes() {
	fmt.Println(utf8scan.InvalidBytes("甲\xe4\xb8"))
	// Output: 2
}

// ExampleValid 检查字节切片是否包含完整的 UTF-8 序列。
func ExampleValid() {
	data := []byte("甲")
	fmt.Println(utf8scan.Valid(data), utf8scan.Valid(data[:2]))
	// Output: true false
}

// ExampleValidString 区分合法的替代字符和无效编码。
func ExampleValidString() {
	fmt.Println(utf8scan.ValidString("�"), utf8scan.ValidString("\xff"))
	// Output: true false
}

// ExampleIndexByte 按字节定位中文后的分隔符。
func ExampleIndexByte() {
	fmt.Println(utf8scan.IndexByte("甲,乙", ','))
	// Output: 3
}

// ExamplePrefixBounds 取一段位于 ASCII 前缀内的编号。
func ExamplePrefixBounds() {
	s := "Order 0123456789 已发货"
	start, end, bad, ok := utf8scan.PrefixBounds(s, 6, 4)
	if ok {
		fmt.Println(s[start:end], bad)
	}
	// Output: 0123 0
}

// ExampleSuffixBounds 在末尾定位最后四个数字。
func ExampleSuffixBounds() {
	s := "编号 0123456789012345"
	start, bad, ok := utf8scan.SuffixBounds(s, 4)
	if ok {
		fmt.Println(s[start:], bad)
	}
	// Output: 2345 0
}

// ExampleCommonPair 识别可以直接跳过的两个常见三字节码点。
func ExampleCommonPair() {
	word := binary.LittleEndian.Uint64([]byte("西湖01"))
	fmt.Println(utf8scan.CommonPair(word))
	// Output: true
}

// ExampleInvalidPrefix 统计一个短块内的损坏字节，未取得完整掩码时按通用路径计数。
func ExampleInvalidPrefix() {
	s := strings.Repeat("京", 12) + "\xff�"
	if n, mask := utf8scan.InvalidPrefix(s); n == len(s) {
		fmt.Println(bits.OnesCount64(mask))
	} else {
		fmt.Println(utf8scan.InvalidBytes(s))
	}
	// Output: 1
}
