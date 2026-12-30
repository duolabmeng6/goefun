// Command index 从当前构建的导出信息生成公开接口和生产依赖清单。
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type pkg struct {
	ImportPath, Name, Export                 string
	Imports, Deps, TestGoFiles, XTestGoFiles []string
	Module                                   *struct {
		Path string
		Main bool
	}
}

// relativePath 返回包在当前模块内的路径，根包用点号表示。
func (p pkg) relativePath() string {
	if p.ImportPath == p.Module.Path {
		return "."
	}
	return strings.TrimPrefix(p.ImportPath, p.Module.Path+"/")
}

// check 遇到错误时终止生成，防止使用不完整的索引。
func check(err error) {
	if err != nil {
		panic(err)
	}
}

// declaration 恢复迭代器循环中提前返回的匿名结果。编译器可能为它们添加 #rv1 等内部名称。
// 仅处理返回参数，保留源码中的命名结果、常量字符串及结构体标签。
func declaration(obj types.Object, qual types.Qualifier) string {
	s := types.ObjectString(obj, qual)
	f, ok := obj.(*types.Func)
	if !ok || !strings.Contains(s, "(#rv") {
		return s
	}
	results := f.Signature().Results()
	if results.Len() == 0 {
		return s
	}
	names := make([]string, results.Len())
	for i := range names {
		v := results.At(i)
		if !strings.HasPrefix(v.Name(), "#rv") {
			return s
		}
		names[i] = types.TypeString(v.Type(), qual)
	}
	suffix := strings.Join(names, ", ")
	if len(names) > 1 {
		suffix = "(" + suffix + ")"
	}
	return strings.TrimSuffix(s, types.TypeString(results, qual)) + suffix
}

// main 读取编译器导出数据，按包路径生成签名和依赖清单。
func main() {
	out := flag.String("out", "docs", "索引输出目录")
	flag.Parse()
	cmd := exec.Command("go", "list", "-mod=readonly", "-deps", "-export", "-json=ImportPath,Name,Export,Imports,Deps,TestGoFiles,XTestGoFiles,Module", "./...")
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	check(err)
	dec := json.NewDecoder(bytes.NewReader(data))
	all := map[string]pkg{}
	callers := map[string][]string{}
	var paths []string
	for dec.More() {
		var p pkg
		check(dec.Decode(&p))
		all[p.ImportPath] = p
		if p.Module != nil && p.Module.Main {
			paths = append(paths, p.ImportPath)
			for _, i := range p.Imports {
				callers[i] = append(callers[i], p.relativePath())
			}
		}
	}
	sort.Strings(paths)
	imp := importer.ForCompiler(token.NewFileSet(), "gc", func(path string) (io.ReadCloser, error) { return os.Open(all[path].Export) })
	var index, report bytes.Buffer
	fmt.Fprintln(&index, "# 公开接口索引\n\n在 Linux amd64 仓库根目录使用 .go-version 指定版本运行 go run ./internal/cmd/index 更新。按包路径与 Go 名称搜索。")
	fmt.Fprintln(&report, "# 生产依赖清单\n\n由 internal/cmd/index 生成。测试列为测试文件数，调用方仅统计仓内直接导入，不含测试。模块列列出直接与全部外部模块。\n\n| 包 | 测试 | 调用方 | 直接模块 | 全部模块 |\n|---|---:|---|---|---|")
	for _, path := range paths {
		p := all[path]
		name := p.relativePath()
		modules := func(deps []string) string {
			seen := map[string]bool{}
			var names []string
			for _, i := range deps {
				if m := all[i].Module; m != nil && !m.Main && !seen[m.Path] {
					names = append(names, m.Path)
					seen[m.Path] = true
				}
			}
			sort.Strings(names)
			return fmt.Sprintf("%d %s", len(names), strings.Join(names, ", "))
		}
		sort.Strings(callers[path])
		fmt.Fprintf(&report, "| %s | %d | %s | %s | %s |\n", name, len(p.TestGoFiles)+len(p.XTestGoFiles), strings.Join(callers[path], ", "), modules(p.Imports), modules(p.Deps))
		if p.Name == "main" || strings.HasPrefix(name, "internal/") {
			continue
		}
		lib, err := imp.Import(path)
		check(err)
		if lib.Scope().Len() == 0 {
			continue // 根包只提供文档和示例。
		}
		fmt.Fprintf(&index, "\n## %s (%s)\n\n~~~go\n", name, p.Name)
		qual := types.RelativeTo(lib)
		for _, id := range lib.Scope().Names() {
			obj := lib.Scope().Lookup(id)
			if !obj.Exported() {
				continue
			}
			fmt.Fprintln(&index, declaration(obj, qual))
			if typ, ok := obj.(*types.TypeName); ok && !typ.IsAlias() {
				if named, ok := typ.Type().(*types.Named); ok {
					var methods []string
					for j := 0; j < named.NumMethods(); j++ {
						if f := named.Method(j); f.Exported() {
							methods = append(methods, declaration(f, qual))
						}
					}
					sort.Strings(methods)
					for _, s := range methods {
						fmt.Fprintln(&index, s)
					}
				}
			}
		}
		fmt.Fprintln(&index, "~~~")
	}
	check(os.MkdirAll(filepath.Join(*out, "函数手册"), 0755))
	check(os.MkdirAll(filepath.Join(*out, "技术资料"), 0755))
	check(os.WriteFile(filepath.Join(*out, "函数手册", "函数总索引.md"), index.Bytes(), 0644))
	check(os.WriteFile(filepath.Join(*out, "技术资料", "模块依赖关系.md"), report.Bytes(), 0644))
}
