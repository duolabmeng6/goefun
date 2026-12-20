package identifier_test

import (
	"strings"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/identifier"
)

// Test短标识兼容性 按历史默认字母表还原时间、节点和计数，检查并发调用没有复用同一组值。
func Test短标识兼容性(t *testing.T) {
	const alphabet = "gzmZM7VINvOFcpho01x-fYPs8Q_urjq6RkiWGn4SHDdK5t2TAJbaBLEyUwlX9C3e"
	const epoch = 1451606400000
	const size = 4096
	ids := make(chan string, size)
	start := uint(time.Now().UnixMilli() - epoch)
	for i := 0; i < 8; i++ {
		go func() {
			for j := 0; j < size/8; j++ {
				ids <- identifier.E取短Id()
			}
		}()
	}
	seen := make(map[[2]uint]bool)
	for i := 0; i < size; i++ {
		id := <-ids
		if len(id) < 9 {
			t.Fatalf("短标识长度不足 %q", id)
		}
		var ms, count uint
		for n := 0; n < len(id); n++ {
			index := strings.IndexByte(alphabet, id[n])
			if index < 0 {
				t.Fatalf("标识含未知字符 %q", id)
			}
			switch {
			case n < 8:
				ms |= uint(index&31) << (5 * n)
			case n == 8:
				if index&31 != 0 {
					t.Fatalf("默认节点应为 0，得到 %q", id)
				}
			default:
				count |= uint(index) << (6 * (n - 9))
			}
		}
		// 使用无符号差值，允许 32 位系统计时回绕。
		key := [2]uint{ms, count}
		if ms-start > uint(time.Now().UnixMilli()-epoch)-start || seen[key] {
			t.Fatalf("时间不符或序号重复 %q %v", id, key)
		}
		seen[key] = true
	}
}
