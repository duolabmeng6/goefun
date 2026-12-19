package webContentParser_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/webContentParser"
)

// 用 CSS 选择器读取文章标题。
func ExampleNew网页内容解析器() {
	doc := webContentParser.New网页内容解析器(`<article><h1>春日</h1></article>`)
	fmt.Println(doc.Find("article h1").Text())
	// Output:
	// 春日
}

// 在已有解析器中载入一段 HTML。
func ExampleE网页内容解析器_E解析() {
	var p webContentParser.E网页内容解析器
	p.E解析("<p>第一段</p>")
	fmt.Println(p.Document.Find("p").Text())
	// Output:
	// 第一段
}

// TestNew网页内容解析器 检查多个元素和缺失的选择器。
func TestNew网页内容解析器(t *testing.T) {
	doc := webContentParser.New网页内容解析器(`<ul><li>甲</li><li>乙</li></ul>`)
	if got := doc.Find("li").Length(); got != 2 {
		t.Errorf("得到 %v，期望 %v", got, 2)
	}
	if got := doc.Find("a").Length(); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestE网页内容解析器_E解析 重复解析后应返回接收者并替换旧文档。
func TestE网页内容解析器_E解析(t *testing.T) {
	var p webContentParser.E网页内容解析器
	p.E解析("<a>old</a>")
	if p.E解析("<b>new</b>") != &p || p.Document.Find("a").Length() != 0 || p.Document.Find("b").Text() != "new" {
		t.Fatal("未替换旧文档")
	}
}
