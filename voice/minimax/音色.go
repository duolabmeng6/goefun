package minimax

import "github.com/duolabmeng6/goefun/v3/voice"

// Voices 按音色表原顺序返回独立列表，位置加一即为表中的序号。可选传入语言名筛选，如“中文 (粤语)”。
func Voices(languages ...string) []voice.Voice {
	var out []voice.Voice
	for _, v := range catalog {
		match := len(languages) == 0
		for _, language := range languages {
			if language == v.language {
				match = true
				break
			}
		}
		if match {
			out = append(out, systemVoice(v.id, v.language, v.name))
		}
	}
	return out
}

// LookupVoice 按大小写精确匹配 ID，未找到时返回零值和 false。
func LookupVoice(id string) (voice.Voice, bool) {
	for _, v := range catalog {
		if v.id == id {
			return systemVoice(v.id, v.language, v.name), true
		}
	}
	return voice.Voice{}, false
}

// systemVoice 将音色目录中的字段组合为跨厂商共用的描述。
func systemVoice(id, language, name string) voice.Voice {
	return voice.Voice{ID: id, Language: language, Name: name, Note: language + " / " + name}
}
