package storagetest_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/storagetest"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/storage/local"
)

// TestCheck 验证隔离的临时后端满足全部共同约定。
func TestCheck(t *testing.T) {
	testcheck.NoError(t, storagetest.Check(local.New本地文件储存器(t.TempDir())))
}

// 在一个独立的临时目录中验证本地后端。
func ExampleCheck() {
	dir, err := os.MkdirTemp("", "storage-test")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	fmt.Println(storagetest.Check(local.New本地文件储存器(dir)) == nil)
	// Output:
	// true
}
