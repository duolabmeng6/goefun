package file_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/file"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// 将一条中文留言写入临时文件，再读回并打印。
func ExampleE写到文件() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)

	文件名 := filepath.Join(目录, "留言.txt")
	if err := file.E写到文件(文件名, []byte("你好，GoEfun！")); err != nil {
		panic(err)
	}
	fmt.Println(file.E读入文本(文件名))
	// Output: 你好，GoEfun！
}

// TestE写到文件 验证多层目录中新建、清空和截短覆盖，父路径为文件或目标为目录时必须报错。
func TestE写到文件(t *testing.T) {
	for depth := 0; depth <= 4; depth++ {
		for _, first := range [][]byte{nil, []byte("中文留言")} {
			dir := t.TempDir()
			for i := 0; i < depth; i++ {
				dir = filepath.Join(dir, "子目录")
			}
			name := filepath.ToSlash(filepath.Join(dir, "留言.txt"))
			for _, data := range [][]byte{first, []byte("较长的原始内容"), []byte("新"), {0, 255, 0, 13, 10}, nil} {
				want := string(data)
				if err := file.E写到文件(name, data); err != nil {
					t.Fatalf("目录深度 %d，写入 %q 出错 %v", depth, data, err)
				}
				checkFile(t, name, want)
			}
			testcheck.Requiref(t, file.E写到文件(filepath.Join(name, "子文件"), nil) != nil, "父路径是普通文件时未报错")
			checkFile(t, name, "")
			testcheck.Requiref(t, file.E写到文件(dir, []byte("留言")) != nil, "写入目录时没有返回错误")
		}
	}
}
