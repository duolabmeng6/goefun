package translate

import (
	_ "embed"
	"encoding/json"
	"strings"
	"sync"
)

// G语言列表 保存内置的区域与语言信息。实例由 [New语言列表] 共享。
type G语言列表 struct {
	E语言数组 []E语言列表结构
}

// E语言列表结构 保存语言名称、区域代码、显示符号和语音名称。
type E语言列表结构 struct {
	ChineseName      string `json:"chineseName"`
	EnglishName      string `json:"englishName"`
	LocalName        string `json:"localName"`
	FlagEmoji        string `json:"flagEmoji"`
	LocaleIdentifier string `json:"localeIdentifier"`
	VoiceName        string `json:"voiceName"`
}

//go:embed 语言列表.json
var 语言列表json []byte

var (
	instance *G语言列表
	once     sync.Once
)

// New语言列表 首次调用时从内置 JSON 初始化语言列表，之后返回同一实例。请把共享数据视为只读。
func New语言列表() *G语言列表 {
	once.Do(func() {
		instance = &G语言列表{}
		if err := json.Unmarshal(语言列表json, &instance.E语言数组); err != nil {
			panic(err)
		}
	})
	return instance
}

// E获取全部语言 返回内置语言记录的原始切片。修改切片元素会影响其他调用者。
func (c *G语言列表) E获取全部语言() []E语言列表结构 {
	return c.E语言数组
}

// E语言列表数据 是用于选择语言的显示名称和区域标识对。
type E语言列表数据 struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// E取全部名称对照数组 按语言列表顺序生成新的选项，Name 由旗帜符号和中文名组成，Value 为区域标识。
// 列表为空时返回非 nil 的空切片。
func (c *G语言列表) E取全部名称对照数组() []E语言列表数据 {
	语言数组 := c.E获取全部语言()
	arr := make([]E语言列表数据, len(语言数组))
	// 以一块连续的字符串存放本次选项的显示名称，返回的选项与原列表相互独立。
	var names strings.Builder
	size := 0
	for i := range 语言数组 {
		size += len(语言数组[i].FlagEmoji) + len(语言数组[i].ChineseName)
	}
	names.Grow(size)
	for i := range 语言数组 {
		语言 := &语言数组[i]
		start := names.Len()
		names.WriteString(语言.FlagEmoji)
		names.WriteString(语言.ChineseName)
		arr[i] = E语言列表数据{Name: names.String()[start:], Value: 语言.LocaleIdentifier}
	}
	return arr
}

// E从区域标识取接口标识 取区域标识完全相同的第一条记录，按其英文名称查找服务编码。
// 优先使用与英文名称完全相同的键，否则在 [strings.EqualFold] 匹配的键中取按字节排序最小的键。
// 匹配到的空字符串也是有效编码。英文名称为空或查找失败时返回原区域标识。
func (c *G语言列表) E从区域标识取接口标识(区域标识符 string, 转换结构体 map[string]string) string {
	语言名称 := ""
	for i := range c.E语言数组 {
		语言 := &c.E语言数组[i]
		if 语言.LocaleIdentifier == 区域标识符 {
			语言名称 = 语言.EnglishName
			break
		}
	}
	if 语言名称 == "" {
		return 区域标识符
	}
	if 编码, ok := 转换结构体[语言名称]; ok {
		return 编码
	}
	最小键 := ""
	结果 := 区域标识符
	for 键, 编码 := range 转换结构体 {
		if (最小键 == "" || 键 < 最小键) && strings.EqualFold(键, 语言名称) {
			最小键, 结果 = 键, 编码
		}
	}
	return 结果
}
