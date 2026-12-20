package glm

import "github.com/duolabmeng6/goefun/v2/voice"

// 智谱系统音色 ID。
const (
	Female   = "female"
	Male     = "male"
	Tongtong = "tongtong"
	Chuichui = "chuichui"
	Xiaochen = "xiaochen"
	Jam      = "jam"
	Kazi     = "kazi"
	Douji    = "douji"
	Luodo    = "luodo"
)

// Voices 返回智谱系统音色的独立列表。可将 ID 传给 voice 参数。
func Voices() []voice.Voice {
	return []voice.Voice{
		{ID: Female, Name: "female", Note: "系统音色"},
		{ID: Male, Name: "male", Note: "系统音色"},
		{ID: Tongtong, Name: "彤彤", Note: "默认音色"},
		{ID: Chuichui, Name: "锤锤", Note: "系统音色"},
		{ID: Xiaochen, Name: "小陈", Note: "系统音色"},
		{ID: Jam, Name: "jam", Note: "系统音色"},
		{ID: Kazi, Name: "kazi", Note: "系统音色"},
		{ID: Douji, Name: "douji", Note: "系统音色"},
		{ID: Luodo, Name: "luodo", Note: "系统音色"},
	}
}
