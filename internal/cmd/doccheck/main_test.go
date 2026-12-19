package main

import (
	"bytes"
	"go/token"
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

// TestHit 用行列边界区分同一行两个函数的覆盖率，避免把相邻函数算作已调用。
func TestHit(t *testing.T) {
	start, end := token.Position{Line: 4, Column: 8}, token.Position{Line: 6, Column: 2}
	for _, tc := range []struct {
		b    block
		want bool
	}{
		{block{4, 7}, false}, {block{4, 8}, true}, {block{5, 1}, true}, {block{6, 2}, true}, {block{6, 3}, false},
	} {
		e := evidence{hits: map[string][]block{"p/file.go": {tc.b}}}
		if got := e.hit("p/file.go", start, end); got != tc.want {
			t.Errorf("位置 %+v 命中 %t，期望 %t", tc.b, got, tc.want)
		}
		if e.hit("p/other.go", start, end) {
			t.Fatal("跨文件误判")
		}
	}
}

// TestDoccheckCommand 调用命令入口并读取实际输出，验证指定包及合计行。
func TestDoccheckCommand(t *testing.T) {
	out, err := os.CreateTemp(t.TempDir(), "report-")
	if err != nil {
		t.Fatal(err)
	}
	args, stdout := os.Args, os.Stdout
	defer func() { os.Args, os.Stdout = args, stdout; out.Close() }()
	os.Args, os.Stdout = []string{"doccheck", "-strict", "../../../etext"}, out
	main()
	os.Stdout = stdout
	if err = out.Close(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte("| etext |")) || !bytes.Contains(b, []byte("| 合计 |")) {
		t.Fatalf("输出缺少包或合计 %s", b)
	}
}
