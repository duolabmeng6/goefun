package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestValidDoc 检查名称边界、中文说明和废弃元数据的过滤。
func TestValidDoc(t *testing.T) {
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"Read 读取当前配置。", true}, {"Reader 读取配置。", false}, {"Read reads.", false}, {"Read 读取配置。\n易语言对应命令：读", false}, {"Read 读取配置。\n首次引入版本 v2", false},
	} {
		if got := validDoc("Read", tc.text); got != tc.want {
			t.Errorf("%q 合规性 %v，期望 %v", tc.text, got, tc.want)
		}
	}
}

// TestInspect 验证构造函数和泛型指针方法的示例归属，拒绝仅编译、跳过或错名的示例。
func TestInspect(t *testing.T) {
	dir := t.TempDir()
	data := map[string]string{
		"list.go": `package list
type List[T any] struct{}
// New 新建列表。
func New() *List[int] {return &List[int]{}}
// Size 返回长度。
func (l *List[T]) Size() int {return 0}
// reset 清空内部状态。
func (l *List[T]) reset() {}
`,
		"list_test.go": `package list_test
func ExampleNew() {
 println(1)
 // Output: 1
}
func ExampleList_Size_empty() {
 println(0)
 // Output: 0
}
func ExampleNew_compile() {}
func ExampleAbsent(){
 println(9)
 // Output: 9
}
`}
	for file, content := range data {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	src := source{Dir: dir, ImportPath: "example.com/list", Name: "list", GoFiles: []string{"list.go"}, XTestGoFiles: []string{"list_test.go"}}
	s, problems, err := inspect(src, evidence{})
	if err != nil {
		t.Fatal(err)
	}
	if s.public != 2 || s.documented != 3 || s.examples != 2 || s.runnable != 2 || len(problems) != 2 {
		t.Fatalf("统计 %+v，缺口 %v", s, problems)
	}
	s, problems, err = inspect(src, evidence{passed: map[string]bool{"example.com/list.ExampleNew": true}})
	if err != nil || s.examples != 1 || len(problems) != 4 {
		t.Fatalf("核对执行记录 %+v，缺口 %v，错误 %v", s, problems, err)
	}
}

// TestEvidence 确认只认通过的示例和有命中的语句块。
func TestEvidence(t *testing.T) {
	events := `{"Package":"p","Test":"ExampleX","Action":"pass"}
{"Package":"p","Test":"ExampleY","Action":"skip"}
{"Package":"q","Test":"TestX","Action":"pass"}`
	passed, err := readPass(strings.NewReader(events))
	if err != nil || len(passed) != 1 || !passed["p.ExampleX"] {
		t.Fatalf("解析结果 %v，错误 %v", passed, err)
	}
	if _, err := readPass(strings.NewReader("{")); err == nil {
		t.Fatal("应拒绝损坏的 JSON")
	}
	hits, err := readHits(strings.NewReader("mode: set\np/a.go:2.8,2.18 1 1\np/a.go:3.8,3.18 1 0\n"))
	if err != nil || len(hits["p/a.go"]) != 1 || hits["p/a.go"][0] != (block{2, 8}) {
		t.Fatalf("覆盖率 %v，错误 %v", hits, err)
	}
	if _, err := readHits(strings.NewReader("bad")); err == nil {
		t.Fatal("应拒绝损坏的覆盖率数据")
	}
}

// TestRun 用仓库的文本包验证命令行选包和严格模式。
func TestRun(t *testing.T) {
	var b bytes.Buffer
	if err := run(&b, []string{"-strict", "../../../etext"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "| etext |") {
		t.Fatalf("未收到文本包结果 %s", b.String())
	}
}
