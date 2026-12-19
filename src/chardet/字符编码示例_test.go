package chardet_test

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/duolabmeng6/goefun/v2/src/chardet"
)

// 推测不含字节顺序标记的 UTF-8 文本编码。
func ExampleMostlike() {
	fmt.Println(chardet.Mostlike([]byte("文档")))
	// Output:
	// utf-8
}

// 起始标记明确时仅返回一个候选名称。
func ExamplePossible() {
	fmt.Println(chardet.Possible([]byte("\xef\xbb\xbfgo")))
	// Output:
	// [utf8]
}

// 移除预读部分的 UTF-8 标记，并接上剩余内容。
func ExampleNewReader() {
	head := []byte("\xef\xbb\xbf中")
	r, err := chardet.NewReader(strings.NewReader("文"), "utf-8", head)
	if err != nil {
		panic(err)
	}
	b, err := io.ReadAll(r)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))
	// Output:
	// 中文
}

// 以 UTF-16 小端格式写出带标记的字母。
func ExampleNeWriter() {
	var buf bytes.Buffer
	w, err := chardet.NeWriter(&buf, "utf-16le", true)
	if err != nil {
		panic(err)
	}
	if _, err = io.WriteString(w, "A"); err != nil {
		panic(err)
	}
	if err = w.(io.Closer).Close(); err != nil {
		panic(err)
	}
	fmt.Printf("% x\n", buf.Bytes())
	// Output:
	// ff fe 41 00
}
