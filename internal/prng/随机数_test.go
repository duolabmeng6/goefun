package prng_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/prng"
)

// 从同一种子开始，可以重放相同的顺序调用。
func ExampleSeed() {
	prng.Seed(7)
	first := prng.Int(1, 6)
	prng.Seed(7)
	fmt.Println(first == prng.Int(1, 6))
	// Output: true
}

// 在闭区间内取一个下标。
func ExampleInt() {
	i := prng.Int(0, 9)
	fmt.Println(i >= 0 && i < 10)
	// Output: true
}

// 从 3 个位置抽取 2 次。第二次只剩 2 个候选。
func ExampleRanks_Next() {
	var ranks prng.Ranks
	for i := 0; i < 2; i++ {
		r := ranks.Next(i, 3, 2)
		fmt.Println(r >= 0 && r < 3-i)
	}
	// Output:
	// true
	// true
}

// Test分批排名属性 检查完整批、末批、重新使用同一缓冲区和只剩最后一个位置时的序列消耗。
func Test分批排名属性(t *testing.T) {
	defer prng.Seed(0)
	var ranks prng.Ranks
	for _, n := range []int{1, 63, 64, 65, 129, 1089} {
		for count := 1; count <= n; count++ {
			seed := int64(n + count)
			prng.Seed(seed)
			want := make([]int, count)
			for i := range want {
				want[i] = prng.Int(0, n-1-i)
			}
			next := prng.Int(-1024, 1024)
			prng.Seed(seed)
			for i, v := range want {
				if got := ranks.Next(i, n, count); got != v {
					t.Fatalf("总数 %d 取 %d，第 %d 次得到 %d，期望 %d", n, count, i, got, v)
				}
			}
			if got := prng.Int(-1024, 1024); got != next {
				t.Fatalf("总数 %d 取 %d 后的随机数为 %d，期望 %d", n, count, got, next)
			}
		}
	}
}
