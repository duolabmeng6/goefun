package main

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRelativePath 对照模块根路径与多级包路径在索引中的写法。
func TestRelativePath(t *testing.T) {
	var p pkg
	p.Module = &struct {
		Path string
		Main bool
	}{Path: "example.com/demo", Main: true}
	for suffix, want := range map[string]string{"": ".", "/a/b": "a/b"} {
		p.ImportPath = p.Module.Path + suffix
		if got := p.relativePath(); got != want {
			t.Errorf("路径 %q 得到 %q，期望 %q", p.ImportPath, got, want)
		}
	}
}

// TestCheck 对于生成错误，停止处理并保留原错误对象。
func TestCheck(t *testing.T) {
	check(nil)
	err := errors.New("导出数据缺失")
	defer func() {
		if got := recover(); got != err {
			t.Errorf("中止原因 %v，期望 %v", got, err)
		}
	}()
	check(err)
}

// TestIndexCommand 在独立模块中验证公开符号的可见性、调用关系及实际输出目录。
func TestIndexCommand(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")
	for file, body := range map[string]string{
		"go.mod":       "module example.com/demo\n\ngo 1.23\n",
		"demo.go":      "package demo\nimport \"example.com/demo/data\"\nfunc Read() data.Value{return data.Value{}}\n",
		"demo_test.go": "package demo\n",
		"range.go": `package demo
import "strings"
type List string
func (v List) First() string {
	for s := range strings.Lines(string(v)) { return s }
	return ""
}
func ReadPair(v string) (string, bool) {
	for s := range strings.Lines(v) { return s, true }
	return "", false
}
func Named() (line string, ok bool) { return }
`,
		"data/value.go": "package data\ntype Value struct{}\nfunc (Value) Name() string{return \"ok\"}\nfunc hidden(){}\n",
	} {
		p := filepath.Join(root, file)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(root)
	args, flags := os.Args, flag.CommandLine
	defer func() { os.Args, flag.CommandLine = args, flags }()
	os.Args = []string{"index", "-out", "result"}
	flag.CommandLine = flag.NewFlagSet("index", flag.ContinueOnError)
	main()
	index, err := os.ReadFile(filepath.Join(root, "result", "函数手册", "函数总索引.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(index)
	for _, expect := range []string{"## . (demo)", "## data (data)", "func Read()", "type Value struct", "(Value).Name() string", "(List).First() string", "ReadPair(v string) (string, bool)", "Named() (line string, ok bool)"} {
		if !strings.Contains(text, expect) {
			t.Errorf("公开接口缺少 %q，实际内容为 %s", expect, text)
		}
	}
	if strings.Contains(text, "hidden") {
		t.Error("索引不应暴露内部函数")
	}
	report, err := os.ReadFile(filepath.Join(root, "result", "技术资料", "模块依赖关系.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, expect := range []string{"| . | 1 |  |", "| data | 0 | . |"} {
		if !strings.Contains(string(report), expect) {
			t.Errorf("依赖报告缺少 %q，实际内容为 %s", expect, report)
		}
	}
}
