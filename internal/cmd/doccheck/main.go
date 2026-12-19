// Command doccheck 用 Go 文档解析器核对函数注释、示例归属和实际测试结果。
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type source struct {
	Dir, ImportPath, Name                        string
	GoFiles, CgoFiles, TestGoFiles, XTestGoFiles []string
	Module                                       struct{ Path string }
}

type stats struct {
	functions, documented, public, examples, runnable, covered int
}

type block struct{ line, column int }
type evidence struct {
	passed map[string]bool
	hits   map[string][]block
}

var chinese = regexp.MustCompile(`\p{Han}`)

// validDoc 检查注释首词、中文说明和不再维护的元数据。
func validDoc(name, text string) bool {
	head, _, _ := strings.Cut(text, "\n")
	return strings.HasPrefix(head, name+" ") && chinese.MatchString(strings.TrimPrefix(head, name+" ")) &&
		!strings.Contains(text, "易语言对应命令") && !strings.Contains(text, "首次引入版本")
}

// associated 按 go/doc 的实际归属收集示例，兼顾归入类型的构造函数。
func associated(p *doc.Package) map[string][]*doc.Example {
	result := map[string][]*doc.Example{"": p.Examples}
	for _, f := range p.Funcs {
		result[f.Name] = f.Examples
	}
	for _, t := range p.Types {
		result[t.Name] = t.Examples
		for _, f := range t.Funcs {
			result[f.Name] = f.Examples
		}
		for _, f := range t.Methods {
			result[t.Name+"_"+f.Name] = f.Examples
		}
	}
	return result
}

// receiver 提取指针或泛型接收者的声明名。
func receiver(x ast.Expr) string {
	switch n := x.(type) {
	case *ast.StarExpr:
		return receiver(n.X)
	case *ast.IndexExpr:
		return receiver(n.X)
	case *ast.IndexListExpr:
		return receiver(n.X)
	case *ast.Ident:
		return n.Name
	default:
		panic("无法识别的方法接收者")
	}
}

// hit 判断仅运行 Test 时是否有执行过的语句位于函数体中。
func (e evidence) hit(path string, start, end token.Position) bool {
	for _, b := range e.hits[path] {
		if (b.line > start.Line || b.line == start.Line && b.column >= start.Column) &&
			(b.line < end.Line || b.line == end.Line && b.column <= end.Column) {
			return true
		}
	}
	return false
}

// inspect 将源码声明与文档、输出断言、测试和覆盖率证据逐项对应。
func inspect(src source, e evidence) (stats, []string, error) {
	fs := token.NewFileSet()
	var files []*ast.File
	var funcs []*ast.FuncDecl
	var examples []*doc.Example
	var problems []string
	var s stats
	for _, group := range [][]string{src.GoFiles, src.CgoFiles, src.TestGoFiles, src.XTestGoFiles} {
		for _, name := range group {
			f, err := parser.ParseFile(fs, filepath.Join(src.Dir, name), nil, parser.ParseComments)
			if err != nil {
				return s, nil, err
			}
			files = append(files, f)
			if strings.HasSuffix(name, "_test.go") {
				examples = append(examples, doc.Examples(f)...)
				continue
			}
			for _, d := range f.Decls {
				if fn, ok := d.(*ast.FuncDecl); ok {
					funcs = append(funcs, fn)
				}
			}
		}
	}
	pkg, err := doc.NewFromFiles(fs, files, src.ImportPath, doc.PreserveAST)
	if err != nil {
		return s, nil, err
	}
	byName := associated(pkg)
	runnable := map[string]bool{}
	for target, list := range byName {
		for _, ex := range list {
			if strings.TrimSpace(ex.Output) == "" {
				continue
			}
			if e.passed != nil && !e.passed[src.ImportPath+".Example"+ex.Name] {
				continue
			}
			runnable[target] = true
		}
	}
	attached := map[string]bool{}
	for _, list := range byName {
		for _, ex := range list {
			attached[ex.Name] = true
		}
	}
	for _, ex := range examples {
		switch {
		case !attached[ex.Name]:
			problems = append(problems, "示例没有文档入口 Example"+ex.Name)
		case strings.TrimSpace(ex.Output) == "":
			problems = append(problems, "缺少可核对的输出 Example"+ex.Name)
		case e.passed != nil && !e.passed[src.ImportPath+".Example"+ex.Name]:
			problems = append(problems, "没有执行通过记录 Example"+ex.Name)
		default:
			s.runnable++
		}
	}
	for _, f := range funcs {
		s.functions++
		name := f.Name.Name
		public := f.Name.IsExported() && src.Name != "main"
		if f.Recv != nil {
			r := receiver(f.Recv.List[0].Type)
			public = public && ast.IsExported(r)
			name = r + "_" + name
		}
		if validDoc(f.Name.Name, f.Doc.Text()) {
			s.documented++
		} else {
			problems = append(problems, "注释 "+name)
		}
		if public {
			s.public++
			if runnable[name] {
				s.examples++
			} else {
				problems = append(problems, "缺少有效示例 "+name)
			}
		}
		if e.hits != nil && f.Body != nil {
			start, end := fs.Position(f.Body.Pos()), fs.Position(f.Body.End())
			if e.hit(src.ImportPath+"/"+filepath.Base(start.Filename), start, end) {
				s.covered++
			} else {
				problems = append(problems, "测试未执行到 "+name)
			}
		}
	}
	return s, problems, nil
}

// readPass 只收录 go test -json 中实际通过的顶层示例。
func readPass(r io.Reader) (map[string]bool, error) {
	passed := map[string]bool{}
	dec := json.NewDecoder(r)
	for dec.More() {
		var ev struct{ Action, Package, Test string }
		if err := dec.Decode(&ev); err != nil {
			return nil, err
		}
		if ev.Action == "pass" && strings.HasPrefix(ev.Test, "Example") {
			passed[ev.Package+"."+ev.Test] = true
		}
	}
	return passed, nil
}

var coverLine = regexp.MustCompile(`^(.+):([0-9]+)\.([0-9]+),[0-9]+\.[0-9]+ [0-9]+ ([0-9]+)$`)

// readHits 按文件提取覆盖率报告中非零的语句块起点。
func readHits(r io.Reader) (map[string][]block, error) {
	hits := map[string][]block{}
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "mode: ") {
			continue
		}
		m := coverLine.FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("无法解析覆盖率行 %q", line)
		}
		if m[4] == "0" {
			continue
		}
		l, err := strconv.Atoi(m[2])
		if err != nil {
			return nil, err
		}
		c, err := strconv.Atoi(m[3])
		if err != nil {
			return nil, err
		}
		hits[m[1]] = append(hits[m[1]], block{l, c})
	}
	return hits, scanner.Err()
}

// run 根据 go list 选中的构建文件检查各包，并将静态清单与本次执行结果分开显示。
func run(out io.Writer, args []string) error {
	flags := flag.NewFlagSet("doccheck", flag.ContinueOnError)
	events := flags.String("events", "", "示例运行的 go test -json 文件")
	cover := flags.String("cover", "", "仅单元测试的覆盖率文件")
	strict := flags.Bool("strict", false, "存在未达标项时返回错误")
	verbose := flags.Bool("v", false, "输出逐项缺口")
	if err := flags.Parse(args); err != nil {
		return err
	}
	var e evidence
	if *events != "" {
		f, err := os.Open(*events)
		if err != nil {
			return err
		}
		defer f.Close()
		e.passed, err = readPass(f)
		if err != nil {
			return err
		}
	}
	if *cover != "" {
		f, err := os.Open(*cover)
		if err != nil {
			return err
		}
		defer f.Close()
		e.hits, err = readHits(f)
		if err != nil {
			return err
		}
	}
	patterns := flags.Args()
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	cmd := exec.Command("go", append([]string{"list", "-mod=readonly", "-json=Dir,ImportPath,Name,GoFiles,CgoFiles,TestGoFiles,XTestGoFiles,Module"}, patterns...)...)
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	var total stats
	gaps := 0
	fmt.Fprintln(out, "| 包 | 具名声明 | 中文注释 | 公开入口 | 有示例的入口 | 有效示例 | 测试触达 |")
	fmt.Fprintln(out, "| --- | ---: | ---: | ---: | ---: | ---: | ---: |")
	for dec.More() {
		var src source
		if err := dec.Decode(&src); err != nil {
			return err
		}
		name := strings.TrimPrefix(src.ImportPath, src.Module.Path+"/")
		if src.ImportPath == src.Module.Path {
			name = "."
		}
		s, problems, err := inspect(src, e)
		if err != nil {
			return err
		}
		if *verbose {
			for _, p := range problems {
				fmt.Fprintln(os.Stderr, name, p)
			}
		}
		gaps += len(problems)
		s.row(out, name, e.hits != nil)
		total.functions += s.functions
		total.documented += s.documented
		total.public += s.public
		total.examples += s.examples
		total.runnable += s.runnable
		total.covered += s.covered
	}
	total.row(out, "合计", e.hits != nil)
	if total.functions == 0 && total.runnable == 0 {
		return fmt.Errorf("没有找到声明或示例")
	}
	if *strict && gaps > 0 {
		return fmt.Errorf("存在 %d 项文档或验证缺口，请使用 -v 查看详情", gaps)
	}
	return nil
}

// row 在没有读入测试报告时用横线标识未测量的列。
func (s stats) row(w io.Writer, name string, measured bool) {
	covered := "—"
	if measured {
		covered = strconv.Itoa(s.covered)
	}
	fmt.Fprintf(w, "| %s | %d | %d | %d | %d | %d | %s |\n", name, s.functions, s.documented, s.public, s.examples, s.runnable, covered)
}

// main 将检查错误写入标准错误流，使脚本能据此中止。
func main() {
	if err := run(os.Stdout, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
