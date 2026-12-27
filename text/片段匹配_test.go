package text

import (
	"math/rand"
	"testing"
)

// Test最长片段起点 对照所有起点的逐字节比较，验证交换长短串、已知前缀和相邻字节筛选都保留原并列顺序。
func Test最长片段起点(t *testing.T) {
	rng := rand.New(rand.NewSource(261227))
	for sample := 0; sample < 1200; sample++ {
		n, m := rng.Intn(150)+1, rng.Intn(150)+1
		if sample%3 == 0 {
			m = n
		}
		a, b := make([]byte, n), make([]byte, m)
		alphabet := []int{2, 5, 16, 64, 256}[sample%5]
		for i := range a {
			a[i] = byte(rng.Intn(alphabet))
		}
		for i := range b {
			b[i] = byte(rng.Intn(alphabet))
		}
		if sample%2 == 0 {
			copy(b, a[:rng.Intn(min(n, m)+1)])
		}
		left, right, best := 0, 0, 0
		for i := range a {
			for j := range b {
				length := 0
				for i+length < n && j+length < m && a[i+length] == b[j+length] {
					length++
				}
				if length > best {
					left, right, best = i, j, length
				}
			}
		}
		prefix := 0
		for prefix < min(n, m) && a[prefix] == b[prefix] {
			prefix++
		}
		s1, s2 := string(a), string(b)
		if got := 匹配前缀(s1, s2); got != prefix {
			t.Fatalf("样本 %d，公共前缀 %d，期望 %d", sample, got, prefix)
		}
		for _, known := range []int{0, prefix} {
			x, y, size := 最长公共片段(s1, s2, known)
			if x != left || y != right || size != best {
				t.Fatalf("样本 %d 前缀 %d，获得 (%d,%d,%d)，期望 (%d,%d,%d)", sample, known, x, y, size, left, right, best)
			}
		}
	}
}
