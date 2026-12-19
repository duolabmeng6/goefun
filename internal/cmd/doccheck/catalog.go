package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/doc"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// catalog 按包保存导航和示例源码链接，所有包检查结束后再写入文件。
type catalog struct {
	links     []string
	sections  bytes.Buffer
	locations map[string]token.Position
	entries   []entry
	domains   map[string]string
}

// relativePath 返回包相对模块根目录的路径，根包记作点号。
func (src source) relativePath() string {
	if src.ImportPath == src.Module.Path {
		return "."
	}
	return strings.TrimPrefix(src.ImportPath, src.Module.Path+"/")
}

// add 按示例名排序并定位到声明首行，整个文件作为示例时也指向函数定义。
func (c *catalog) add(src source, fs *token.FileSet, files []*ast.File, examples []*doc.Example) {
	if src.relativePath() == "core" {
		c.domains = coreDomains(src, fs, files)
	}
	if strings.HasPrefix(src.relativePath(), "internal/") {
		return
	}
	locations := map[string]token.Position{}
	for _, file := range files {
		for _, d := range file.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Example") {
				locations[fn.Name.Name] = fs.Position(fn.Pos())
			}
		}
	}
	c.locations = locations
	if len(examples) == 0 {
		return
	}
	label := src.relativePath()
	if label == "." {
		label = "根包"
	}
	anchor := strings.ToLower(strings.ReplaceAll(label, "/", ""))
	c.links = append(c.links, fmt.Sprintf("[%s](#%s)", label, anchor))
	fmt.Fprintf(&c.sections, "\n## [%s](../../%s/)\n\n", label, src.relativePath())
	fmt.Fprintln(&c.sections, "| 示例源码 | 使用场景 | 运行环境 |")
	fmt.Fprintln(&c.sections, "| --- | --- | --- |")
	sort.Slice(examples, func(i, j int) bool { return examples[i].Name < examples[j].Name })
	escape := strings.NewReplacer("%", "%25", " ", "%20", "(", "%28", ")", "%29", "#", "%23")
	for _, ex := range examples {
		name := "Example" + ex.Name
		pos := locations[name]
		path := filepath.ToSlash(filepath.Join(src.relativePath(), filepath.Base(pos.Filename)))
		path = escape.Replace(path)
		scenario := strings.ReplaceAll(strings.Join(strings.Fields(ex.Doc), " "), "|", "\\|")
		mode := "独立程序"
		if ex.Play == nil {
			mode = "包内测试"
		}
		fmt.Fprintf(&c.sections, "| [`%s`](../../%s#L%d) | %s | %s |\n", name, path, pos.Line, scenario, mode)
	}
}

// save 输出能直接跳转到源码的中文手册，文件位置约定为 docs/函数手册 下。
func (c *catalog) save(path string) error {
	var out bytes.Buffer
	fmt.Fprintln(&out, "# 使用示例索引")
	fmt.Fprintln(&out, "\n点击示例名查看当前分支的源码和预期输出。点击包名标题查看当前目录。")
	fmt.Fprintln(&out, "\n在仓库根目录运行指定示例，例如将中文留言写到临时文件，再读回验证。")
	fmt.Fprintln(&out, "\n```sh\ngo test -count=1 -v ./core -run '^ExampleE写到文件$'\n```")
	fmt.Fprintln(&out, "\n换成表中的完整示例名和包路径即可运行其他示例。根包路径用 `.`。")
	fmt.Fprintln(&out, "\n- **独立程序** 表示 go/doc 能提取独立的 main 程序。文件、进程和网络等操作仍受运行环境限制。")
	fmt.Fprintln(&out, "- **包内测试** 使用未导出字段或本地测试辅助代码，请在仓库内用 go test 运行。")
	fmt.Fprintln(&out, "\n本页由 [doccheck](../../internal/cmd/doccheck/) 生成。参见[函数总索引](函数总索引.md)和[验收报告](../技术资料/函数文档质量报告.md)。")
	fmt.Fprintln(&out, "\n## 按包查找")
	fmt.Fprintln(&out, "\n"+strings.Join(c.links, " · "))
	out.Write(c.sections.Bytes())
	return os.WriteFile(path, out.Bytes(), 0644)
}
