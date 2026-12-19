package main

import (
	"bytes"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestValidDoc 检查名称边界、中文说明、换行和废弃元数据的过滤。
func TestValidDoc(t *testing.T) {
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"Read 读取当前配置。", true},
		{"Reader 读取配置。", false},
		{"Read reads.", false},
		{"Read 读取配置。\n易语言对应命令：读", false},
		{"Read 读取配置。\n首次引入版本 v2", false},
		{"Read 读取配置。\n\n读取失败时返回错误。", true},
		{`Read 以 \n 分隔各行。`, true},
		{`Read 读取配置。\n// 读取失败时返回错误。`, false},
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
// 创建整数列表。
func ExampleNew() {
 println(1)
 // Output: 1
}
// 观察空列表的长度。
func ExampleList_Size_empty() {
 println(0)
 // Output: 0
}
// 演示缺少断言。
func ExampleNew_compile() {}
// 演示错误的命名。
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
	s, problems, err := inspect(src, evidence{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if s.public != 2 || s.documented != 3 || s.examples != 2 || s.runnable != 2 || len(problems) != 2 {
		t.Fatalf("统计 %+v，缺口 %v", s, problems)
	}
	s, problems, err = inspect(src, evidence{passed: map[string]bool{"example.com/list.ExampleNew": true}}, nil)
	if err != nil || s.examples != 1 || len(problems) != 4 {
		t.Fatalf("核对执行记录 %+v，缺口 %v，错误 %v", s, problems, err)
	}
}

// TestEvidence 确认只认通过的示例和有命中的语句块。
func TestEvidence(t *testing.T) {
	events := `{"Package":"p","Test":"ExampleX","Action":"pass"}
{"Package":"p","Test":"TestY/child","Action":"pass"}
{"Package":"q","Test":"TestX","Action":"pass"}`
	passed, err := readPass(strings.NewReader(events))
	if err != nil || len(passed) != 2 || !passed["p.ExampleX"] || !passed["q.TestX"] {
		t.Fatalf("解析结果 %v，错误 %v", passed, err)
	}
	for _, event := range []string{
		`{"Package":"p","Test":"TestY/child","Action":"skip"}`,
		`{"Package":"q","Test":"ExampleZ","Action":"fail"}`,
	} {
		if _, err := readPass(strings.NewReader(event)); err == nil {
			t.Errorf("不应接受 %s", event)
		}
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
	if err := run(&b, []string{"-strict", "../../../text"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "| text |") {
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
		e := coverage{"p/file.go": {tc.b}}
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
	defer func() { os.Args, os.Stdout = args, stdout }()
	os.Args, os.Stdout = []string{"doccheck", "-strict", "../../../text"}, out
	main()
	os.Stdout = stdout
	if err = out.Close(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte("| text |")) || !bytes.Contains(b, []byte("| 合计 |")) {
		t.Fatalf("输出缺少包或合计 %s", b)
	}
}

// TestInspectGaps 区分接口、示例、辅助函数及测试各自的要求，禁止混用两次运行的覆盖率。
func TestInspectGaps(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"demo.go": `package demo
type Reader interface {
 // Read 读取数据。
 Read()
 Close()
}
// Open 打开数据。
func Open() int { return 1 }
`,
		"demo_test.go": `package demo
func ExampleOpen() {
 println(Open())
 // Output: 1
}
// TestOpen 读取一个整数。
func TestOpen() {}
// TestMain 准备环境。
func TestMain() {}
// Testhelper 生成测试数据。
func Testhelper() {}
func missing() {}
`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	src := source{Dir: dir, ImportPath: "demo", Name: "demo", GoFiles: []string{"demo.go"}, TestGoFiles: []string{"demo_test.go"}}
	hit := coverage{"demo/demo.go": {{8, 17}}}
	ev := evidence{passed: map[string]bool{"demo.ExampleOpen": true}, tests: map[string]bool{}, hits: hit, exampleHits: coverage{}}
	got, problems, err := inspect(src, ev, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.contracts != 2 || got.covered != 1 || got.tests != 0 || got.runnable != 1 {
		t.Errorf("统计错误 %+v", got)
	}
	missing := []string{"接口方法注释 Reader.Close", "缺少中文场景 ExampleOpen", "没有执行通过记录 TestOpen", "测试文件注释 missing", "示例未执行到 Open"}
	if strings.Join(problems, "\n") != strings.Join(missing, "\n") {
		t.Fatalf("缺口 %v，期望 %v", problems, missing)
	}
	ev.tests["demo.TestOpen"] = true
	ev.hits, ev.exampleHits = coverage{}, hit
	got, problems, err = inspect(src, ev, nil)
	if err != nil || got.tests != 1 || got.covered != 0 || len(problems) != 4 || problems[3] != "测试未执行到 Open" {
		t.Fatalf("独立覆盖率统计 %+v，缺口 %v，错误 %v", got, problems, err)
	}
}

// TestRunMissingEvidence 区分省略、空白、损坏和不存在的执行记录。
func TestRunMissingEvidence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results")
	for _, tc := range []struct{ option, content, want string }{
		{"-tests", "", "文档或验证缺口"}, {"-events", "{", path}, {"-cover", "invalid", "覆盖率行"}, {"-example-cover", "", "文档或验证缺口"},
	} {
		if err := os.WriteFile(path, []byte(tc.content), 0600); err != nil {
			t.Fatal(err)
		}
		err := run(&bytes.Buffer{}, []string{"-strict", tc.option, path, "../../../text"})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("选项 %s 得到 %v，期望包含 %s", tc.option, err, tc.want)
		}
	}
	if _, err := load(path+".absent", readPass); !os.IsNotExist(err) {
		t.Errorf("缺失文件得到 %v", err)
	}
}

// TestCatalog 校验根包、独立程序及需要本地样本的示例，逐条比对链接指向的源码行。
func TestCatalog(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "使用示例索引.md")
	args := []string{"-strict", "-catalog", path, "../../..", "../../../core", "../../../ip"}
	if err := run(&bytes.Buffer{}, args); err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(contents)
	for _, want := range []string{"[根包](#根包)", "[core](#core)", "[ip](#ip)", "[`ExampleE写到文件`]", "[`ExampleE获取本机ip`]"} {
		if !strings.Contains(text, want) {
			t.Errorf("示例索引中缺少 %s", want)
		}
	}
	var external, local bool
	for _, line := range strings.Split(text, "\n") {
		name, link, ok := strings.Cut(line, "`](../../")
		if !ok {
			continue
		}
		name = strings.TrimPrefix(name, "| [`")
		file, rest, ok := strings.Cut(link, "#L")
		if !ok {
			t.Fatalf("缺少源码行 %s", line)
		}
		number, _, _ := strings.Cut(rest, ")")
		n, err := strconv.Atoi(number)
		if err != nil {
			t.Fatal(err)
		}
		src, err := os.ReadFile(filepath.Join("../../..", file))
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(src), "\n")
		if n < 1 || n > len(lines) || !strings.HasPrefix(lines[n-1], "func "+name+"(") {
			t.Errorf("链接未指向声明 %s", line)
		}
		if name == "ExampleE写到文件" {
			external = strings.Contains(line, "| 独立程序 |")
		}
		if name == "ExampleE获取本机ip" {
			local = strings.Contains(line, "| 包内测试 |")
		}
	}
	if !external || !local {
		t.Error("未正确区分独立程序和包内测试")
	}
}
