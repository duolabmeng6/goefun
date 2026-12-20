package jsondata_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/jsondata"
)

// TestParseJSONFile 核对成功读取、空路径、文件不存在和格式错误。
func TestParseJSONFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "sample.json")
	if _, err := jsondata.ParseJSONFile(""); err != jsondata.ErrInvalidPath {
		t.Fatalf("空路径返回 %v", err)
	}
	if _, err := jsondata.ParseJSONFile(file); !os.IsNotExist(err) {
		t.Fatalf("路径不存在，得到 %v", err)
	}
	if err := os.WriteFile(file, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := jsondata.ParseJSONFile(file); err == nil {
		t.Fatal("残缺 JSON 应返回错误")
	}
	if err := os.WriteFile(file, []byte(`{"tag":"ok"}`), 0600); err != nil {
		t.Fatal(err)
	}
	doc, err := jsondata.ParseJSONFile(file)
	if err != nil || doc.GetString("tag") != "ok" {
		t.Fatalf("解析为 %v，错误 %v", doc, err)
	}
}

// TestContainer_GetString 验证嵌套字段和缺失路径的默认值。
func TestContainer_GetString(t *testing.T) {
	doc := jsondata.Wrap(map[string]interface{}{"商品": map[string]interface{}{"名称": "梨"}})
	if got := doc.GetString("商品.名称"); got != "梨" {
		t.Errorf("得到 %v，期望 %v", got, "梨")
	}
	if got := doc.GetString("商品.缺失"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestContainer_E取文本 验证嵌套字段和缺失路径的默认值。
func TestContainer_E取文本(t *testing.T) {
	doc := jsondata.Wrap(map[string]interface{}{"商品": map[string]interface{}{"名称": "梨"}})
	if got := doc.E取文本("商品.名称"); got != "梨" {
		t.Errorf("得到 %v，期望 %v", got, "梨")
	}
	if got := doc.E取文本("商品.缺失"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestContainer_GetInt 验证嵌套字段和缺失路径的默认值。
func TestContainer_GetInt(t *testing.T) {
	doc := jsondata.Wrap(map[string]interface{}{"商品": map[string]interface{}{"数量": int64(8)}})
	if got := doc.GetInt("商品.数量"); got != int64(8) {
		t.Errorf("得到 %v，期望 %v", got, int64(8))
	}
	if got := doc.GetInt("商品.缺失"); got != int64(0) {
		t.Errorf("得到 %v，期望 %v", got, int64(0))
	}
}

// TestContainer_E取值 验证嵌套字段和缺失路径的默认值。
func TestContainer_E取值(t *testing.T) {
	doc := jsondata.Wrap(map[string]interface{}{"商品": map[string]interface{}{"数量": int64(8)}})
	if got := doc.E取值("商品.数量"); got != int64(8) {
		t.Errorf("得到 %v，期望 %v", got, int64(8))
	}
	if got := doc.E取值("商品.缺失"); got != int64(0) {
		t.Errorf("得到 %v，期望 %v", got, int64(0))
	}
}

// TestContainer_GetBool 验证嵌套字段和缺失路径的默认值。
func TestContainer_GetBool(t *testing.T) {
	doc := jsondata.Wrap(map[string]interface{}{"商品": map[string]interface{}{"启用": true}})
	if got := doc.GetBool("商品.启用"); got != true {
		t.Errorf("得到 %v，期望 %v", got, true)
	}
	if got := doc.GetBool("商品.缺失"); got != false {
		t.Errorf("得到 %v，期望 %v", got, false)
	}
}

// TestContainer_E取逻辑值 验证嵌套字段和缺失路径的默认值。
func TestContainer_E取逻辑值(t *testing.T) {
	doc := jsondata.Wrap(map[string]interface{}{"商品": map[string]interface{}{"启用": true}})
	if got := doc.E取逻辑值("商品.启用"); got != true {
		t.Errorf("得到 %v，期望 %v", got, true)
	}
	if got := doc.E取逻辑值("商品.缺失"); got != false {
		t.Errorf("得到 %v，期望 %v", got, false)
	}
}

// TestContainer_ToInt 验证文本值和空接收者的返回结果。
func TestContainer_ToInt(t *testing.T) {
	var empty *jsondata.Container
	if got := empty.ToInt(); got != -1 {
		t.Errorf("得到 %v，期望 %v", got, -1)
	}
	if got := jsondata.Wrap("42").ToInt(); got != 42 {
		t.Errorf("得到 %v，期望 %v", got, 42)
	}
	if got := jsondata.Wrap("abc").ToInt(); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestContainer_ToString 验证文本值和空接收者的返回结果。
func TestContainer_ToString(t *testing.T) {
	var empty *jsondata.Container
	if got := empty.ToString(); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := jsondata.Wrap("中文").ToString(); got != "中文" {
		t.Errorf("得到 %v，期望 %v", got, "中文")
	}
}

// TestContainer_GetArrayAllData 核对数组顺序、长度及找不到数组时的两种返回值。
func TestContainer_GetArrayAllData(t *testing.T) {
	doc := jsondata.Wrap(map[string]interface{}{"items": []interface{}{"茶", "梨"}})
	items := doc.GetArrayAllData("items")
	if len(items) != 2 || items[0].Data() != "茶" || items[1].Data() != "梨" {
		t.Fatalf("子项 %v", items)
	}
	if doc.GetArrayCount("items") != 2 || doc.GetArrayCount("other") != 0 || doc.GetArrayAllData("other") != nil {
		t.Error("数组长度或缺失路径处理错误")
	}
}

// TestContainer_ArrayI 原位创建子数组并拒绝越界位置。
func TestContainer_ArrayI(t *testing.T) {
	doc := jsondata.Wrap([]interface{}{1})
	child, err := doc.ArrayI(0)
	if err != nil || child.String() != "[]" || doc.String() != "[[]]" {
		t.Fatalf("子节点 %v，容器 %v，错误 %v", child, doc, err)
	}
	if _, err = doc.ArrayI(1); err != jsondata.ErrOutOfBounds {
		t.Errorf("越界错误 %v", err)
	}
}

// TestContainer_MergeFn 冲突回调先接收原值再接收传入值。
func TestContainer_MergeFn(t *testing.T) {
	doc := jsondata.Wrap(map[string]interface{}{"n": 1})
	source := jsondata.Wrap(map[string]interface{}{"n": 2})
	if err := doc.MergeFn(source, func(a, b interface{}) interface{} { return a.(int)*10 + b.(int) }); err != nil {
		t.Fatal(err)
	}
	if doc.Path("n").Data() != 12 {
		t.Fatalf("合并结果 %v", doc)
	}
}

// TestContainer_ArrayAppendP 点分路径的追加、读取、删除、计数和边界错误。
func TestContainer_ArrayAppendP(t *testing.T) {
	doc := jsondata.New()
	if err := doc.ArrayAppendP("叶", "tree.items"); err != nil {
		t.Fatal(err)
	}
	if size, err := doc.ArrayCountP("tree.items"); err != nil || size != 1 {
		t.Fatalf("初始长度 %d，错误 %v", size, err)
	}
	if item, err := doc.ArrayElementP(0, "tree.items"); err != nil || item.Data() != "叶" {
		t.Fatalf("元素 %v，错误 %v", item, err)
	}
	if err := doc.ArrayRemoveP(0, "tree.items"); err != nil {
		t.Fatal(err)
	}
	if size, err := doc.ArrayCountP("tree.items"); err != nil || size != 0 {
		t.Fatalf("清空长度 %d，错误 %v", size, err)
	}
	if err := doc.ArrayRemoveP(0, "tree.items"); err != jsondata.ErrOutOfBounds {
		t.Errorf("越界删除 %v", err)
	}
	if _, err := doc.ArrayElementP(-1, "tree.items"); err != jsondata.ErrOutOfBounds {
		t.Errorf("负下标 %v", err)
	}
	if _, err := doc.ArrayCountP("tree"); err != jsondata.ErrNotArray {
		t.Errorf("目标非数组 %v", err)
	}
}

// TestContainer_MarshalJSON_error 不可序列化的值由 MarshalJSON 报错，便捷方法返回 null。
func TestContainer_MarshalJSON_error(t *testing.T) {
	doc := jsondata.Wrap(make(chan int))
	if _, err := doc.MarshalJSON(); err == nil {
		t.Error("通道不应被编码")
	}
	for _, v := range []string{doc.String(), doc.StringIndent("", "  "), string(doc.EncodeJSON())} {
		if v != "null" {
			t.Errorf("得到 %q，期望 null", v)
		}
	}
}
