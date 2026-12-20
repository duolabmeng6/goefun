package convert_test

import (
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/convert"
)

// Test十进制截断属性 核对整数边界、长尾小数和科学计数法的向零截断结果。
func Test十进制截断属性(t *testing.T) {
	for _, sign := range []string{"", "-", "+"} {
		for _, digits := range []string{"0", "1", "7", "00015", "9007199254740993", "9223372036854775807", "9223372036854775808", "9223372036854775809"} {
			for _, suffix := range []string{".0", ".999999999999999999", "0e-1", "00.0E-2", "e+0", ".001e2", ".1e-10"} {
				checkDecimal(t, sign+digits+suffix)
			}
		}
	}
	r := rand.New(rand.NewSource(971))
	for i := 0; i < 2048; i++ {
		checkDecimal(t, fmt.Sprintf("%d.%018de%d", r.Int63()-1<<62, r.Int63()%1e18, r.Intn(42)-39))
	}
}

// Fuzz十进制截断 用整数、小数部分和有限指数构造任意精度的参考值。
func Fuzz十进制截断(f *testing.F) {
	f.Add(int64(0), uint64(9999999999999999999), int8(0))
	f.Add(int64(math.MaxInt64), uint64(9999999999999999999), int8(0))
	f.Add(int64(math.MinInt64), uint64(0), int8(-2))
	f.Fuzz(func(t *testing.T, whole int64, tail uint64, shift int8) {
		checkDecimal(t, fmt.Sprintf("%d.%019de%d", whole, tail, shift))
	})
}

// checkDecimal 比较相同内容的文本、带空格的字节串与分数参考值。
func checkDecimal(t *testing.T, s string) {
	t.Helper()
	q, ok := new(big.Rat).SetString(s)
	if !ok {
		t.Fatalf("参考数无效 %q", s)
	}
	checkInteger(t, q, s, []byte(" "+s+" "))
}

// checkInteger 对分子、分母做整数除法，再检查商能否用 int64 表示。
func checkInteger(t *testing.T, q *big.Rat, inputs ...any) {
	t.Helper()
	var want int64
	if n := new(big.Int).Quo(q.Num(), q.Denom()); n.IsInt64() {
		want = n.Int64()
	}
	for _, in := range inputs {
		if got := convert.E到整数(in); got != want {
			t.Fatalf("%T %v 得到 %d，期望 %d", in, in, got, want)
		}
	}
}

type namedFloat float32
type displayedFloat float64

// String 为自定义浮点类型指定与底层数值不同的文本。
func (displayedFloat) String() string { return " +19.99 " }

// Test浮点截断属性 在 2 的各次幂附近比较浮点值和其精确的分数表示。
func Test浮点截断属性(t *testing.T) {
	for shift := 0; shift <= 63; shift++ {
		x := math.Ldexp(1, shift)
		for _, v := range []float64{x, -x, math.Nextafter(x, 0), math.Nextafter(-x, 0), math.Nextafter(x, math.Inf(1)), math.Nextafter(-x, math.Inf(-1))} {
			checkInteger(t, new(big.Rat).SetFloat64(v), v)
			f := float32(v)
			checkInteger(t, new(big.Rat).SetFloat64(float64(f)), f, namedFloat(f))
		}
	}
	if got := convert.E到整数(displayedFloat(7)); got != 19 {
		t.Fatalf("自定义浮点文本得到 %d，期望 19", got)
	}
}

// Test截断格式边界 保持原有的十六进制和下划线格式规则，检查长尾数与大指数相消。
func Test截断格式边界(t *testing.T) {
	for _, in := range []any{math.NaN(), math.Inf(1), math.Inf(-1), "1e99999999", "1e-99999999", "12..3", "0x1p2", "123_000", "1.2/3.4", "1.0e--2", "2.3e", "2_.3", "2._3", "2.3_", "1__2.3", "2.3e_1", "--21.0"} {
		if convert.E到整数(in) != 0 {
			t.Errorf("未返回零 %v", in)
		}
	}
	for s, want := range map[string]int64{"0x1.ep1": 3, "1.2_3e2": 123, "010.0": 10, ".12e2": 12, "00.00_12e+0_4": 12} {
		if got := convert.E到整数(s); got != want {
			t.Errorf("%q 得到 %d，期望 %d", s, got, want)
		}
	}
	zeros := strings.Repeat("0", 100000)
	for _, s := range []string{"1" + zeros + "e-100000", "." + zeros + "1e100001"} {
		if got := convert.E到整数(s); got != 1 {
			t.Errorf("十万位零与指数相消得到 %d，期望 1", got)
		}
	}
}
