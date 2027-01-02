package minimax

import (
	"slices"
	"sync"
	"sync/atomic"

	"github.com/duolabmeng6/goefun/v2/voice"
)

// 每组只包含语种相同的连续音色。记录下一组的起点，保留目录顺序，允许同一语种分散在多组。
var languageEnds = sync.OnceValue(func() []int {
	var rows []int
	for i := range catalog {
		if i+1 == len(catalog) || catalog[i+1].language != catalog[i].language {
			rows = append(rows, i+1)
		}
	}
	return rows
})

// voiceBook 在请求完整列表后供其他调用只读共享。索引只含目录中的 ID。
type voiceBook struct {
	list []voice.Voice
	ids  map[string]*voice.Voice
}

// 查询单项或筛选语种时读取现有索引，不触发完整列表的构造。
var opened atomic.Pointer[voiceBook]

var fullList = sync.OnceValue(func() []voice.Voice {
	b := &voiceBook{
		list: make([]voice.Voice, len(catalog)),
		ids:  make(map[string]*voice.Voice, len(catalog)),
	}
	for i := range catalog {
		b.list[i] = systemVoice(i)
		b.ids[b.list[i].ID] = &b.list[i]
	}
	opened.Store(b)
	return b.list
})

// Voices 按音色表原顺序返回独立列表，位置加一即为表中的序号。可选传入语言名筛选，如“中文 (粤语)”。
func Voices(languages ...string) []voice.Voice {
	if len(languages) == 0 {
		return slices.Clone(fullList())
	}
	var out []voice.Voice
	b := opened.Load()
	start := 0
	for _, end := range languageEnds() {
		if slices.Contains(languages, catalog[start].language) {
			if b != nil {
				out = append(out, b.list[start:end]...)
			} else {
				out = slices.Grow(out, end-start)
				for i := start; i < end; i++ {
					out = append(out, systemVoice(i))
				}
			}
		}
		start = end
	}
	return out
}

// LookupVoice 按大小写精确匹配 ID，未找到时返回零值和 false。
func LookupVoice(id string) (voice.Voice, bool) {
	if b := opened.Load(); b != nil {
		v, ok := b.ids[id]
		if !ok {
			return voice.Voice{}, false
		}
		return *v, true
	}
	for i := range catalog {
		if catalog[i].id == id {
			return systemVoice(i), true
		}
	}
	return voice.Voice{}, false
}

// systemVoice 返回指定行的描述，不复制整个数组。
func systemVoice(i int) voice.Voice {
	v := &catalog[i]
	return voice.Voice{ID: v.id, Language: v.language, Name: v.name, Note: v.language + " / " + v.name}
}
