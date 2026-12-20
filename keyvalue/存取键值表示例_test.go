package keyvalue_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v2/keyvalue"
)

// 创建键值表并写入一个字段。
func ExampleNewJson() {
	table := keyvalue.NewJson()
	table.Set("姓名", "小林")
	fmt.Println(table.GetString("姓名"))
	// Output:
	// 小林
}

// 创建键值表并写入一个字段。
func ExampleNew存取键值表() {
	table := keyvalue.New存取键值表()
	table.Set("姓名", "小林")
	fmt.Println(table.GetString("姓名"))
	// Output:
	// 小林
}

// 得到一个空对象。
func ExampleEJson_Init() {
	var table keyvalue.EJson
	table.Init()
	fmt.Println(table.ToJson(false))
	// Output:
	// {}
}

// 得到一个空对象。
func ExampleEJson_Clear() {
	table := keyvalue.NewJson()
	table.Set("x", 1)
	table.Clear()
	fmt.Println(table.ToJson(false))
	// Output:
	// {}
}

// 删除嵌套对象中的一个键。
func ExampleEJson_Del() {
	table := keyvalue.NewJson()
	table.Set("user.name", "甲")
	if err := table.Del("user.name"); err != nil {
		panic(err)
	}
	fmt.Println(table.ToJson(false))
	// Output:
	// {"user":{}}
}

// 删除嵌套对象中的一个键。
func ExampleEJson_E删除() {
	table := keyvalue.NewJson()
	table.Set("user.name", "甲")
	if err := table.E删除("user.name"); err != nil {
		panic(err)
	}
	fmt.Println(table.ToJson(false))
	// Output:
	// {"user":{}}
}

// 用点路径读取名称。
func ExampleEJson_GetString() {
	table := keyvalue.NewJson()
	table.Set("data.name", "甲")
	fmt.Println(table.GetString("data.name"))
	// Output:
	// 甲
}

// 用点路径读取名称。
func ExampleEJson_E取文本() {
	table := keyvalue.NewJson()
	table.Set("data.name", "甲")
	fmt.Println(table.E取文本("data.name"))
	// Output:
	// 甲
}

// 用点路径读取数字文本并转为整数。
func ExampleEJson_GetInt() {
	table := keyvalue.NewJson()
	table.Set("data.count", "42")
	fmt.Println(table.GetInt("data.count"))
	// Output:
	// 42
}

// 从 JSON 的数字和文本字段读取整数。
func ExampleEJson_E取值() {
	table := keyvalue.NewJson()
	if table.LoadFromJsonString(`{"订单":{"件数":"42","单价":19.8}}`) {
		panic("订单格式错误")
	}
	fmt.Println(table.E取值("订单.件数"), table.E取值("订单.单价"))
	// Output: 42 19
}

// 用点路径读取开关状态。
func ExampleEJson_GetBool() {
	table := keyvalue.NewJson()
	table.Set("data.ok", true)
	fmt.Println(table.GetBool("data.ok"))
	// Output:
	// true
}

// 用点路径读取开关状态。
func ExampleEJson_E取逻辑值() {
	table := keyvalue.NewJson()
	table.Set("data.ok", true)
	fmt.Println(table.E取逻辑值("data.ok"))
	// Output:
	// true
}

// 设置两级键值。
func ExampleEJson_Set() {
	table := keyvalue.NewJson()
	table.Set("user.id", 7)
	fmt.Println(table.ToJson(false))
	// Output:
	// {"user":{"id":7}}
}

// 依次追加两个元素。
func ExampleEJson_SetArray() {
	table := keyvalue.NewJson()
	table.SetArray("items", "甲")
	table.SetArray("items", "乙")
	fmt.Println(table.ToJson(false))
	// Output:
	// {"items":["甲","乙"]}
}

// 通过类型断言读取底层对象。
func ExampleEJson_Data() {
	table := keyvalue.NewJson()
	table.Set("a", "甲")
	obj, ok := table.Data().(map[string]any)
	fmt.Println(ok, obj["a"])
	// Output:
	// true 甲
}

// 检查返回的失败标志再读取字段。
func ExampleEJson_LoadFromJsonString() {
	table := keyvalue.NewJson()
	if table.LoadFromJsonString(`{"n":3}`) {
		panic("解析失败")
	}
	fmt.Println(table.GetInt("n"))
	// Output:
	// 3
}

// 读取临时配置文件。
func ExampleEJson_LoadFromJsonFile() {
	table := keyvalue.NewJson()
	dir, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "app.json")
	if err := os.WriteFile(file, []byte(`{"port":8080}`), 0600); err != nil {
		panic(err)
	}
	if table.LoadFromJsonFile(file) {
		panic("读取失败")
	}
	fmt.Println(table.GetInt("port"))
	// Output:
	// 8080
}

// 生成紧凑的 JSON 对象。
func ExampleEJson_ToJson() {
	table := keyvalue.NewJson()
	table.Set("ok", true)
	fmt.Println(table.ToJson(false))
	// Output:
	// {"ok":true}
}

// 生成紧凑的 JSON 对象。
func ExampleEJson_E到JSON() {
	table := keyvalue.NewJson()
	table.Set("ok", true)
	fmt.Println(table.E到JSON(false))
	// Output:
	// {"ok":true}
}

// 统计数组成员数量。
func ExampleEJson_GetArrayCount() {
	table := keyvalue.NewJson()
	table.SetArray("items", "甲")
	table.SetArray("items", "乙")
	fmt.Println(table.GetArrayCount("items"))
	// Output:
	// 2
}

// 依次读取数组内容。
func ExampleEJson_GetArrayAllData() {
	table := keyvalue.NewJson()
	table.SetArray("items", "甲")
	table.SetArray("items", "乙")
	for _, item := range table.GetArrayAllData("items") {
		fmt.Println(item.Data())
	}
	// Output:
	// 甲
	// 乙
}
