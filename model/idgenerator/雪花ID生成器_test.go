package idgenerator_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/model/idgenerator"
)

// 使用编号 1 建立节点。
func ExampleE创建() {
	节点, err := idgenerator.E创建(1)
	if err != nil {
		panic(err)
	}
	fmt.Println(节点 != nil)
	// Output:
	// true
}

// 连续生成两个 ID，验证它们不同。
func ExampleE雪花算法类_E取ID() {
	节点, err := idgenerator.E创建(1)
	if err != nil {
		panic(err)
	}
	fmt.Println(节点.E取ID() != 节点.E取ID())
	// Output:
	// true
}

// 把十进制 ID 表示成二进制。
func ExampleEID到文本() {
	fmt.Println(idgenerator.EID到文本(42, idgenerator.Base2))
	// Output:
	// 101010
}

// 按二进制解析 ID。
func ExampleE文本到ID() {
	id, err := idgenerator.E文本到ID("101010", idgenerator.Base2)
	if err != nil {
		panic(err)
	}
	fmt.Println(id)
	// Output:
	// 42
}

// TestE创建 核对默认节点编号上下界。
func TestE创建(t *testing.T) {
	for _, id := range []int64{-1, 0, 1023, 1024} {
		node, err := idgenerator.E创建(id)
		valid := id >= 0 && id <= 1023
		if (err == nil) != valid || (node != nil) != valid {
			t.Errorf("节点 %d 返回 %v，错误 %v", id, node, err)
		}
	}
}

// TestE雪花算法类_E取ID 验证同一节点连续生成的 ID 互不重复。
func TestE雪花算法类_E取ID(t *testing.T) {
	node, err := idgenerator.E创建(1)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int64]bool{}
	for i := 0; i < 100; i++ {
		v := node.E取ID()
		if seen[v] {
			t.Fatalf("重复 ID %d", v)
		}
		seen[v] = true
	}
}

// TestEID到文本 检查六种格式的编码与解析往返。
func TestEID到文本(t *testing.T) {
	const id int64 = 123456789
	for _, kind := range []idgenerator.EID编码格式{idgenerator.E文本, idgenerator.Base2, idgenerator.Base32, idgenerator.Base36, idgenerator.Base58, idgenerator.Base64} {
		text := idgenerator.EID到文本(id, kind)
		if got, err := idgenerator.E文本到ID(text, kind); err != nil || got != id {
			t.Errorf("格式 %d 文本 %q 得到 %d，错误 %v", kind, text, got, err)
		}
	}
}

// TestE文本到ID 检查非法二进制与默认十进制。
func TestE文本到ID(t *testing.T) {
	if _, err := idgenerator.E文本到ID("2", idgenerator.Base2); err == nil {
		t.Fatal("未报告二进制错误")
	}
	if id, err := idgenerator.E文本到ID("42", 99); err != nil || id != 42 {
		t.Fatalf("默认格式得到 %d，错误 %v", id, err)
	}
}
