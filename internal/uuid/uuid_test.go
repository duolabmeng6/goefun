package uuid_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/duolabmeng6/goefun/v3/internal/uuid"
)

// 检查版本字段。
func ExampleNew() {
	fmt.Println(uuid.New()[14:15])
	// Output: 4
}

// TestNew 核对小写分组、版本、变体及本批样本的唯一性。
func TestNew(t *testing.T) {
	valid := regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")
	seen := make(map[string]bool)
	for i := 0; i < 1024; i++ {
		id := uuid.New()
		if !valid.MatchString(id) || seen[id] {
			t.Fatalf("第 %d 个 UUID 格式错误或重复 %q", i, id)
		}
		seen[id] = true
	}
}
