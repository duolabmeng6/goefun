package process_test

import (
	"fmt"
	"os"
	"os/exec"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/process"
)

// 只在子进程中调用退出函数，由父进程读取退出码。
func ExampleE结束() {
	const key = "GOEFUN_EXIT_EXAMPLE_CHILD"
	if len(os.Args) == 2 && os.Args[1] == "-test.run=^ExampleE结束$" && os.Getenv(key) == "1" {
		process.E结束()
		panic("退出后不应执行")
	}
	cmd := exec.Command(os.Args[0], "-test.run=^ExampleE结束$")
	cmd.Env = append(os.Environ(), key+"=1")
	if err := cmd.Run(); err != nil {
		panic(err)
	}
	fmt.Println(cmd.ProcessState.ExitCode())
	// Output:
	// 0
}

// TestE结束 验证子进程正常退出，并且没有执行后续语句。
func TestE结束(t *testing.T) {
	const key = "GOEFUN_EXIT_TEST_CHILD"
	if len(os.Args) == 2 && os.Args[1] == "-test.run=^TestE结束$" && os.Getenv(key) == "1" {
		fmt.Print("before")
		defer fmt.Print("defer")
		process.E结束()
		fmt.Print("after")
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestE结束$")
	cmd.Env = append(os.Environ(), key+"=1")
	out, err := cmd.CombinedOutput()
	testcheck.Requiref(t, err == nil && string(out) == "before", "子进程输出 %q，错误 %v", out, err)
}
