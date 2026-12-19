// Package webContentParser 使用 CSS 选择器从 HTML 文本提取网页内容。
package webContentParser

import (
	"github.com/PuerkitoBio/goquery"
	"strings"
)

// E网页内容解析器 用于解析 HTML 文本的工具类型，封装 goquery.Document。
type E网页内容解析器 struct {
	Document *goquery.Document
}

// New网页内容解析器 从 HTML 文本构建可按 CSS 选择器查询的 goquery 文档。函数只解析输入字符串，不下载页面。
func New网页内容解析器(html string) *goquery.Document {
	obj := new(E网页内容解析器).E解析(html).Document
	return obj
}

// E解析 将 HTML 文本解析为新文档，替换原 Document 并返回接收者。函数忽略底层解析错误。
func (this *E网页内容解析器) E解析(html string) *E网页内容解析器 {
	this.Document, _ = goquery.NewDocumentFromReader(strings.NewReader(html))
	return this
}
