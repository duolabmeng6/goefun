package pinyin

import "github.com/mozillazg/go-pinyin"

// E拼音处理类 提供拼音相关处理功能，如获取单字的所有发音、获取拼音的首字母等。
type E拼音处理类 struct{}

// E取所有发音 返回首个码点的全部拼音。可选择是否带声调，空文本或查不到读音时返回空切片。
func (E拼音处理类) E取所有发音(欲取拼音的文本 string, 包含声调 bool) []string {
	if len(欲取拼音的文本) >= 1 {
		所有拼音 := E取拼音(string([]rune(欲取拼音的文本)[0]), 包含声调, true)
		if len(所有拼音) >= 1 {
			return 所有拼音[0]
		}
	}
	return []string{}
}

// E取拼音 按汉字依次返回拼音列表，跳过没有读音的字符。
//
// 第二个参数控制是否标注声调，第三个参数控制是否列出多种读音。
func E取拼音(欲取拼音的文本 string, 包含声调 bool, 启用多音字 bool) [][]string {
	a := pinyin.NewArgs()
	if 包含声调 {
		a.Style = pinyin.Tone
	}
	a.Heteronym = 启用多音字
	return pinyin.Pinyin(欲取拼音的文本, a)
}

// E取首拼 返回各汉字拼音的首字母，跳过没有读音的字符。启用多音字时一个字可对应多个结果，首字母可能重复。
func E取首拼(欲取拼音的文本 string, 启用多音字 bool) [][]string {
	a := pinyin.NewArgs()
	a.Style = pinyin.FirstLetter
	a.Heteronym = 启用多音字
	return pinyin.Pinyin(欲取拼音的文本, a)
}
