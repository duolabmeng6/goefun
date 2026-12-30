package zlib_test

import (
	"bytes"
	stdzlib "compress/zlib"
	"fmt"
	"io"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/zlib"
)

// 压缩一段中文并检查格式头。
func ExampleZlib压缩数据() {
	原文 := []byte("GoEfun 压缩示例")
	压缩, err := zlib.Zlib压缩数据(原文)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%x\n", 压缩[0])
	// Output:
	// 78
}

// 读回压缩前的内容。
func ExampleZlib解压数据() {
	原文 := []byte("GoEfun 压缩示例")
	压缩, err := zlib.Zlib压缩数据(原文)
	if err != nil {
		panic(err)
	}
	结果, err := zlib.Zlib解压数据(压缩)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(结果))
	// Output:
	// GoEfun 压缩示例
}

// TestZlib压缩数据 用标准库独立读取压缩结果并验证输入边界。
func TestZlib压缩数据(t *testing.T) {
	input := []byte("这是用于压缩的样本")
	data, err := zlib.Zlib压缩数据(input)
	testcheck.NoError(t, err)
	reader, err := stdzlib.NewReader(bytes.NewReader(data))
	testcheck.NoError(t, err)
	defer reader.Close()
	got, err := io.ReadAll(reader)
	testcheck.Requiref(t, err == nil && bytes.Equal(got, input), "解压后得到 %q，错误 %v", got, err)
	short := []byte("123456789012")
	got, err = zlib.Zlib压缩数据(short)
	testcheck.Requiref(t, err == nil && bytes.Equal(short, got), "短输入 %q，错误 %v", got, err)
}

// TestZlib解压数据 核对已有格式样本和非法数据。
func TestZlib解压数据(t *testing.T) {
	data := []byte{120, 156, 202, 72, 205, 201, 201, 215, 81, 40, 207, 47, 202, 73, 225, 2, 4, 0, 0, 255, 255, 33, 231, 4, 147}
	got, err := zlib.Zlib解压数据(data)
	testcheck.Requiref(t, err == nil && string(got) == "hello, world\n", "固定样本得到 %q，错误 %v", got, err)
	testcheck.Requiref(t, testcheck.ErrOf(zlib.Zlib解压数据([]byte("invalid bytes for reader"))) != nil, "损坏数据未报错")
	if got, err := zlib.Zlib解压数据([]byte("abc")); err != nil || string(got) != "abc" {
		t.Fatalf("短内容 %q，错误 %v", got, err)
	}
}
