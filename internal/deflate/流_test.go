package deflate_test

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/deflate"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// 检查生成的 gzip 文件头。
func ExampleStream_Encode() {
	stream, err := deflate.Gzip.Encode([]byte("0386"), 1)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%x\n", stream[:2])
	// Output:
	// 1f8b
}

// 还原超过短数据分界的 zlib 订单。
func ExampleStream_Decode() {
	stream, err := deflate.Zlib.Encode([]byte("0386,青禾书店"))
	if err != nil {
		panic(err)
	}
	data, err := deflate.Zlib.Decode(stream)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))
	// Output:
	// 0386,青禾书店
}

// Test流隔离 在同一格式中交错保存和还原不同大小的结果，错误流不应留下半条记录。
func Test流隔离(t *testing.T) {
	for _, format := range []*deflate.Stream{&deflate.Gzip, &deflate.Zlib} {
		var saved []byte
		for _, n := range []int{17, 65536, 1<<20 + 1, 13, 8192, 32} {
			input := bytes.Repeat([]byte{byte(n)}, n)
			compressed, err := format.Encode(input)
			testcheck.NoError(t, err)
			out, err := format.Decode(compressed)
			if err != nil || !bytes.Equal(out, input) {
				t.Fatalf("长度 %d 还原失败 %v", n, err)
			}
			if saved == nil {
				saved = out
			}
			compressed[len(compressed)-1] ^= 1
			if broken, err := format.Decode(compressed); broken != nil || err == nil {
				t.Fatalf("长度 %d 校验错误仍得 %d 字节，错误 %v", n, len(broken), err)
			}
			if !bytes.Equal(saved, bytes.Repeat([]byte{17}, 17)) {
				t.Fatal("旧结果受到后续读取影响")
			}
		}
	}
}

// Test连续归档 先拼接两份 gzip 记录，再检查空记录、截断和无效级别。
func Test连续归档(t *testing.T) {
	var all []byte
	for _, s := range []string{"甲", "", "乙"} {
		data, err := deflate.Gzip.Encode([]byte(s), 1)
		testcheck.NoError(t, err)
		all = append(all, data...)
	}
	if out, err := deflate.Gzip.Decode(all); err != nil || string(out) != "甲乙" {
		t.Fatalf("读到 %q，错误 %v", out, err)
	}
	if out, err := deflate.Gzip.Decode(all[:len(all)-1]); err == nil || out != nil {
		t.Fatalf("截断后读到 %q，错误 %v", out, err)
	}
	for _, level := range []int{-3, 10} {
		if out, err := deflate.Gzip.Encode(nil, level); err == nil || out != nil {
			t.Fatalf("级别 %d 产生 %x，错误 %v", level, out, err)
		}
	}
}
