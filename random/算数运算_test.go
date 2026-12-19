package random_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v3/random"
)

// 设置种子后可以重放一次掷骰子的结果。
func ExampleE置随机数种子() {
	random.E置随机数种子(7)
	n := random.E取随机数(1, 6)
	random.E置随机数种子(7)
	fmt.Println(n == random.E取随机数(1, 6))
	// Output: true
}

// 检查骰子的点数位于闭区间内。
func ExampleE取随机数() {
	点数 := random.E取随机数(1, 6)
	fmt.Println(点数 >= 1 && 点数 <= 6)
	// Output:
	// true
}

// TestE置随机数种子 验证相同种子在不同 Go 版本下可重放本包的随机序列。
func TestE置随机数种子(t *testing.T) {
	random.E置随机数种子(17)
	var seq [12]int
	for i := range seq {
		seq[i] = random.E取随机数(-12, 19)
	}
	random.E置随机数种子(17)
	for _, want := range seq {
		if got := random.E取随机数(-12, 19); got != want {
			t.Fatalf("得到 %d，期望 %d", got, want)
		}
	}
	random.E置随机数种子(0)
}

// TestE取随机数 验证相同边界、反向边界与负数区间。
func TestE取随机数(t *testing.T) {
	if got := random.E取随机数(7, 7); got != 7 {
		t.Errorf("得到 %v，期望 %v", got, 7)
	}
	if got := random.E取随机数(4, 1); got != 4 {
		t.Errorf("得到 %v，期望 %v", got, 4)
	}
	if n := random.E取随机数(-4, -2); n < -4 || n > -2 {
		t.Fatalf("区间外的数 %d", n)
	}
}
