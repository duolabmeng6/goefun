package jsondoc_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v3/jsondoc"
)

// Test加载事务属性 验证零值与 null 后均可写，合法对象只替换同名键，解码失败不留下部分更新。
func Test加载事务属性(t *testing.T) {
	var doc jsondoc.EJson
	for i := 0; i < 100; i++ {
		if err := doc.E置值("保留.值", i); err != nil {
			t.Fatal(err)
		}
		if err := doc.E加载(fmt.Sprintf(`{"新值":%d}`, i)); err != nil {
			t.Fatal(err)
		}
		if got, err := doc.E取值("保留.值"); err != nil || got != i {
			t.Fatal(got, err)
		}
		if got, err := doc.E取值("新值"); err != nil || got != float64(i) {
			t.Fatal(got, err)
		}
		before, err := doc.E导出为JSON()
		if err != nil {
			t.Fatal(err)
		}
		for _, invalid := range []string{`{"新值":1,"失败":1e999}`, `{"新值":2`, `[3]`} {
			if doc.E加载(invalid) == nil {
				t.Fatal("成功加载错误输入")
			}
			if after, err := doc.E导出为JSON(); err != nil || after != before {
				t.Fatalf("失败后数据变为 %s", after)
			}
		}
		if err := doc.E加载("null"); err != nil {
			t.Fatal(err)
		}
		if _, err := doc.E取值("新值"); err == nil {
			t.Fatal("null 后仍有旧键")
		}
	}
}

// Test下标等价属性 对照点路径和方括号读取相同数组元素，验证不合法的下标返回错误。
func Test下标等价属性(t *testing.T) {
	obj := jsondoc.NewEJson()
	var empty map[string]any
	if err := obj.E置值("根", empty); err != nil {
		t.Fatal(err)
	}
	values := [64]int{}
	for i := range values {
		values[i] = 2*i + 1
	}
	if err := obj.E置值("根.数组", values); err != nil {
		t.Fatal(err)
	}
	for i := -1; i <= len(values); i++ {
		key := strconv.Itoa(i)
		for _, path := range []string{"根.数组." + key, "根.数组[" + key + "]"} {
			got, err := obj.E取值(path)
			if i < 0 || i >= len(values) {
				if err == nil {
					t.Fatalf("下标 %s 成功", path)
				}
			} else if err != nil || got != values[i] {
				t.Fatalf("路径 %s 返回 %v, %v", path, got, err)
			}
		}
	}
}
