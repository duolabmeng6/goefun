package identifier_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/duolabmeng6/goefun/v2/identifier"
)

// 检查标准 UUID 的文本长度。
func ExampleE取UUID() {
	fmt.Println(len(identifier.E取UUID()))
	// Output:
	// 36
}

// 检查是否成功取得短标识。
func ExampleE取短Id() {
	fmt.Println(identifier.E取短Id() != "")
	// Output:
	// true
}

// TestE取UUID 验证版本号和标准分组。
func TestE取UUID(t *testing.T) {
	id := identifier.E取UUID()
	if !regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$").MatchString(id) {
		t.Fatalf("UUID 格式 %q", id)
	}
}

// TestE取短Id 验证短标识只包含适合 URL 的字符。
func TestE取短Id(t *testing.T) {
	if id := identifier.E取短Id(); !regexp.MustCompile("^[A-Za-z0-9_-]+$").MatchString(id) {
		t.Fatalf("短标识 %q", id)
	}
}
