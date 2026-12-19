package ecore_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/ecore"
)

// 将一条中文留言写入临时文件，再读回并打印。
func ExampleE写到文件() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)

	文件名 := filepath.Join(目录, "留言.txt")
	if err := ecore.E写到文件(文件名, []byte("你好，GoEfun！")); err != nil {
		panic(err)
	}
	fmt.Println(ecore.E读入文本(文件名))
	// Output: 你好，GoEfun！
}

// TestE写到文件 验证建目录、截断旧内容、写空文件和目标是目录时的行为。
func TestE写到文件(t *testing.T) {
	t.Run("创建父目录并写入", func(t *testing.T) {
		文件名 := filepath.ToSlash(filepath.Join(t.TempDir(), "子目录", "留言.txt"))
		if err := ecore.E写到文件(文件名, []byte("中文留言")); err != nil {
			t.Fatal(err)
		}
		内容, err := os.ReadFile(文件名)
		if err != nil || string(内容) != "中文留言" {
			t.Fatalf("写入后读取 %q，错误 %v", 内容, err)
		}
	})
	t.Run("覆盖时不保留旧内容", func(t *testing.T) {
		文件名 := filepath.Join(t.TempDir(), "留言.txt")
		if err := os.WriteFile(文件名, []byte("较长的原始内容"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := ecore.E写到文件(文件名, []byte("新")); err != nil {
			t.Fatal(err)
		}
		内容, err := os.ReadFile(文件名)
		if err != nil || string(内容) != "新" {
			t.Fatalf("覆盖后读取 %q，错误 %v", 内容, err)
		}
	})
	t.Run("空数据创建空文件", func(t *testing.T) {
		文件名 := filepath.Join(t.TempDir(), "空文件.txt")
		if err := ecore.E写到文件(文件名, nil); err != nil {
			t.Fatal(err)
		}
		信息, err := os.Stat(文件名)
		if err != nil {
			t.Fatal(err)
		}
		if 信息.Size() != 0 {
			t.Fatalf("空文件大小为 %d", 信息.Size())
		}
	})
	t.Run("目标是目录时返回错误", func(t *testing.T) {
		if err := ecore.E写到文件(t.TempDir(), []byte("留言")); err == nil {
			t.Fatal("写入目录时没有返回错误")
		}
	})
}
