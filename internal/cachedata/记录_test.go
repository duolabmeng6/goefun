package cachedata

import (
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"testing"
)

// Test到期时间属性 以任意精度加法为参照，检查 int64 两端及任意时刻的饱和结果。
func Test到期时间属性(t *testing.T) {
	values := []int64{math.MinInt64, math.MinInt64 + 1, -1, 0, 1, 1780000000, math.MaxInt64 - 1, math.MaxInt64}
	r := rand.New(rand.NewSource(1024))
	for i := 0; i < 128; i++ {
		values = append(values, int64(r.Uint64()))
	}
	for _, now := range values {
		for _, span := range values {
			total := new(big.Int).Add(big.NewInt(now), big.NewInt(span))
			want := total.Int64()
			if !total.IsInt64() {
				want = math.MaxInt64
				if total.Sign() < 0 {
					want = math.MinInt64
				}
			}
			if got := deadline(now, span); got != want {
				t.Fatalf("时刻 %d 有效期 %d，得到 %d，期望 %d", now, span, got, want)
			}
		}
	}
	if New("长效", math.MaxInt64).Expired() || !New("已过期", -1).Expired() {
		t.Fatal("到期检查失败")
	}
}

// 记录保留传入的值及其原始 Go 类型。
func ExampleNew() {
	r := New("中文", 60)
	fmt.Println(r.Data, r.DataType)
	// Output:
	// 中文 string
}

// 负数有效期会生成已过期的记录。
func ExampleRecord_Expired() {
	fmt.Println(New(1, -1).Expired())
	// Output:
	// true
}
