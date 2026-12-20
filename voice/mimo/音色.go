package mimo

import "github.com/duolabmeng6/goefun/v2/voice"

// MiMo 内置音色 ID。
const (
	Default  = "mimo_default"
	Bingtang = "冰糖"
	Moli     = "茉莉"
	Suda     = "苏打"
	Baihua   = "白桦"
	Mia      = "Mia"
	Chloe    = "Chloe"
	Milo     = "Milo"
	Dean     = "Dean"
)

// Voices 返回 MiMo 预置音色的独立列表，包括名称、语言和性别。
func Voices() []voice.Voice {
	return []voice.Voice{
		{ID: Default, Name: "MiMo-默认", Language: "cluster-dependent"},
		{ID: Bingtang, Name: Bingtang, Language: "Chinese", Gender: "Female"},
		{ID: Moli, Name: Moli, Language: "Chinese", Gender: "Female"},
		{ID: Suda, Name: Suda, Language: "Chinese", Gender: "Male"},
		{ID: Baihua, Name: Baihua, Language: "Chinese", Gender: "Male"},
		{ID: Mia, Name: Mia, Language: "English", Gender: "Female"},
		{ID: Chloe, Name: Chloe, Language: "English", Gender: "Female"},
		{ID: Milo, Name: Milo, Language: "English", Gender: "Male"},
		{ID: Dean, Name: Dean, Language: "English", Gender: "Male"},
	}
}
