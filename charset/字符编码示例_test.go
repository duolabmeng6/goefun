package charset_test

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/duolabmeng6/goefun/v2/charset"
)

// 推测不含字节顺序标记的 UTF-8 文本编码。
func ExampleMostlike() {
	fmt.Println(charset.Mostlike([]byte("文档")))
	// Output:
	// utf-8
}

// ExampleMostlikeString 对比同一段文本带标记和不带标记时的编码名称。
func ExampleMostlikeString() {
	fmt.Println(charset.MostlikeString("文档"))
	fmt.Println(charset.MostlikeString("\ufeff文档"))
	// Output:
	// utf-8
	// utf8
}

// 起始标记明确时仅返回一个候选名称。
func ExamplePossible() {
	fmt.Println(charset.Possible([]byte("\xef\xbb\xbfgo")))
	// Output:
	// [utf8]
}

// 用预读的字节检测编码，去掉匹配的标记后接上剩余内容。
func ExampleNewReader() {
	head := []byte("\xef\xbb\xbf中")
	r, err := charset.NewReader(strings.NewReader("文"), charset.Mostlike(head), head)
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
	w, err := charset.NeWriter(&buf, "utf-16le", true)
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
