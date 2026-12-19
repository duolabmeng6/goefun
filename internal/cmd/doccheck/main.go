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
	"unicode"
	"unicode/utf8"
)

type source struct {
	Dir, ImportPath, Name                        string
	GoFiles, CgoFiles, TestGoFiles, XTestGoFiles []string
	Module                                       struct{ Path string }
}

type stats struct {
	functions, documented, contracts, public, examples, runnable, tests, covered int
}

type block struct{ line, column int }
type coverage map[string][]block

type evidence struct {
	passed, tests     map[string]bool
	hits, exampleHits coverage
}

var chinese = regexp.MustCompile(`\p{Han}`)

// validDoc 检查注释首词和中文说明，拒绝废弃元数据和误写成转义序列的注释换行。
func validDoc(name, text string) bool {
	head, _, _ := strings.Cut(text, "\n")
	return strings.HasPrefix(head, name+" ") && chinese.MatchString(strings.TrimPrefix(head, name+" ")) &&
		!strings.Contains(text, "易语言对应命令") && !strings.Contains(text, "首次引入版本") &&
		!strings.Contains(text, `\n//`)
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

// hit 判断指定的覆盖率文件中是否有执行过的语句块起点位于函数体内。
func (hits coverage) hit(path string, start, end token.Position) bool {
	for _, b := range hits[path] {
		if (b.line > start.Line || b.line == start.Line && b.column >= start.Column) &&
			(b.line < end.Line || b.line == end.Line && b.column <= end.Column) {
			return true
		}
	}
	return false
}

// checkContracts 校验具名接口的方法注释。嵌入接口的方法以原声明为准。
func checkContracts(f *ast.File, s *stats, problems *[]string) {
	for _, d := range f.Decls {
		decl, ok := d.(*ast.GenDecl)
		if !ok || decl.Tok != token.TYPE {
			continue
		}
		for _, spec := range decl.Specs {
			typ := spec.(*ast.TypeSpec)
			iface, ok := typ.Type.(*ast.InterfaceType)
			if !ok {
				continue
			}
			for _, m := range iface.Methods.List {
				for _, name := range m.Names {
					s.contracts++
					if !validDoc(name.Name, m.Doc.Text()) {
						*problems = append(*problems, "接口方法注释 "+typ.Name.Name+"."+name.Name)
					}
				}
			}
		}
	}
}

// checkTests 核对测试、基准与辅助函数的中文说明，并按 Go 的名称规则检查顶层测试。
func checkTests(f *ast.File, path string, tests map[string]bool, s *stats, problems *[]string) []*doc.Example {
	examples := doc.Examples(f)
	names := map[string]bool{}
	for _, ex := range examples {
		names["Example"+ex.Name] = true
		if !chinese.MatchString(ex.Doc) {
			*problems = append(*problems, "缺少中文场景 Example"+ex.Name)
		}
	}
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		name := fn.Name.Name
		if fn.Recv == nil && names[name] {
			continue
		}
		if !validDoc(name, fn.Doc.Text()) {
			*problems = append(*problems, "测试文件注释 "+name)
		}
		if fn.Recv != nil || !strings.HasPrefix(name, "Test") || name == "TestMain" {
			continue
		}
		first, _ := utf8.DecodeRuneInString(strings.TrimPrefix(name, "Test"))
		if unicode.IsLower(first) {
			continue
		}
		if tests != nil && !tests[path+"."+name] {
			*problems = append(*problems, "没有执行通过记录 "+name)
			continue
		}
		s.tests++
	}
	return examples
}

// inspect 将源码声明与文档、输出断言、测试和覆盖率证据逐项对应。
func inspect(src source, e evidence, listing *catalog) (stats, []string, error) {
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
				examples = append(examples, checkTests(f, src.ImportPath, e.tests, &s, &problems)...)
				continue
			}
			checkContracts(f, &s, &problems)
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
	if listing != nil {
		listing.add(src, fs, files, examples)
	}
	byName := associated(pkg)
	runnable := map[string]bool{}
	attached := map[string]string{}
	for target, list := range byName {
		for _, ex := range list {
			attached[ex.Name] = target
		}
	}
	for _, ex := range examples {
		target, ok := attached[ex.Name]
		switch {
		case !ok:
			problems = append(problems, "示例没有文档入口 Example"+ex.Name)
		case strings.TrimSpace(ex.Output) == "":
			problems = append(problems, "缺少可核对的输出 Example"+ex.Name)
		case e.passed != nil && !e.passed[src.ImportPath+".Example"+ex.Name]:
			problems = append(problems, "没有执行通过记录 Example"+ex.Name)
		default:
			s.runnable++
			runnable[target] = true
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
			if listing != nil {
				if err := listing.record(src, fs, f, byName[name]); err != nil {
					return s, nil, err
				}
			}
			if runnable[name] {
				s.examples++
			} else {
				problems = append(problems, "缺少有效示例 "+name)
			}
		}
		if f.Body == nil {
			continue
		}
		start, end := fs.Position(f.Body.Pos()), fs.Position(f.Body.End())
		path := src.ImportPath + "/" + filepath.Base(start.Filename)
		if public && e.exampleHits != nil && !e.exampleHits.hit(path, start, end) {
			problems = append(problems, "示例未执行到 "+name)
		}
		if e.hits != nil {
			if e.hits.hit(path, start, end) {
				s.covered++
			} else {
				problems = append(problems, "测试未执行到 "+name)
			}
		}
	}
	return s, problems, nil
}

// readPass 收录 go test -json 中实际通过的顶层用例，拒绝失败或跳过的用例与子测试。
func readPass(r io.Reader) (map[string]bool, error) {
	passed := map[string]bool{}
	dec := json.NewDecoder(r)
	for dec.More() {
		var ev struct{ Action, Package, Test string }
		if err := dec.Decode(&ev); err != nil {
			return nil, err
		}
		if ev.Action == "fail" || ev.Action == "skip" && ev.Test != "" {
			return nil, fmt.Errorf("%s %s 检查未通过 (%s)", ev.Package, ev.Test, ev.Action)
		}
		if ev.Action == "pass" && ev.Test != "" && !strings.Contains(ev.Test, "/") {
			passed[ev.Package+"."+ev.Test] = true
		}
	}
	return passed, nil
}

var coverLine = regexp.MustCompile(`^(.+):([0-9]+)\.([0-9]+),[0-9]+\.[0-9]+ [0-9]+ ([0-9]+)$`)

// readHits 按文件提取覆盖率报告中非零的语句块起点。
func readHits(r io.Reader) (coverage, error) {
	hits := coverage{}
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

// load 读取可选的检查证据，未提供路径时返回零值，区别于空报告。
func load[T any](path string, read func(io.Reader) (T, error)) (T, error) {
	var empty T
	if path == "" {
		return empty, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return empty, err
	}
	defer f.Close()
	data, err := read(f)
	if err != nil {
		return empty, fmt.Errorf("%s: %w", path, err)
	}
	return data, nil
}

// run 根据 go list 选中的构建文件检查各包，并将静态清单与本次执行结果分开显示。
func run(out io.Writer, args []string) error {
	flags := flag.NewFlagSet("doccheck", flag.ContinueOnError)
	events := flags.String("events", "", "示例运行的 go test -json 文件")
	cover := flags.String("cover", "", "仅单元测试的覆盖率文件")
	tests := flags.String("tests", "", "单元测试的 go test -json 文件")
	exampleCover := flags.String("example-cover", "", "仅示例的覆盖率文件")
	catalogFile := flags.String("catalog", "", "写入使用示例索引的 Markdown 路径")
	knowledgeFile := flags.String("knowledge", "", "写入函数知识库的 JSON 路径")
	strict := flags.Bool("strict", false, "存在未达标项时返回错误")
	verbose := flags.Bool("v", false, "输出逐项缺口")
	if err := flags.Parse(args); err != nil {
		return err
	}
	var e evidence
	var err error
	if e.passed, err = load(*events, readPass); err != nil {
		return err
	}
	if e.tests, err = load(*tests, readPass); err != nil {
		return err
	}
	if e.hits, err = load(*cover, readHits); err != nil {
		return err
	}
	if e.exampleHits, err = load(*exampleCover, readHits); err != nil {
		return err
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
	var listing *catalog
	if *catalogFile != "" || *knowledgeFile != "" {
		listing = &catalog{}
	}
	var total stats
	gaps := 0
	fmt.Fprintln(out, "| 包 | 具名声明 | 中文注释 | 接口方法 | 公开入口 | 有示例的入口 | 有效示例 | 顶层测试 | 测试触达 |")
	fmt.Fprintln(out, "| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |")
	for dec.More() {
		var src source
		if err := dec.Decode(&src); err != nil {
			return err
		}
		name := src.relativePath()
		s, problems, err := inspect(src, e, listing)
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
		total.contracts += s.contracts
		total.tests += s.tests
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
	if *knowledgeFile != "" {
		if err := listing.saveKnowledge(*knowledgeFile); err != nil {
			return err
		}
	}
	if *catalogFile != "" {
		return listing.save(*catalogFile)
	}
	return nil
}

// row 在没有读入测试报告时用横线标识未测量的列。
func (s stats) row(w io.Writer, name string, measured bool) {
	covered := "—"
	if measured {
		covered = strconv.Itoa(s.covered)
	}
	fmt.Fprintf(w, "| %s | %d | %d | %d | %d | %d | %d | %d | %s |\n", name, s.functions, s.documented, s.contracts, s.public, s.examples, s.runnable, s.tests, covered)
}

// main 将检查错误写入标准错误流，使脚本能据此中止。
func main() {
	if err := run(os.Stdout, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
