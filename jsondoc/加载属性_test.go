package jsondoc_test

import (
	"bufio"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/jsondoc"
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

// Test嵌套配置属性 验证每种路径都能访问 YAML 的嵌套值，失败加载不覆盖已有对象。
func Test嵌套配置属性(t *testing.T) {
	d := jsondoc.NewEJson()
	if err := d.E加载从yaml配置内容("app:\n  stores:\n    - name: 书屋\n      code: '0386'\n      count: 42\n      stock: [[1, 2]]"); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]any{"app.stores[0].name": "书屋", "app.stores.0.code": "0386", "app.stores[0].count": 42, "app.stores[0].stock[0][1]": 2} {
		if got, err := d.E取值(path); err != nil || got != want {
			t.Fatalf("%s 得到 %v，错误 %v", path, got, err)
		}
	}
	if err := d.E置值("app.city", "杭州"); err != nil {
		t.Fatal(err)
	}
	const want = `{"app":{"city":"杭州","stores":[{"code":"0386","count":42,"name":"书屋","stock":[[1,2]]}]}}`
	for _, invalid := range []string{"1: 门店", "app: [", "null", "[]"} {
		if err := d.E加载从yaml配置内容(invalid); err == nil {
			t.Errorf("误收 %q", invalid)
		}
		if got, err := d.E导出为JSON(); err != nil || got != want {
			t.Fatalf("导出 %q %v", got, err)
		}
	}
	if err := d.E加载从yaml配置内容("map:\n  1: 数字\n  '1': 文本"); err != nil {
		t.Fatal(err)
	}
	v, err := d.E取值("map")
	m, ok := v.(map[any]any)
	if err != nil || !ok || m[1] != "数字" || m["1"] != "文本" {
		t.Fatalf("混合键有损失 %v %v", v, err)
	}
	if got, err := d.E导出为JSON(); err == nil || got != "" {
		t.Errorf("同名键应阻止导出，得到 %q %v", got, err)
	}
}

// Fuzz对象路径 以原来的下标正则为参照，核对空键、相邻下标和不完整括号。
func Fuzz对象路径(f *testing.F) {
	for _, s := range []string{"", "a[1].b", "a[01][2]", "a[x][3]b", "[][[4]", "[0]..a[5].", "中文[-1]", "a[3]xy[6]z"} {
		f.Add(s)
	}
	index := regexp.MustCompile(`\[(\d+)\]`)
	f.Fuzz(func(t *testing.T, path string) {
		if len(path) > 4096 {
			return
		}
		d := jsondoc.NewEJson()
		want := "root." + index.ReplaceAllString(path, ".$1")
		if err := d.E置值(want, 42); err != nil {
			t.Fatal(err)
		}
		if got, err := d.E取值("root." + path); err != nil || got != 42 {
			t.Fatalf("读取路径 %q 得到 %v %v", path, got, err)
		}
	})
}

// Test环境变量行边界 保持原有逐行拆分、长度上限和错误时原值不变。
func Test环境变量行边界(t *testing.T) {
	d := jsondoc.NewEJson()
	ok := strings.Repeat("x", bufio.MaxScanTokenSize-3)
	if err := d.E加载从env配置内容("#说明\r\nK=" + ok + "\nQ='示例=1'\r\n"); err != nil {
		t.Fatal(err)
	}
	if err := d.E加载从env配置内容("K=" + ok + "x\n"); err != bufio.ErrTooLong {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"K": ok, "Q": "示例=1"} {
		if got, err := d.E取值(key); err != nil || got != want {
			t.Errorf("%s 值不符 %v", key, err)
		}
	}
}

// Benchmark读取订单配置 对比加载配置及在已加载的文档中重复查找字段。
func Benchmark读取订单配置(b *testing.B) {
	for _, tc := range []struct {
		name, path string
		want       any
	}{
		{"顶层", "name", "青禾书店"},
		{"多级", "app.region.city", "杭州"},
		{"点下标", "app.stores.1.code", "0386"},
		{"方括号", "app.stores[1].code", "0386"},
		{"连续下标", "app.stock[0][1]", float64(52)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			d := jsondoc.NewEJson()
			if err := d.E加载(`{"name":"青禾书店","app":{"region":{"city":"杭州"},"stores":[{"code":"0836"},{"code":"0386"}],"stock":[[35,52]]}}`); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				if got, err := d.E取值(tc.path); err != nil || got != tc.want {
					b.Fatal(got, err)
				}
			}
		})
	}
	for _, tc := range []struct {
		name, value string
		load        func(*jsondoc.EJson, string) error
	}{
		{"JSON", `{"shop":"青禾书店","code":"0386","status":"已到店"}`, (*jsondoc.EJson).E加载},
		{"YAML", "shop: 青禾书店\ncode: '0386'\nstatus: 已到店", (*jsondoc.EJson).E加载从yaml配置内容},
		{"TOML", "shop='青禾书店'\ncode='0386'\nstatus='已到店'", (*jsondoc.EJson).E加载从toml配置内容},
		{"环境变量", "shop=青禾书店\ncode='0386'\nstatus=已到店", (*jsondoc.EJson).E加载从env配置内容},
	} {
		b.Run("加载"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				d := jsondoc.NewEJson()
				if err := tc.load(d, tc.value); err != nil {
					b.Fatal(err)
				}
				if got, err := d.E取值("code"); err != nil || got != "0386" {
					b.Fatal(got, err)
				}
			}
		})
	}
}
