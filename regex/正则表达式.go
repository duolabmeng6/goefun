package regex

import "regexp"

// E正则表达式 保存编译后的表达式和最近的搜索结果。
type E正则表达式 struct {
	r   *regexp.Regexp
	res [][]string
	// Count 是完整匹配的数量。
	Count int
	// SubmatchCount2 包括完整匹配及捕获组。
	SubmatchCount2 int
	正则表达式文本        string
	被搜索的文本         string
}

// New正则表达式 编译表达式并查找所有不重叠的匹配，返回结果对象和是否找到匹配。表达式无效时会 panic。
func New正则表达式(正则表达式文本 string, 被搜索的文本 string) (*E正则表达式, bool) {
	t := new(E正则表达式)
	b := t.E创建(正则表达式文本, 被搜索的文本)
	return t, b
}

// E创建 重新编译表达式并搜索给定文本，找到匹配时返回 true。
//
// 使用 [regexp.MustCompile] 编译，语法错误会 panic。未命中时应先检查返回值，再访问匹配项。
func (this *E正则表达式) E创建(正则表达式文本 string, 被搜索的文本 string) bool {
	this.正则表达式文本 = 正则表达式文本
	this.被搜索的文本 = 被搜索的文本

	this.r = nil
	this.r = regexp.MustCompile(正则表达式文本)
	this.res = this.r.FindAllStringSubmatch(被搜索的文本, -1)
	this.Count = len(this.res)
	if this.Count == 0 {
		return false
	}
	this.SubmatchCount2 = len(this.res[0])
	return true
}

// E取匹配数量 返回完整匹配的数量，无匹配时返回 0。
func (this *E正则表达式) E取匹配数量() int {
	return len(this.res)
}

// E取匹配文本 返回指定匹配项的完整文本。下标从 0 起算，越界会 panic。
func (this *E正则表达式) E取匹配文本(匹配索引 int) string {
	return this.res[匹配索引][0]
}

// E取子匹配文本 返回指定匹配及分组的文本，任一下标越界时返回空串。
//
// 匹配下标从 0 开始。分组 0 表示完整匹配，第一个捕获组为 1。
func (this *E正则表达式) E取子匹配文本(匹配索引 int, 子表达式索引 int) string {
	if -1 >= 匹配索引 || -1 >= 子表达式索引 {
		return ""
	}
	if this.Count <= 匹配索引 || this.SubmatchCount2 <= 子表达式索引 {
		return ""
	}

	return this.res[匹配索引][子表达式索引]
}

// E取子匹配数量 返回最后一次成功匹配的分组数，包含代表完整匹配的第 0 组。
//
// 复用对象且最近一次搜索没有命中时，字段可能仍保留上次的数量。
func (this *E正则表达式) E取子匹配数量() int {
	return this.SubmatchCount2
}

// GetResult 返回内部匹配切片，每行首项为完整匹配，后续为各捕获组。修改返回值也会影响该对象。
func (this *E正则表达式) GetResult() [][]string {
	return this.res
}

// E替换 在原始搜索文本中替换全部匹配并返回新文本。替换串可用 $1 等引用捕获组，不改变已有匹配结果。
//
// 零值按空表达式和空文本处理。若 [E正则表达式.E创建] 因语法错误触发 panic，请重新创建成功后再替换，否则仍会 panic。
func (this *E正则表达式) E替换(用作替换的文本 string) string {
	r := this.r
	if r == nil {
		r, _ = regexp.Compile(this.正则表达式文本)
	}
	return r.ReplaceAllString(this.被搜索的文本, 用作替换的文本)
}
