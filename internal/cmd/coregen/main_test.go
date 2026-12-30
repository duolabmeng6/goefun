package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestGenerate 验证常量、别名、外部类型、泛型和可变参数，并核对过期检测。
func TestGenerate(t *testing.T) {
	old := domains
	domains = map[string]string{"demo": "示例.go"}
	defer func() { domains = old }()
	dir := t.TempDir()
	for _, name := range []string{"demo", "core"} {
		testcheck.NoError(t, os.Mkdir(filepath.Join(dir, name), 0700))
	}
	src := `package demo
import "time"
type Item struct{}
const Max = 5
var Mutable int
// Run 执行示例。
func Run[T int|string](x T, a,b time.Time, v ...string) T {return x}
func (Item) Method() {}
func hidden() {}
`
	path := filepath.Join(dir, "demo", "x.go")
	testcheck.NoError(t, os.WriteFile(path, []byte(src), 0600))
	testcheck.NoError(t, run(dir, nil))
	dst := filepath.Join(dir, "core", "示例.go")
	b, err := os.ReadFile(dst)
	testcheck.NoError(t, err)
	for _, want := range []string{"// Run 执行示例。", "type Item = demo.Item", "const Max = demo.Max", `"time"`, "return demo.Run(x, a, b, v...)"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("缺少 %s，实际内容 %s", want, b)
		}
	}
	for _, skip := range []string{"Mutable", "Method", "hidden"} {
		if strings.Contains(string(b), skip) {
			t.Errorf("不应生成 %s", skip)
		}
	}
	testcheck.NoError(t, run(dir, []string{"-check"}))
	testcheck.NoError(t, os.WriteFile(dst, nil, 0600))
	testcheck.Requiref(t, run(dir, []string{"-check"}) != nil, "未检测到失效的生成结果")
}

// TestMainUsage 检查命令遇到未知参数时中止，不触碰仓库源码。
func TestMainUsage(t *testing.T) {
	old := os.Args
	os.Args = []string{"coregen", "-unknown"}
	defer func() {
		os.Args = old
		testcheck.Requiref(t, recover() != nil, "应拒绝非法参数")
	}()
	main()
}
