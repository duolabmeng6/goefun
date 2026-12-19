package keyvalue_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/duolabmeng6/goefun/v3/keyvalue"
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

// TestEJson_GetString 验证嵌套路径和缺失键返回的零值。
func TestEJson_GetString(t *testing.T) {
	table := keyvalue.NewJson()
	table.Set("data.name", "甲")
	if got := table.GetString("data.name"); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
	if got := table.GetString("missing"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestEJson_E取文本 验证嵌套路径和缺失键返回的零值。
func TestEJson_E取文本(t *testing.T) {
	table := keyvalue.NewJson()
	table.Set("data.name", "甲")
	if got := table.E取文本("data.name"); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
	if got := table.E取文本("missing"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestEJson_GetInt 验证嵌套路径和缺失键返回的零值。
func TestEJson_GetInt(t *testing.T) {
	table := keyvalue.NewJson()
	table.Set("data.count", "42")
	if got := table.GetInt("data.count"); got != 42 {
		t.Errorf("得到 %v，期望 %v", got, 42)
	}
	if got := table.GetInt("missing"); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestEJson_E取值 验证嵌套路径和缺失键返回的零值。
func TestEJson_E取值(t *testing.T) {
	table := keyvalue.NewJson()
	table.Set("data.count", "42")
	if got := table.E取值("data.count"); got != 42 {
		t.Errorf("得到 %v，期望 %v", got, 42)
	}
	if got := table.E取值("missing"); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestEJson_GetBool 验证嵌套路径和缺失键返回的零值。
func TestEJson_GetBool(t *testing.T) {
	table := keyvalue.NewJson()
	table.Set("data.ok", true)
	if got := table.GetBool("data.ok"); got != true {
		t.Errorf("得到 %v，期望 %v", got, true)
	}
	if got := table.GetBool("missing"); got != false {
		t.Errorf("得到 %v，期望 %v", got, false)
	}
}

// TestEJson_E取逻辑值 验证嵌套路径和缺失键返回的零值。
func TestEJson_E取逻辑值(t *testing.T) {
	table := keyvalue.NewJson()
	table.Set("data.ok", true)
	if got := table.E取逻辑值("data.ok"); got != true {
		t.Errorf("得到 %v，期望 %v", got, true)
	}
	if got := table.E取逻辑值("missing"); got != false {
		t.Errorf("得到 %v，期望 %v", got, false)
	}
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
