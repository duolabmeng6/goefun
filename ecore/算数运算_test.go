package ecore_test

import (
	"fmt"
	"math"
	"math/rand"
	"testing"

	"github.com/duolabmeng6/goefun/v2/ecore"
)

// 保留两位小数。
func ExampleE四舍五入() {
	fmt.Println(ecore.E四舍五入(3.1415926, 2))
	// Output:
	// 3.14
}

// 取负值的大小。
func ExampleE取绝对值() {
	fmt.Println(ecore.E取绝对值(-10.1))
	// Output:
	// 10.1
}

// 去掉浮点数的小数部分。
func ExampleE取整() {
	fmt.Println(ecore.E取整(100.75))
	// Output:
	// 100
}

// 计算二的三次幂。
func ExampleE求次方() {
	fmt.Println(ecore.E求次方(2, 3))
	// Output:
	// 8
}

// 使用括号指定运算顺序。
func ExampleE计算数学表达式() {
	fmt.Println(ecore.E计算数学表达式("(2 + 3) * 4"))
	// Output:
	// 20
}

// 输入弧度，计算30 度的正弦。
func ExampleE求正弦() {
	fmt.Printf("%.2f\n", ecore.E求正弦(math.Pi/6))
	// Output:
	// 0.50
}

// 输入弧度，计算60 度的余弦。
func ExampleE求余弦() {
	fmt.Printf("%.2f\n", ecore.E求余弦(math.Pi/3))
	// Output:
	// 0.50
}

// 输入弧度，计算45 度的正切。
func ExampleE求正切() {
	fmt.Printf("%.2f\n", ecore.E求正切(math.Pi/4))
	// Output:
	// 1.00
}

// 用两位小数显示反正切的弧度值。
func ExampleE求反正切() {
	fmt.Printf("%.2f\n", ecore.E求反正切(1))
	// Output:
	// 0.79
}

// 计算非负数的平方根。
func ExampleE求平方根() {
	fmt.Println(ecore.E求平方根(9))
	// Output:
	// 3
}

// 在调用全局伪随机数生成器之前设置种子，只核对结果范围。
func ExampleE置随机数种子() {
	ecore.E置随机数种子(7)
	n := rand.Intn(10)
	fmt.Println(n >= 0 && n < 10)
	// Output:
	// true
}

// 检查骰子的点数位于闭区间内。
func ExampleE取随机数() {
	点数 := ecore.E取随机数(1, 6)
	fmt.Println(点数 >= 1 && 点数 <= 6)
	// Output:
	// true
}

// TestE四舍五入 核对临界值和当前负数处理。
func TestE四舍五入(t *testing.T) {
	if got := ecore.E四舍五入(123.144, 2); got != 123.14 {
		t.Errorf("得到 %v，期望 %v", got, 123.14)
	}
	if got := ecore.E四舍五入(123.145, 2); got != 123.15 {
		t.Errorf("得到 %v，期望 %v", got, 123.15)
	}
	if got := ecore.E四舍五入(-1.6, 0); got != -1 {
		t.Errorf("得到 %v，期望 %v", got, -1)
	}
}

// TestE取绝对值 验证正数、负数和零。
func TestE取绝对值(t *testing.T) {
	if got := ecore.E取绝对值(-100); got != 100 {
		t.Errorf("得到 %v，期望 %v", got, 100)
	}
	if got := ecore.E取绝对值(0.1); got != 0.1 {
		t.Errorf("得到 %v，期望 %v", got, 0.1)
	}
	if got := ecore.E取绝对值(0); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestE取整 核对向零截断及文本转换。
func TestE取整(t *testing.T) {
	if got := ecore.E取整(-2.9); got != -2 {
		t.Errorf("得到 %v，期望 %v", got, -2)
	}
	if got := ecore.E取整("100"); got != 100 {
		t.Errorf("得到 %v，期望 %v", got, 100)
	}
}

// TestE求次方 检查负指数与零指数。
func TestE求次方(t *testing.T) {
	if got := ecore.E求次方(2, -1); got != 0.5 {
		t.Errorf("得到 %v，期望 %v", got, 0.5)
	}
	if got := ecore.E求次方(3, 0); got != 1 {
		t.Errorf("得到 %v，期望 %v", got, 1)
	}
}

// TestE计算数学表达式 核对运算优先级和非法表达式。
func TestE计算数学表达式(t *testing.T) {
	if got := ecore.E计算数学表达式("1+2*3"); got != "7" {
		t.Errorf("得到 %v，期望 %v", got, "7")
	}
	if got := ecore.E计算数学表达式("("); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestE求正弦 在浮点误差范围内核对结果。
func TestE求正弦(t *testing.T) {
	if got := ecore.E求正弦(math.Pi / 2); math.IsNaN(got) || math.Abs(got-(1)) > 1e-12 {
		t.Fatalf("计算结果 %v，期望 %v", got, 1)
	}
}

// TestE求余弦 在浮点误差范围内核对结果。
func TestE求余弦(t *testing.T) {
	if got := ecore.E求余弦(math.Pi); math.IsNaN(got) || math.Abs(got-(-1)) > 1e-12 {
		t.Fatalf("计算结果 %v，期望 %v", got, -1)
	}
}

// TestE求正切 在浮点误差范围内核对结果。
func TestE求正切(t *testing.T) {
	if got := ecore.E求正切(0); math.IsNaN(got) || math.Abs(got-(0)) > 1e-12 {
		t.Fatalf("计算结果 %v，期望 %v", got, 0)
	}
}

// TestE求反正切 在浮点误差范围内核对结果。
func TestE求反正切(t *testing.T) {
	if got := ecore.E求反正切(-1); math.IsNaN(got) || math.Abs(got-(-math.Pi/4)) > 1e-12 {
		t.Fatalf("计算结果 %v，期望 %v", got, -math.Pi/4)
	}
}

// TestE求平方根 验证负数与完全平方数。
func TestE求平方根(t *testing.T) {
	if !math.IsNaN(ecore.E求平方根(-1)) {
		t.Fatal("负数的平方根应为 NaN")
	}
	if got := ecore.E求平方根(16); got != 4 {
		t.Errorf("得到 %v，期望 %v", got, 4)
	}
}

// TestE置随机数种子 启用标准库的传统种子行为后，对照相同种子的独立生成器。
func TestE置随机数种子(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	ecore.E置随机数种子(17)
	want := rand.New(rand.NewSource(17)).Int63()
	if got := rand.Int63(); got != want {
		t.Fatalf("设置种子后得到 %d，期望 %d", got, want)
	}
	ecore.E置随机数种子(0)
}

// TestE取随机数 验证相同边界、反向边界与负数区间。
func TestE取随机数(t *testing.T) {
	if got := ecore.E取随机数(7, 7); got != 7 {
		t.Errorf("得到 %v，期望 %v", got, 7)
	}
	if got := ecore.E取随机数(4, 1); got != 4 {
		t.Errorf("得到 %v，期望 %v", got, 4)
	}
	if n := ecore.E取随机数(-4, -2); n < -4 || n > -2 {
		t.Fatalf("区间外的数 %d", n)
	}
}
