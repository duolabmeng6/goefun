package keyvalue

import (
	"github.com/duolabmeng6/goefun/v3/convert"
	"github.com/duolabmeng6/goefun/v3/file"
	"github.com/duolabmeng6/goefun/v3/jsondata"
)

// EJson 以 jsondata 容器存放 JSON 数据。并发写入需由调用者同步。
type EJson struct {
	Json *jsondata.Container
}

// H 表示以字符串为键的通用映射。
type H map[string]interface{}

// New存取键值表 创建空键值表，支持用点号分隔的嵌套路径。
func New存取键值表() *EJson {
	return new(EJson).Init()
}

// NewJson 创建已初始化的 JSON 键值表，与 [New存取键值表] 等效。
func NewJson() *EJson {
	return New存取键值表()
}

// Init 初始化空对象并返回接收者。对已有对象调用会替换全部数据。
func (this *EJson) Init() *EJson {
	this.Json = jsondata.New()
	return this
}

// Clear 用空对象替换原内容并返回接收者。
func (this *EJson) Clear() *EJson {
	return this.Init()
}

// Del 删除点路径对应的键，路径不存在或无法删除时返回错误。
func (this *EJson) Del(key string) error {
	return this.Json.DeleteP(key)
}

// E删除 按点路径删除键，返回删除错误。与 [EJson.Del] 等效。
func (this *EJson) E删除(key string) error {
	return this.Del(key)
}

// GetString 按点路径取值并转换为文本。路径不存在时返回空串。
func (this *EJson) GetString(key string) string {
	return this.Json.GetString(key)
}

// E取文本 按点路径取文本，找不到时返回空串。参见 [EJson.GetString]。
func (this *EJson) E取文本(key string) string {
	return this.GetString(key)
}

// GetInt 按点路径取值，再用 [convert.E到整数] 将数值、文本或逻辑值转成 int64。
// 小数向零截断，true 返回 1。缺键、null 或无法转换时返回 0。
func (this *EJson) GetInt(key string) int64 {
	return convert.E到整数(this.Json.Path(key).Data())
}

// E取值 按点路径读取整数。转换规则见 [EJson.GetInt]。
func (this *EJson) E取值(key string) int64 {
	return this.GetInt(key)
}

// GetBool 读取布尔值，缺少路径时返回 false。存在但类型不是 bool 时会 panic。
func (this *EJson) GetBool(key string) bool {
	node := this.Json.Path(key)
	return node != nil && node.Data().(bool)
}

// E取逻辑值 按点路径读取布尔值，找不到时返回 false，值类型不符时会 panic。
func (this *EJson) E取逻辑值(key string) bool {
	return this.GetBool(key)
}

// Set 按点路径设置值，写入失败时忽略错误。需要确认结果时请读回。
func (this *EJson) Set(key string, value interface{}) {
	_, _ = this.Json.SetP(value, key)
}

// SetArray 向指定路径的数组末尾追加一个值，忽略底层追加错误。
func (this *EJson) SetArray(key string, value interface{}) {
	_ = this.Json.ArrayAppendP(value, key)
}

// Data 返回底层数据。映射与切片直接引用现有内容，修改会影响原对象。
func (this *EJson) Data() interface{} {
	return this.Json.Data()
}

// LoadFromJsonFile 读取并解析 JSON 文件，替换当前内容。
//
// 返回 true 表示解析失败，false 表示成功。函数忽略文件读取错误，失败后应重新初始化再写入。
func (this *EJson) LoadFromJsonFile(filepath string) bool {
	var err error
	this.Json, err = jsondata.ParseJSON(file.E读入文件(filepath))
	return err != nil
}

// LoadFromJsonString 解析 JSON 文本并替换当前内容。返回 true 表示失败，false 表示成功。
func (this *EJson) LoadFromJsonString(data string) bool {
	var err error
	this.Json, err = jsondata.ParseJSON([]byte(data))
	return err != nil
}

// ToJson 将当前数据编码为 JSON 字符串。参数为 true 时使用两个空格缩进。
func (this *EJson) ToJson(是否修饰 bool) string {
	if 是否修饰 {
		return this.Json.StringIndent("", "  ")
	}
	return this.Json.String()
}

// E到JSON 返回当前键值表的 JSON 文本。传 true 可获得带缩进的结果，参见 [EJson.ToJson]。
func (this *EJson) E到JSON(是否修饰 bool) string {
	return this.ToJson(是否修饰)
}

// GetArrayCount 返回指定路径的数组长度，路径不存在或值不是数组时返回 0。
func (this *EJson) GetArrayCount(s string) int {
	return this.Json.GetArrayCount(s)
}

// GetArrayAllData 返回指定路径下的各个子项。数组保持原顺序，对象成员的顺序不固定。
func (this *EJson) GetArrayAllData(s string) []*jsondata.Container {
	return this.Json.GetArrayAllData(s)
}
