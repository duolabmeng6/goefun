package keyvalue_test

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v2/keyvalue"
)

// TestNewJson 确认两个实例的内容彼此独立。
func TestNewJson(t *testing.T) {
	a, b := keyvalue.NewJson(), keyvalue.NewJson()
	a.Set("x", 1)
	if got := b.ToJson(false); got != "{}" {
		t.Errorf("得到 %v，期望 %v", got, "{}")
	}
}

// TestNew存取键值表 确认两个实例的内容彼此独立。
func TestNew存取键值表(t *testing.T) {
	a, b := keyvalue.New存取键值表(), keyvalue.New存取键值表()
	a.Set("x", 1)
	if got := b.ToJson(false); got != "{}" {
		t.Errorf("得到 %v，期望 %v", got, "{}")
	}
}

// TestEJson_Init 检查原数据被清空，接收者可以重用。
func TestEJson_Init(t *testing.T) {
	table := keyvalue.NewJson()
	table.Set("a", 1)
	if table.Init() != table || table.GetInt("a") != 0 {
		t.Fatal("没有清除旧内容")
	}
	table.Set("a", 2)
	if got := table.GetInt("a"); got != 2 {
		t.Errorf("得到 %v，期望 %v", got, 2)
	}
}

// TestEJson_Clear 检查原数据被清空，接收者可以重用。
func TestEJson_Clear(t *testing.T) {
	table := keyvalue.NewJson()
	table.Set("a", 1)
	if table.Clear() != table || table.GetInt("a") != 0 {
		t.Fatal("没有清除旧内容")
	}
	table.Set("a", 2)
	if got := table.GetInt("a"); got != 2 {
		t.Errorf("得到 %v，期望 %v", got, 2)
	}
}

// TestEJson_Del 检查重复删除的错误。
func TestEJson_Del(t *testing.T) {
	table := keyvalue.NewJson()
	table.Set("x", 1)
	if err := table.Del("x"); err != nil {
		t.Fatal(err)
	}
	if err := table.Del("x"); err == nil {
		t.Fatal("缺失键未报错")
	}
}

// TestEJson_E删除 检查重复删除的错误。
func TestEJson_E删除(t *testing.T) {
	table := keyvalue.NewJson()
	table.Set("x", 1)
	if err := table.E删除("x"); err != nil {
		t.Fatal(err)
	}
	if err := table.E删除("x"); err == nil {
		t.Fatal("缺失键未报错")
	}
}

// TestEJson_按键读取 检查中英文入口读取同一组文本、数字和逻辑值，缺键时各自返回零值。
func TestEJson_按键读取(t *testing.T) {
	table := keyvalue.NewJson()
	table.Set("data.name", "甲")
	table.Set("data.count", "42")
	table.Set("data.ok", true)
	for _, get := range []func(string) string{table.GetString, table.E取文本} {
		if name, empty := get("data.name"), get("missing"); name != "甲" || empty != "" {
			t.Fatalf("文本和缺失键得到 %q、%q", name, empty)
		}
	}
	for _, get := range []func(string) int64{table.GetInt, table.E取值} {
		if count, zero := get("data.count"), get("missing"); count != 42 || zero != 0 {
			t.Fatalf("数量和缺失键得到 %d、%d", count, zero)
		}
	}
	for _, get := range []func(string) bool{table.GetBool, table.E取逻辑值} {
		if ok, empty := get("data.ok"), get("missing"); !ok || empty {
			t.Fatalf("逻辑值和缺失键得到 %t、%t", ok, empty)
		}
	}
}

// Test解析后读值属性 同一字段用数值和字符串编码时，按键值表规则向零截断，路径转义和数组下标不能改变结果。
func Test解析后读值属性(t *testing.T) {
	table := keyvalue.NewJson()
	for n := int64(-128); n <= 128; n++ {
		text := strconv.FormatInt(n, 10)
		doc := fmt.Sprintf(`{"数.组":[{"~x":%s},{"~x":"%s.9"}],"字段":{"标志":%t,"空":null}}`, text, text, n > 0)
		if table.LoadFromJsonString(doc) {
			t.Fatal("有效文档未能载入", doc)
		}
		for i, path := range []string{"数~1组.0.~0x", "数~1组.1.~0x"} {
			want := text
			if i == 1 {
				want += ".9"
			}
			if table.GetInt(path) != n || table.E取值(path) != n || table.GetString(path) != want || table.E取文本(path) != want {
				t.Fatalf("文本 %s，路径 %s，读到 %q 和 %d", doc, path, table.GetString(path), table.GetInt(path))
			}
		}
		if table.GetBool("字段.标志") != (n > 0) || table.E取逻辑值("字段.标志") != (n > 0) {
			t.Fatalf("逻辑值没有随文档更新 %s", doc)
		}
		if got := table.GetString("数~1组.*.~0x"); got != fmt.Sprintf(`[%s,"%s.9"]`, text, text) {
			t.Fatalf("通配结果 %q", got)
		}
	}
	for _, tc := range []struct {
		v    any
		want int64
	}{
		{true, 1}, {false, 0}, {float32(1 << 27), 1 << 27},
		{int64(math.MinInt64 + 1), math.MinInt64 + 1}, {"9223372036854775807.9", math.MaxInt64},
		{"1.999999999999999999e2", 199}, {"无效", 0},
	} {
		table.Set("数值", tc.v)
		if table.GetInt("数值") != tc.want || table.E取值("数值") != tc.want {
			t.Fatalf("%v 得到 %d，期望 %d", tc.v, table.GetInt("数值"), tc.want)
		}
	}
}

// Test空值与缺键属性 文本和整数均回退到零值，布尔读取区分缺键、显式空值和类型错误。
func Test空值与缺键属性(t *testing.T) {
	var table keyvalue.EJson
	checkMissing := func(path string) {
		t.Helper()
		if table.E取文本(path) != "" || table.E取值(path) != 0 || table.E取逻辑值(path) {
			t.Fatalf("缺失路径 %q 未回退到零值", path)
		}
	}
	checkMissing("任意")
	if table.LoadFromJsonString(`{"空":null,"数量":2,"用户":[{}]}`) {
		t.Fatal("加载失败")
	}
	if table.GetString("空") != "" || table.GetInt("空") != 0 {
		t.Fatal("空值应转换成零值")
	}
	for _, key := range []string{"缺失", "空.子项", "用户.-1", "用户.1", "用户.*.不存在"} {
		checkMissing(key)
	}
	for _, key := range []string{"空", "数量", "用户.0", "用户.*"} {
		for _, fn := range []func(string) bool{table.GetBool, table.E取逻辑值} {
			func() {
				defer func() {
					if recover() == nil {
						t.Errorf("读取非布尔路径 %q 未触发 panic", key)
					}
				}()
				fn(key)
			}()
		}
	}
	if !table.LoadFromJsonString("{") {
		t.Fatal("损坏文档未报错")
	}
	checkMissing("用户")
}

// TestEJson_Set 检查同一键可被覆盖。
func TestEJson_Set(t *testing.T) {
	table := keyvalue.NewJson()
	table.Set("a", "旧")
	table.Set("a", "新")
	if got := table.GetString("a"); got != "新" {
		t.Errorf("得到 %v，期望 %v", got, "新")
	}
}

// TestEJson_SetArray 核对追加顺序。
func TestEJson_SetArray(t *testing.T) {
	table := keyvalue.NewJson()
	table.SetArray("items", "甲")
	table.SetArray("items", "乙")
	if got := table.ToJson(false); got != `{"items":["甲","乙"]}` {
		t.Errorf("得到 %v，期望 %v", got, `{"items":["甲","乙"]}`)
	}
}

// TestEJson_Data 核对嵌套映射。
func TestEJson_Data(t *testing.T) {
	table := keyvalue.NewJson()
	table.Set("x.y", "z")
	if got, want := table.Data(), map[string]any{"x": map[string]any{"y": "z"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
}

// TestEJson_LoadFromJsonString 核对有效和损坏 JSON 的返回方向。
func TestEJson_LoadFromJsonString(t *testing.T) {
	table := keyvalue.NewJson()
	if table.LoadFromJsonString("{}") || !table.LoadFromJsonString("{") {
		t.Fatal("解析失败标志不符")
	}
}

// TestEJson_LoadFromJsonFile 检查文件不存在和有效文件的返回方向。
func TestEJson_LoadFromJsonFile(t *testing.T) {
	table := keyvalue.NewJson()
	file := filepath.Join(t.TempDir(), "test.json")
	if !table.LoadFromJsonFile(file) {
		t.Fatal("缺失文件应报告失败")
	}
	if err := os.WriteFile(file, []byte(`{"x":"y"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if table.LoadFromJsonFile(file) || table.GetString("x") != "y" {
		t.Fatal("没有正确载入字段")
	}
}

// TestEJson_ToJson 检查格式化使用两个空格缩进。
func TestEJson_ToJson(t *testing.T) {
	table := keyvalue.NewJson()
	table.Set("x", 1)
	if got := table.ToJson(true); got != "{\n  \"x\": 1\n}" {
		t.Errorf("得到 %v，期望 %v", got, "{\n  \"x\": 1\n}")
	}
}

// TestEJson_E到JSON 检查格式化使用两个空格缩进。
func TestEJson_E到JSON(t *testing.T) {
	table := keyvalue.NewJson()
	table.Set("x", 1)
	if got := table.E到JSON(true); got != "{\n  \"x\": 1\n}" {
		t.Errorf("得到 %v，期望 %v", got, "{\n  \"x\": 1\n}")
	}
}

// TestEJson_GetArrayCount 检查缺失路径和非数组。
func TestEJson_GetArrayCount(t *testing.T) {
	table := keyvalue.NewJson()
	table.Set("a", 1)
	if got := table.GetArrayCount("a"); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
	if got := table.GetArrayCount("missing"); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestEJson_GetArrayAllData 检查数组成员顺序和长度。
func TestEJson_GetArrayAllData(t *testing.T) {
	table := keyvalue.NewJson()
	table.SetArray("items", "甲")
	table.SetArray("items", "乙")
	items := table.GetArrayAllData("items")
	if len(items) != 2 || items[0].Data() != "甲" || items[1].Data() != "乙" {
		t.Fatalf("成员 %v", items)
	}
}
