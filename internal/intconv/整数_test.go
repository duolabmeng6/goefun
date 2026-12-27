package intconv_test

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/intconv"
)

// 先按十进制移动小数点，再将负数向零截断。
func ExampleParse() {
	fmt.Println(intconv.Parse(" -1.9999999999999999999e2 "))
	// Output: -199
}

// 去掉浮点数的小数部分。
func ExampleTruncate() {
	fmt.Println(intconv.Truncate(-8.98))
	// Output: -8
}

// TestParse 对照十进制精度、十六进制浮点约定、损坏字节和分隔符规则。
func TestParse(t *testing.T) {
	for _, tc := range []struct {
		s    string
		want int64
	}{
		{"", 0}, {" + ", 0}, {"\xff1", 0}, {"\u00a0-42\u3000", -42}, {"+0007.99", 7}, {"-001.20e+2", -120},
		{"-9223372036854775808", math.MinInt64}, {"9223372036854775807.999", math.MaxInt64},
		{"-9223372036854775809", 0}, {"9223372036854775808", 0}, {"9999999999999999999e-1", 999999999999999999},
		{"1.234_567e+3", 1234}, {"1_000", 0}, {"0X1.ep1", 3}, {"0x1p2", 0}, {"-0X1ep0", -30}, {"0X.8p+3", 4}, {"0x1.e", 0}, {"1e+", 0}, {"-.5", 0},
		{"2.3_", 0}, {"\x001.00", 0}, {"1.0e99999999", 0}, {"1" + strings.Repeat("0", 2500) + "e-2500", 1},
	} {
		if got := intconv.Parse(tc.s); got != tc.want {
			t.Fatalf("长度 %d，前缀 %q 得到 %d，期望 %d", len(tc.s), tc.s[:min(30, len(tc.s))], got, tc.want)
		}
	}
}

// TestTruncate 非有限值和上界本身都越界，最小负整数仍可表示。
func TestTruncate(t *testing.T) {
	for _, tc := range []struct {
		v    float64
		want int64
	}{
		{0, 0}, {1.99, 1}, {-1.99, -1}, {math.Inf(-1), 0}, {math.Inf(1), 0}, {math.NaN(), 0},
		{-1 << 63, math.MinInt64}, {1 << 63, 0}, {math.Nextafter(-1<<63, math.Inf(-1)), 0}, {math.Nextafter(1<<63, 0), math.MaxInt64 - 1023},
	} {
		if got := intconv.Truncate(tc.v); got != tc.want {
			t.Fatalf("%v 得到 %d，期望 %d", tc.v, got, tc.want)
		}
	}
}

// Fuzz十进制整数 用十进制有理数的精确商核对从任意数字序列产生的整数、小数和指数形式。
func Fuzz十进制整数(f *testing.F) {
	for _, s := range []string{"0", "1", "000000", "0000012345678901234567890123456789", "9223372036854775807", "9223372036854775808", "18446744073709551615", "9999999999999999999"} {
		f.Add(s, uint8(len(s)), int8(0), false)
		f.Add(s, uint8(len(s)/2), int8(9), true)
	}
	f.Fuzz(func(t *testing.T, raw string, cut uint8, exp int8, negative bool) {
		if len(raw) > 256 || len(raw) == 0 {
			t.Skip()
		}
		data := []byte(raw)
		for i, v := range data {
			if v < '0' || v > '9' {
				data[i] = '0' + v%10
			}
		}
		digits := string(data)
		sign := "+"
		if negative {
			sign = "-"
		}
		point := int(cut) % (len(digits) + 1)
		for _, s := range []string{
			sign + digits,
			sign + digits[:point] + "." + digits[point:],
			sign + digits + "e" + strconv.Itoa(int(exp)),
			sign + digits[:point] + "." + digits[point:] + "E" + strconv.Itoa(int(exp)),
		} {
			rat, ok := new(big.Rat).SetString(s)
			if !ok {
				t.Fatalf("无效的十进制样例 %q", s)
			}
			quotient := new(big.Int).Quo(rat.Num(), rat.Denom())
			var want int64
			if quotient.IsInt64() {
				want = quotient.Int64()
			}
			if got := intconv.Parse("\u3000" + s + "\t"); got != want {
				t.Fatalf("%q 得到 %d，期望 %d", s, got, want)
			}
		}
	})
}

// 从带有全角空格的字节切片中提取整数。
func ExampleParseBytes() {
	fmt.Println(intconv.ParseBytes([]byte("\u3000 -173.54\t")))
	// Output: -173
}

// TestParseBytes 对照全部单字节、空白和损坏编码，检查读取切片时不会改写原始数据。
func TestParseBytes(t *testing.T) {
	if got := intconv.ParseBytes(nil); got != 0 {
		t.Fatalf("nil 得到 %d", got)
	}
	for _, s := range []string{"", "\u3000-9223372036854775808\t", "0X1.ep1", "\ufffd", "1.2_3e+2", strings.Repeat("0", 33) + "825", strings.Repeat(" ", 1024) + "741.1" + strings.Repeat("\u00a0", 1000)} {
		核对字节整数(t, s)
	}
	for i := range 256 {
		part := string([]byte{byte(i)})
		for _, s := range []string{part + "18", "18" + part, "1" + part + "8", "  " + part + "-0079.2\t"} {
			核对字节整数(t, s)
		}
	}
}

// 核对字节整数 在前后字节可见且尾部容量有富余的切片上对照两种输入。
func 核对字节整数(t *testing.T, s string) {
	t.Helper()
	text := "<" + s + ">"
	data := []byte(text)
	want := intconv.Parse(s)
	if got := intconv.ParseBytes(data[1 : len(data)-1]); got != want || string(data) != text {
		t.Fatalf("%d 字节得到 %d，期望 %d 或原始数据被改动", len(s), got, want)
	}
}

// Fuzz整数输入一致 用相同原始字节比较两种入口的空白、符号和非十进制处理。
func Fuzz整数输入一致(f *testing.F) {
	for _, s := range []string{"", "\u00a0+52\t", "\xff-18\u3000", "0x1.ep1", "1e2_0", "9999999999999999999e-1", "\u3000-3.457e-0", strings.Repeat("0", 512) + "90.5"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 65536 {
			t.Skip()
		}
		核对字节整数(t, s)
	})
}

// Test截断尾数校验 在长尾的每个位置插入所有单字节。即使某一位不影响最终数值，也必须按原语法校验。
func Test截断尾数校验(t *testing.T) {
	// 字母、符号和分隔符可能形成另一种合法表示。取原值已含小数点和显式指数的形式，使未列出的语法无效。
	const head = "19.1234567890123456789"
	for offset := range 32 {
		left := head + strings.Repeat("8", offset)
		right := strings.Repeat("2", 33-offset) + "e-1"
		for i := range 256 {
			s := left + string([]byte{byte(i)}) + right
			var want int64
			if i >= '0' && i <= '9' || i == '_' {
				want = 1
			}
			if got := intconv.Parse(s); got != want {
				t.Fatalf("尾数偏移 %d 的字节 %02x 得到 %d，期望 %d", offset, i, got, want)
			}
		}
	}
	for n := range 130 {
		zeros := strings.Repeat("0", n)
		s := "1234567890123456789" + zeros + "e-" + strconv.Itoa(n)
		if got := intconv.Parse(s); got != 1234567890123456789 {
			t.Fatalf("追加 %d 个零与指数抵消后得到 %d", n, got)
		}
	}
}

// Test十进制位移 用精确分数检查所有位移和 int64 边界。
func Test十进制位移(t *testing.T) {
	for k := -19; k <= 19; k++ {
		for _, prefix := range []string{"1", "8", "9", "10", "99", "1844674407370955161", "9223372036854775807", "9223372036854775808", "9999999999999999999"} {
			for _, sign := range []string{"", "-"} {
				x := sign + prefix + "e" + strconv.Itoa(k)
				q, ok := new(big.Rat).SetString(x)
				if !ok {
					t.Fatalf("无效对照 %q", x)
				}
				n := new(big.Int).Quo(q.Num(), q.Denom())
				var want int64
				if n.IsInt64() {
					want = n.Int64()
				}
				if got := intconv.Parse(x); got != want {
					t.Fatalf("%q 得到 %d，期望 %d", x, got, want)
				}
				核对字节整数(t, x)
			}
		}
	}
}

// Test十六进制截断规则 在长短输入中核对带符号前缀、有效数字 e、指数 p 和无效尾部。
func Test十六进制截断规则(t *testing.T) {
	for _, prefix := range []string{"0x", "+0X", "-0x"} {
		for _, n := range []int{0, 1, 2, 3, 4, 7, 8, 9, 12, 15, 16, 17, 31, 32, 33, 65, 128, 1024} {
			for _, x := range []string{"", "1p2", "1P-3", "Ep0", "1eP1", "e", "e.0p-1", "1.8p3", "1.0p1024", "_1.ep0", "1.ffp0\xff", "1.0p-1024", "1.p63", "1.0p64", "1e0p-2"} {
				raw := prefix + strings.Repeat("0", n) + x
				var want int64
				if strings.ContainsAny(raw, ".eE") {
					v, err := strconv.ParseFloat(raw, 64)
					if err == nil && v >= math.MinInt64 && v < 1<<63 {
						want = int64(v)
					}
				}
				input := "\u3000" + raw + "\t"
				if got := intconv.Parse(input); got != want {
					t.Fatalf("%q 后接 %d 个零和 %q 得到 %d，期望 %d", prefix, n, x, got, want)
				}
				核对字节整数(t, input)
			}
		}
	}
}
