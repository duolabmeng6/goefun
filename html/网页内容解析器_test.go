package html_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/html"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// 用 CSS 选择器读取文章标题。
func ExampleNew网页内容解析器() {
	doc := html.New网页内容解析器(`<article><h1>春日</h1></article>`)
	fmt.Println(doc.Find("article h1").Text())
	// Output:
	// 春日
}

// 在已有解析器中载入一段 HTML。
func ExampleE网页内容解析器_E解析() {
	var p html.E网页内容解析器
	p.E解析("<p>第一段</p>")
	fmt.Println(p.Document.Find("p").Text())
	// Output:
	// 第一段
}

// TestNew网页内容解析器 检查多个元素和缺失的选择器。
func TestNew网页内容解析器(t *testing.T) {
	doc := html.New网页内容解析器(`<ul><li>甲</li><li>乙</li></ul>`)
	testcheck.Equal(t, doc.Find("li").Length(), 2)
	testcheck.Equal(t, doc.Find("a").Length(), 0)
}

// TestE网页内容解析器_E解析 重复解析后应返回接收者并替换旧文档。
func TestE网页内容解析器_E解析(t *testing.T) {
	var p html.E网页内容解析器
	p.E解析("<a>old</a>")
	if p.E解析("<b>new</b>") != &p || p.Document.Find("a").Length() != 0 || p.Document.Find("b").Text() != "new" {
		t.Fatal("未替换旧文档")
	}
}
