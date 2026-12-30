package prng_test

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/prng"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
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

// 只抽两项，返回的切片不会包含上批剩余的排名。
func ExampleRanks_Batch() {
	var ranks prng.Ranks
	fmt.Println(len(ranks.Batch(100, 2)))
	// Output: 2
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
			prng.Seed(seed)
			for i := 0; i < count; {
				batch := ranks.Batch(n-i, count-i)
				end := i + min(len(ranks), count-i)
				if !slices.Equal(batch, want[i:end]) || cap(batch) != len(batch) {
					t.Fatalf("总数 %d 取 %d，批次 [%d,%d) 不一致", n, count, i, end)
				}
				clear(batch)
				i = end
			}
			if got := prng.Int(-1024, 1024); got != next {
				t.Fatalf("总数 %d 取 %d，整批读取后序列不一致", n, count)
			}

		}
	}
}

// Test宽区间排名 检查需要重抽的区间，空批次和末项均不能改变序列。
func Test宽区间排名(t *testing.T) {
	defer prng.Seed(0)
	var ranks prng.Ranks
	const total = math.MaxInt/2 + 1024
	for seed := int64(1); seed <= 32; seed++ {
		prng.Seed(seed)
		testcheck.Requiref(t, len(ranks.Batch(0, 0)) == 0 && len(ranks.Batch(total, 0)) == 0, "空批次产生排名")
		ranks.Batch(total, len(ranks))
		testcheck.Requiref(t, ranks.Batch(1, 1)[0] == 0, "单项排名不为零")
		next := prng.Int(math.MinInt, math.MaxInt)
		prng.Seed(seed)
		for i := range ranks {
			prng.Int(0, total-i-1)
		}
		if got := prng.Int(math.MinInt, math.MaxInt); got != next {
			t.Fatalf("种子 %d，分批后下一次取数不同", seed)
		}
	}
}

// ExampleFill 同一个字符可以重复抽到。
func ExampleFill() {
	var b [3]byte
	prng.Fill(b[:], "A")
	fmt.Println(string(b[:]))
	// Output: AAA
}

// TestFill 逐次抽取作为参考，核对重放结果、目标切片边界和尾随随机值。
func TestFill(t *testing.T) {
	defer prng.Seed(0)
	for _, alphabet := range []string{"", "a", "0123456789", "\x00\xff\x80", "aabc"} {
		for _, n := range []int{0, 1, 6, 32, 63, 64, 65, 129, 4096} {
			want := make([]byte, n+2)
			seed := int64(n + 1)
			prng.Seed(seed)
			if alphabet != "" {
				for i := 1; i <= n; i++ {
					want[i] = alphabet[prng.Int(0, len(alphabet)-1)]
				}
			}
			next := prng.Int(math.MinInt, math.MaxInt)
			prng.Seed(seed)
			got := make([]byte, n+2)
			prng.Fill(got[1:n+1], alphabet)
			if !slices.Equal(got, want) || prng.Int(math.MinInt, math.MaxInt) != next {
				t.Fatalf("字符表 %q 长度 %d，内容或后续序列改变", alphabet, n)
			}
		}
	}
}

// ExampleShuffle 排列内容可由同一种子重放。
func ExampleShuffle() {
	defer prng.Seed(0)
	a, b := []int{1, 2, 3, 4}, []int{1, 2, 3, 4}
	prng.Seed(317)
	prng.Shuffle(a)
	prng.Seed(317)
	prng.Shuffle(b)
	fmt.Println(slices.Equal(a, b))
	// Output: true
}

// TestShuffle 对照从末尾向前逐次取数的排列，确认空切片和单元素都不消耗随机数。
func TestShuffle(t *testing.T) {
	defer prng.Seed(0)
	for n := 0; n <= 257; n++ {
		want := make([]int, n)
		for i := range want {
			want[i] = i
		}
		got := slices.Clone(want)
		seed := int64(2103 + n)
		prng.Seed(seed)
		for i := n - 1; i > 0; i-- {
			j := prng.Int(0, i)
			want[i], want[j] = want[j], want[i]
		}
		next := prng.Int(math.MinInt, math.MaxInt)
		prng.Seed(seed)
		prng.Shuffle(got)
		if !slices.Equal(got, want) || prng.Int(math.MinInt, math.MaxInt) != next {
			t.Fatalf("长度 %d 排列或剩余序列不一致", n)
		}
	}
}
