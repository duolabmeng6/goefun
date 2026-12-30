package number_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/number"
)

// 保留两位小数。
func ExampleE四舍五入() {
	fmt.Println(number.E四舍五入(3.1415926, 2))
	// Output:
	// 3.14
}

// 取负值的大小。
func ExampleE取绝对值() {
	fmt.Println(number.E取绝对值(-10.1))
	// Output:
	// 10.1
}

// 去掉浮点数的小数部分。
func ExampleE取整() {
	fmt.Println(number.E取整(100.75))
	// Output:
	// 100
}

// 计算二的三次幂。
func ExampleE求次方() {
	fmt.Println(number.E求次方(2, 3))
	// Output:
	// 8
}

// 输入弧度，计算30 度的正弦。
func ExampleE求正弦() {
	fmt.Printf("%.2f\n", number.E求正弦(math.Pi/6))
	// Output:
	// 0.50
}

// 输入弧度，计算60 度的余弦。
func ExampleE求余弦() {
	fmt.Printf("%.2f\n", number.E求余弦(math.Pi/3))
	// Output:
	// 0.50
}

// 输入弧度，计算45 度的正切。
func ExampleE求正切() {
	fmt.Printf("%.2f\n", number.E求正切(math.Pi/4))
	// Output:
	// 1.00
}

// 用两位小数显示反正切的弧度值。
func ExampleE求反正切() {
	fmt.Printf("%.2f\n", number.E求反正切(1))
	// Output:
	// 0.79
}

// 计算非负数的平方根。
func ExampleE求平方根() {
	fmt.Println(number.E求平方根(9))
	// Output:
	// 3
}

// TestE四舍五入 核对临界值和正负数对称舍入。
func TestE四舍五入(t *testing.T) {
	testcheck.Equal(t, number.E四舍五入(123.144, 2), 123.14)
	testcheck.Equal(t, number.E四舍五入(123.145, 2), 123.15)
	testcheck.Equal(t, number.E四舍五入(-1.6, 0), -2)
}

// TestE取绝对值 验证正数、负数和零。
func TestE取绝对值(t *testing.T) {
	testcheck.Equal(t, number.E取绝对值(-100), 100)
	testcheck.Equal(t, number.E取绝对值(0.1), 0.1)
	testcheck.Equal(t, number.E取绝对值(0), 0)
}

// TestE取整 核对向零截断及文本转换。
func TestE取整(t *testing.T) {
	testcheck.Equal(t, number.E取整(-2.9), -2)
	testcheck.Equal(t, number.E取整("100"), 100)
}

// TestE求次方 检查负指数与零指数。
func TestE求次方(t *testing.T) {
	testcheck.Equal(t, number.E求次方(2, -1), 0.5)
	testcheck.Equal(t, number.E求次方(3, 0), 1)
}

// TestE求正弦 在浮点误差范围内核对结果。
func TestE求正弦(t *testing.T) {
	if got := number.E求正弦(math.Pi / 2); math.IsNaN(got) || math.Abs(got-(1)) > 1e-12 {
		t.Fatalf("计算结果 %v，期望 %v", got, 1)
	}
}

// TestE求余弦 在浮点误差范围内核对结果。
func TestE求余弦(t *testing.T) {
	if got := number.E求余弦(math.Pi); math.IsNaN(got) || math.Abs(got-(-1)) > 1e-12 {
		t.Fatalf("计算结果 %v，期望 %v", got, -1)
	}
}

// TestE求正切 在浮点误差范围内核对结果。
func TestE求正切(t *testing.T) {
	if got := number.E求正切(0); math.IsNaN(got) || math.Abs(got-(0)) > 1e-12 {
		t.Fatalf("计算结果 %v，期望 %v", got, 0)
	}
}

// TestE求反正切 在浮点误差范围内核对结果。
func TestE求反正切(t *testing.T) {
	if got := number.E求反正切(-1); math.IsNaN(got) || math.Abs(got-(-math.Pi/4)) > 1e-12 {
		t.Fatalf("计算结果 %v，期望 %v", got, -math.Pi/4)
	}
}

// TestE求平方根 验证负数与完全平方数。
func TestE求平方根(t *testing.T) {
	testcheck.Requiref(t, math.IsNaN(number.E求平方根(-1)), "负数的平方根应为 NaN")
	testcheck.Equal(t, number.E求平方根(16), 4)
}
