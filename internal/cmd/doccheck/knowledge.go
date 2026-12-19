package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/doc"
	"go/format"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// entry 使用完整导入路径、接收者和名称标识声明。同名的服务扩展不能替代核心入口。
type entry struct {
	Import    string   `json:"导入路径"`
	Package   string   `json:"包名"`
	Domain    string   `json:"领域包"`
	Receiver  string   `json:"接收者,omitempty"`
	Name      string   `json:"名称"`
	Term      string   `json:"检索词"`
	Signature string   `json:"签名"`
	Brief     string   `json:"说明"`
	Core      string   `json:"核心入口,omitempty"`
	Location  string   `json:"源码"`
	Examples  []sample `json:"示例"`
}

type sample struct {
	Name       string `json:"名称"`
	Scenario   string `json:"场景"`
	Location   string `json:"源码"`
	Standalone bool   `json:"可独立运行"`
}

// locate 用相对仓库根目录的路径标记声明，避免泄露本机目录。
func (src source) locate(pos token.Position) string {
	return fmt.Sprintf("%s#L%d", filepath.ToSlash(filepath.Join(src.relativePath(), filepath.Base(pos.Filename))), pos.Line)
}

// coreDomains 从生成代码中的同名调用和类型别名识别领域包，忽略测试里的同名引用。
func coreDomains(src source, fs *token.FileSet, files []*ast.File) map[string]string {
	domains := make(map[string]string)
	for _, f := range files {
		if strings.HasSuffix(fs.Position(f.Pos()).Filename, "_test.go") {
			continue
		}
		imports := map[string]string{}
		for _, spec := range f.Imports {
			path, _ := strconv.Unquote(spec.Path.Value)
			if domain, ok := strings.CutPrefix(path, src.Module.Path+"/"); ok {
				name := filepath.Base(domain)
				if spec.Name != nil {
					name = spec.Name.Name
				}
				imports[name] = domain
			}
		}
		record := func(name string, expr ast.Expr) {
			sel, ok := expr.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != name {
				return
			}
			if pkg, ok := sel.X.(*ast.Ident); ok && imports[pkg.Name] != "" {
				domains[name] = imports[pkg.Name]
			}
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					if typ, ok := spec.(*ast.TypeSpec); ok && typ.Assign.IsValid() {
						record(typ.Name.Name, typ.Type)
					}
				}
			case *ast.FuncDecl:
				if d.Recv == nil && d.Body != nil {
					ast.Inspect(d.Body, func(n ast.Node) bool {
						if call, ok := n.(*ast.CallExpr); ok {
							record(d.Name.Name, call.Fun)
						}
						return true
					})
				}
			}
		}
	}
	return domains
}

// record 保留真实的泛型、参数和接收者签名，只关联 go/doc 归到这个声明的示例。
func (c *catalog) record(src source, fs *token.FileSet, f *ast.FuncDecl, examples []*doc.Example) error {
	if strings.HasPrefix(src.relativePath(), "internal/") {
		return nil
	}
	var signature bytes.Buffer
	if err := format.Node(&signature, fs, &ast.FuncDecl{Recv: f.Recv, Name: f.Name, Type: f.Type}); err != nil {
		return err
	}
	name := f.Name.Name
	brief, _, _ := strings.Cut(f.Doc.Text(), "\n")
	item := entry{Import: src.ImportPath, Package: src.Name, Domain: src.relativePath(), Name: name, Term: name,
		Signature: signature.String(), Brief: brief, Location: src.locate(fs.Position(f.Pos()))}
	if f.Recv != nil {
		item.Receiver = receiver(f.Recv.List[0].Type)
	}
	if term, ok := strings.CutPrefix(name, "E"); ok {
		if r, _ := utf8.DecodeRuneInString(term); unicode.Is(unicode.Han, r) {
			item.Term = term
		}
	}
	for _, ex := range examples {
		if strings.TrimSpace(ex.Output) == "" {
			continue
		}
		fn := "Example" + ex.Name
		item.Examples = append(item.Examples, sample{fn, strings.Join(strings.Fields(ex.Doc), " "), src.locate(c.locations[fn]), ex.Play != nil})
	}
	sort.Slice(item.Examples, func(i, j int) bool { return item.Examples[i].Name < item.Examples[j].Name })
	c.entries = append(c.entries, item)
	return nil
}

// saveKnowledge 在扫描所有包后匹配统一入口，按固定次序输出每行一条记录的 JSON 数组。
func (c *catalog) saveKnowledge(path string) error {
	sort.Slice(c.entries, func(i, j int) bool {
		a, b := c.entries[i], c.entries[j]
		if a.Import != b.Import {
			return a.Import < b.Import
		}
		if a.Receiver != b.Receiver {
			return a.Receiver < b.Receiver
		}
		return a.Name < b.Name
	})
	var out bytes.Buffer
	out.WriteString("[\n")
	for i, item := range c.entries {
		key, symbol := item.Name, item.Name
		if item.Receiver != "" {
			key, symbol = item.Receiver, item.Receiver+"."+item.Name
		}
		domain := c.domains[key]
		if domain != "" && (item.Domain == "core" || item.Domain == domain) {
			item.Domain, item.Core = domain, "core."+symbol
		}
		data, err := json.Marshal(item)
		if err != nil {
			return err
		}
		if i > 0 {
			out.WriteString(",\n")
		}
		out.Write(data)
	}
	out.WriteString("\n]\n")
	return os.WriteFile(path, out.Bytes(), 0644)
}
