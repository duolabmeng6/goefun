package random_test

import (
	"fmt"
	"net"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/random"
)

// 验证生成结果的 IPv4 文本格式。
func ExampleE取随机ip() {
	ip := net.ParseIP(random.E取随机ip())
	fmt.Println(ip.To4() != nil)
	// Output:
	// true
}

// TestE取随机ip 检查生成的四个字节都处于约定范围。
func TestE取随机ip(t *testing.T) {
	ip := net.ParseIP(random.E取随机ip()).To4()
	testcheck.Requiref(t, ip != nil, "未生成 IPv4 地址")
	for i, v := range ip {
		if v < 50 || v > 254 {
			t.Fatalf("第 %d 段为 %d", i+1, v)
		}
	}
}
