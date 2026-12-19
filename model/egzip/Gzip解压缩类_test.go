package egzip_test

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"testing"

	"github.com/duolabmeng6/goefun/v2/model/egzip"
)

// 压缩一段中文并检查格式头。
func ExampleGzip压缩数据() {
	原文 := []byte("GoEfun 压缩示例")
	压缩, err := egzip.Gzip压缩数据(原文)
	if err != nil {
		panic(err)
	}
	fmt.Printf("% x\n", 压缩[:2])
	// Output:
	// 1f 8b
}

// 读回压缩前的内容。
func ExampleGzip解压数据() {
	原文 := []byte("GoEfun 压缩示例")
	压缩, err := egzip.Gzip压缩数据(原文)
	if err != nil {
		panic(err)
	}
	结果, err := egzip.Gzip解压数据(压缩)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(结果))
	// Output:
	// GoEfun 压缩示例
}

// TestGzip压缩数据 用标准库独立读取压缩结果并验证输入边界。
func TestGzip压缩数据(t *testing.T) {
	input := []byte("这是用于压缩的样本")
	data, err := egzip.Gzip压缩数据(input)
	if err != nil {
		t.Fatal(err)
	}
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	got, err := io.ReadAll(reader)
	if err != nil || !bytes.Equal(got, input) {
		t.Fatalf("解压后得到 %q，错误 %v", got, err)
	}
	if _, err := egzip.Gzip压缩数据(nil, 20); err == nil {
		t.Fatal("无效压缩级别应报错")
	}
}

// TestGzip解压数据 核对已有格式样本和非法数据。
func TestGzip解压数据(t *testing.T) {
	data := []byte{0x1f, 0x8b, 0x08, 0, 0, 0, 0, 0, 0, 0xff, 0xf2, 0x48, 0xcd, 0xc9, 0xc9, 0x57, 0x08, 0xcf, 0x2f, 0xca, 0x49, 0x51, 0x54, 0x04, 0x04, 0, 0, 0xff, 0xff, 0x9d, 0x24, 0xa8, 0xd1, 0x0d, 0, 0, 0}
	got, err := egzip.Gzip解压数据(data)
	if err != nil || string(got) != "Hello World!!" {
		t.Fatalf("固定样本得到 %q，错误 %v", got, err)
	}
	if _, err := egzip.Gzip解压数据([]byte("invalid bytes for reader")); err == nil {
		t.Fatal("损坏数据未报错")
	}
}
