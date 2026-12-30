package gzip_test

import (
	"bytes"
	stdgzip "compress/gzip"
	"fmt"
	"io"
	"testing"

	"github.com/duolabmeng6/goefun/v2/gzip"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/zlib"
)

// 压缩一段中文并检查格式头。
func ExampleGzip压缩数据() {
	原文 := []byte("GoEfun 压缩示例")
	压缩, err := gzip.Gzip压缩数据(原文)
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
	压缩, err := gzip.Gzip压缩数据(原文)
	if err != nil {
		panic(err)
	}
	结果, err := gzip.Gzip解压数据(压缩)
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
	data, err := gzip.Gzip压缩数据(input)
	testcheck.NoError(t, err)
	reader, err := stdgzip.NewReader(bytes.NewReader(data))
	testcheck.NoError(t, err)
	defer reader.Close()
	got, err := io.ReadAll(reader)
	testcheck.Requiref(t, err == nil && bytes.Equal(got, input), "解压后得到 %q，错误 %v", got, err)
	testcheck.Requiref(t, testcheck.ErrOf(gzip.Gzip压缩数据(nil, 20)) != nil, "无效压缩级别应报错")
}

// TestGzip解压数据 核对已有格式样本和非法数据。
func TestGzip解压数据(t *testing.T) {
	data := []byte{0x1f, 0x8b, 0x08, 0, 0, 0, 0, 0, 0, 0xff, 0xf2, 0x48, 0xcd, 0xc9, 0xc9, 0x57, 0x08, 0xcf, 0x2f, 0xca, 0x49, 0x51, 0x54, 0x04, 0x04, 0, 0, 0xff, 0xff, 0x9d, 0x24, 0xa8, 0xd1, 0x0d, 0, 0, 0}
	got, err := gzip.Gzip解压数据(data)
	testcheck.Requiref(t, err == nil && string(got) == "Hello World!!", "固定样本得到 %q，错误 %v", got, err)
	testcheck.Requiref(t, testcheck.ErrOf(gzip.Gzip解压数据([]byte("invalid bytes for reader"))) != nil, "损坏数据未报错")
}

// Test压缩隔离属性 对照同版本标准库，检查级别、并发复用和历史返回切片。
func Test压缩隔离属性(t *testing.T) {
	for i := 0; i < 8; i++ {
		i := i
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			for _, level := range []int{-1, 0, 1, -1, 9, -2, -1} {
				input := bytes.Repeat([]byte{byte(i), byte(level)}, (i+1)*193)
				var ref bytes.Buffer
				w, err := stdgzip.NewWriterLevel(&ref, level)
				testcheck.NoError(t, err)
				if _, err = w.Write(input); err != nil {
					t.Fatal(err)
				}
				if err = w.Close(); err != nil {
					t.Fatal(err)
				}
				got, err := gzip.Gzip压缩数据(input, level)
				testcheck.NoError(t, err)
				old, err := zlib.Zlib压缩数据(input)
				testcheck.NoError(t, err)
				if _, err = gzip.Gzip压缩数据(nil); err != nil {
					t.Fatal(err)
				}
				if _, err = zlib.Zlib压缩数据(make([]byte, 128)); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(got, ref.Bytes()) {
					t.Fatalf("gzip 级别 %d 内容不符", level)
				}
				if data, err := zlib.Zlib解压数据(old); err != nil || !bytes.Equal(data, input) {
					t.Fatalf("zlib 结果被修改 %v", err)
				}
			}
		})
	}
}
