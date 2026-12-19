package ecore_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/ecore"
)

// 拼接多段相对路径。
func ExampleE路径合并() {
	fmt.Println(ecore.E路径合并("图片", "", "头像.png"))
	// Output:
	// 图片/头像.png
}

// 保留文件名中属于版本号的点。
func ExampleE文件取文件名() {
	fmt.Println(ecore.E文件取文件名("下载/手册.v2.pdf", false))
	// Output:
	// 手册.v2
}

// 拼接时消去中间的上级目录。
func ExampleE文件路径合并处理() {
	fmt.Println(ecore.E文件路径合并处理("a/b", "../c"))
	// Output:
	// a/c
}

// 取文件所在的目录。
func ExampleE文件取父目录() {
	fmt.Println(ecore.E文件取父目录("文档/入门.md"))
	// Output:
	// 文档
}

// 取压缩文件的最后一段扩展名。
func ExampleE文件取扩展名() {
	fmt.Println(ecore.E文件取扩展名("备份.tar.gz"))
	// Output:
	// .gz
}

// 取清理后的上层路径。
func ExampleE路径取目录() {
	fmt.Println(ecore.E路径取目录("/a//b/c"))
	// Output:
	// /a/b
}

// 取末尾带斜线的目录名。
func ExampleE路径取基本部分() {
	fmt.Println(ecore.E路径取基本部分("文档/教程/"))
	// Output:
	// 教程
}

// 以斜线连接资源路径。
func ExampleE路径连接() {
	fmt.Println(ecore.E路径连接("/图片", "头像.png"))
	// Output:
	// /图片/头像.png
}

// 简化带有相对目录的路径。
func ExampleE路径清理() {
	fmt.Println(ecore.E路径清理("a//b/../c"))
	// Output:
	// a/c
}

// 保留扩展名中的点号和大小写。
func ExampleE路径取扩展名() {
	fmt.Println(ecore.E路径取扩展名("目录/图片.JPG"))
	// Output:
	// .JPG
}

// 识别以根目录开头的路径。
func ExampleE路径是否为绝对路径() {
	fmt.Println(ecore.E路径是否为绝对路径("/var/log"))
	// Output:
	// true
}

// 匹配一层目录下的文本文件。
func ExampleE路径是否匹配() {
	fmt.Println(ecore.E路径是否匹配("文章/*.txt", "文章/目录.txt"))
	// Output:
	// true <nil>
}

// TestE路径合并 核对拼接多段相对路径。
func TestE路径合并(t *testing.T) {
	if got := ecore.E路径合并(); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := ecore.E路径合并("图片", "", "头像.png"); got != "图片/头像.png" {
		t.Errorf("得到 %v，期望 %v", got, "图片/头像.png")
	}
}

// TestE文件取文件名 核对保留文件名中属于版本号的点。
func TestE文件取文件名(t *testing.T) {
	if got := ecore.E文件取文件名("a/b.tar.gz", true); got != "b.tar.gz" {
		t.Errorf("得到 %v，期望 %v", got, "b.tar.gz")
	}
	if got := ecore.E文件取文件名("下载/手册.v2.pdf", false); got != "手册.v2" {
		t.Errorf("得到 %v，期望 %v", got, "手册.v2")
	}
}

// TestE文件路径合并处理 核对拼接时消去中间的上级目录。
func TestE文件路径合并处理(t *testing.T) {
	if got := ecore.E文件路径合并处理("", ""); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := ecore.E文件路径合并处理("a/b", "../c"); got != "a/c" {
		t.Errorf("得到 %v，期望 %v", got, "a/c")
	}
}

// TestE文件取父目录 核对取文件所在的目录。
func TestE文件取父目录(t *testing.T) {
	if got := ecore.E文件取父目录("a.txt"); got != "." {
		t.Errorf("得到 %v，期望 %v", got, ".")
	}
	if got := ecore.E文件取父目录("文档/入门.md"); got != "文档" {
		t.Errorf("得到 %v，期望 %v", got, "文档")
	}
}

// TestE文件取扩展名 核对取压缩文件的最后一段扩展名。
func TestE文件取扩展名(t *testing.T) {
	if got := ecore.E文件取扩展名("v1.0/目录"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := ecore.E文件取扩展名("备份.tar.gz"); got != ".gz" {
		t.Errorf("得到 %v，期望 %v", got, ".gz")
	}
}

// TestE路径取目录 核对取清理后的上层路径。
func TestE路径取目录(t *testing.T) {
	if got := ecore.E路径取目录(""); got != "." {
		t.Errorf("得到 %v，期望 %v", got, ".")
	}
	if got := ecore.E路径取目录("/a//b/c"); got != "/a/b" {
		t.Errorf("得到 %v，期望 %v", got, "/a/b")
	}
}

// TestE路径取基本部分 核对取末尾带斜线的目录名。
func TestE路径取基本部分(t *testing.T) {
	if got := ecore.E路径取基本部分("/"); got != "/" {
		t.Errorf("得到 %v，期望 %v", got, "/")
	}
	if got := ecore.E路径取基本部分("文档/教程/"); got != "教程" {
		t.Errorf("得到 %v，期望 %v", got, "教程")
	}
}

// TestE路径连接 核对以斜线连接资源路径。
func TestE路径连接(t *testing.T) {
	if got := ecore.E路径连接("", ""); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := ecore.E路径连接("/图片", "头像.png"); got != "/图片/头像.png" {
		t.Errorf("得到 %v，期望 %v", got, "/图片/头像.png")
	}
}

// TestE路径清理 核对简化带有相对目录的路径。
func TestE路径清理(t *testing.T) {
	if got := ecore.E路径清理("/../../a"); got != "/a" {
		t.Errorf("得到 %v，期望 %v", got, "/a")
	}
	if got := ecore.E路径清理("a//b/../c"); got != "a/c" {
		t.Errorf("得到 %v，期望 %v", got, "a/c")
	}
}

// TestE路径取扩展名 核对保留扩展名中的点号和大小写。
func TestE路径取扩展名(t *testing.T) {
	if got := ecore.E路径取扩展名("a.b/file"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := ecore.E路径取扩展名("目录/图片.JPG"); got != ".JPG" {
		t.Errorf("得到 %v，期望 %v", got, ".JPG")
	}
}

// TestE路径是否为绝对路径 核对识别以根目录开头的路径。
func TestE路径是否为绝对路径(t *testing.T) {
	if got := ecore.E路径是否为绝对路径("../a"); got != false {
		t.Errorf("得到 %v，期望 %v", got, false)
	}
	if got := ecore.E路径是否为绝对路径("/var/log"); got != true {
		t.Errorf("得到 %v，期望 %v", got, true)
	}
}

// TestE路径是否匹配 验证通配符不跨目录，错误的字符组会报错。
func TestE路径是否匹配(t *testing.T) {
	if matched, err := ecore.E路径是否匹配("*.txt", "a/b.txt"); matched || err != nil {
		t.Fatalf("跨目录匹配 %t，错误 %v", matched, err)
	}
	if _, err := ecore.E路径是否匹配("[", "a"); err == nil {
		t.Fatal("未检测到模式错误")
	}
}
