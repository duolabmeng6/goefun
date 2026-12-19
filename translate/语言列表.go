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

// E取全部名称对照数组 按内置顺序生成新的选项列表，Name 由旗帜符号和中文名组成，Value 为区域标识。
func (c *G语言列表) E取全部名称对照数组() []E语言列表数据 {
	// 生成数组 [{name: '自动检测', value: 'auto'}]

	arr := []E语言列表数据{}

	for _, 语言 := range c.E获取全部语言() {
		//println(语言.ChineseName, 语言.EnglishName, 语言.FlagEmoji)
		arr = append(arr, E语言列表数据{
			Name:  语言.FlagEmoji + 语言.ChineseName,
			Value: 语言.LocaleIdentifier,
		})
	}
	return arr
}

// E从区域标识取接口标识 取第一个匹配区域标识的语言，按英文名称忽略大小写查找服务编码。映射为空或查找失败时返回原标识。
func (c *G语言列表) E从区域标识取接口标识(区域标识符 string, 转换结构体 map[string]string) string {
	语言名称 := ""
	for _, 语言 := range c.E获取全部语言() {
		if 语言.LocaleIdentifier == 区域标识符 {
			语言名称 = 语言.EnglishName
			break
		}
	}
	if 语言名称 == "" {
		return 区域标识符
	}
	if 转换结构体 == nil {
		return 区域标识符
	}
	// 转换结构体 不要区分大小写获取key
	for k, v := range 转换结构体 {
		if strings.EqualFold(k, 语言名称) {
			return v
		}
	}

	return 区域标识符
}
