package digest_test

import (
	"crypto/md5"
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/digest"
)

// 核对文本的历史摘要格式。
func ExampleE取md5从文本() {
	fmt.Println(digest.E取md5从文本("abc"))
	// Output:
	// 900150983cd24fb0d6963f7d28e17f72
}

// 核对字节序列的历史摘要格式。
func ExampleE取md5() {
	fmt.Println(digest.E取md5([]byte("abc")))
	// Output:
	// 900150983cd24fb0d6963f7d28e17f72
}

// 核对字节序列的历史摘要格式。
func ExampleE取数据摘要() {
	fmt.Println(digest.E取数据摘要([]byte("abc")))
	// Output:
	// 900150983cd24fb0d6963f7d28e17f72
}

// TestE取md5从文本 对照空输入和标准库的计算结果。
func TestE取md5从文本(t *testing.T) {
	data := []byte("中文")
	want := fmt.Sprintf("%x", md5.Sum(data))
	if got := digest.E取md5从文本(string(data)); got != want {
		t.Errorf("得到 %v，期望 %v", got, want)
	}
	if got := digest.E取md5从文本(""); got != "d41d8cd98f00b204e9800998ecf8427e" {
		t.Errorf("得到 %v，期望 %v", got, "d41d8cd98f00b204e9800998ecf8427e")
	}
}

// TestE取md5 对照空输入和标准库的计算结果。
func TestE取md5(t *testing.T) {
	data := []byte("中文")
	want := fmt.Sprintf("%x", md5.Sum(data))
	if got := digest.E取md5(data); got != want {
		t.Errorf("得到 %v，期望 %v", got, want)
	}
	if got := digest.E取md5(nil); got != "d41d8cd98f00b204e9800998ecf8427e" {
		t.Errorf("得到 %v，期望 %v", got, "d41d8cd98f00b204e9800998ecf8427e")
	}
}

// TestE取数据摘要 对照空输入和标准库的计算结果。
func TestE取数据摘要(t *testing.T) {
	data := []byte("中文")
	want := fmt.Sprintf("%x", md5.Sum(data))
	if got := digest.E取数据摘要(data); got != want {
		t.Errorf("得到 %v，期望 %v", got, want)
	}
	if got := digest.E取数据摘要(nil); got != "d41d8cd98f00b204e9800998ecf8427e" {
		t.Errorf("得到 %v，期望 %v", got, "d41d8cd98f00b204e9800998ecf8427e")
	}
}
