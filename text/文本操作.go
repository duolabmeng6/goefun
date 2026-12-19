package text

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v3/convert"
	"github.com/duolabmeng6/goefun/v3/random"
)

// E字符 将有符号字节先转为无符号字节，再返回相应 Unicode 码点的字符串。
func E字符(欲取其字符的字符代码 int8) string {
	return string(byte(欲取其字符的字符代码))
}

// E取代码 返回文本首个码点的整数值，空文本返回 0。
func E取代码(欲取字符代码的文本 string) int {
	for _, char := range 欲取字符代码的文本 {
		return int(char)
	}
	return 0
}

// E到大写 返回按 Unicode 大写规则转换后的文本。
func E到大写(value string) string {
	return strings.ToUpper(value)
}

// E到小写 返回按 Unicode 小写规则转换后的文本。
func E到小写(value string) string {
	return strings.ToLower(value)
}

// E到全角 将 ASCII 空格和可见字符转为全角，保留其他字符。
func E到全角(value string) string {
	return strings.Map(func(r rune) rune {
		if r == ' ' {
			return '　'
		}
		if r >= '!' && r <= '~' {
			return r + 0xFEE0
		}
		return r
	}, value)
}

// E到半角 将全角空格和全角 ASCII 可见字符转为半角。沿用历史行为，U+FF00 也会转为空格。
func E到半角(value string) string {
	return strings.Map(func(r rune) rune {
		if r == '　' {
			return ' '
		}
		if r >= 0xFF00 && r <= 0xFF5E {
			return r - 0xFEE0
		}
		return r
	}, value)
}

// E删首空 删除开头连续的半角空格，保留制表符等其他空白。
func E删首空(欲删除空格的文本 string) string {
	return strings.TrimLeft(欲删除空格的文本, " ")
}

// E删尾空 删除末尾连续的半角空格，保留制表符等其他空白。
func E删尾空(欲删除空格的文本 string) string {
	return strings.TrimRight(欲删除空格的文本, " ")
}

// E删首尾空 删除首尾的 Unicode 空白，保留中间的空白。
func E删首尾空(内容 string) string {
	return strings.TrimSpace(内容)
}

// E删全部空 删除文本中的所有 Unicode 空白，包括换行和制表符。
func E删全部空(内容 string) string {
	return strings.Join(strings.Fields(内容), "")
}

// E文本替换 从指定位置起，用替换文本的前 n 个码点覆盖原文中的 n 个码点。
//
// 位置按码点从 0 起算，n 为替换长度。区间越界、n 小于 1 或替换文本过短时，返回原文，保留无效字节。
// 覆盖成功时，保留部分和替换部分的每个无效 UTF-8 字节都按一个 U+FFFD 处理。
func E文本替换(欲被替换的文本 string, 起始替换位置, 替换长度 int, 用作替换的文本 string) string {
	r, sub := 欲被替换的文本, 用作替换的文本
	if 起始替换位置 < 0 || 替换长度 <= 0 || 替换长度 > len(r)-起始替换位置 {
		return r
	}
	k, ok := 字节偏移(sub, int64(替换长度))
	if !ok {
		return r
	}
	i, _ := 字节偏移(r, int64(起始替换位置))
	n, ok := 字节偏移(r[i:], int64(替换长度))
	if !ok {
		return r
	}
	if i == 0 && n == len(r) {
		return 码点片段(sub[:k], len(sub))
	}
	return 拼接码点(r[:i], sub[:k], r[i+n:])
}

// 拼接码点 分段解码后拼接，避免相邻的损坏字节拼成有效码点。
func 拼接码点(left, sub, right string) string {
	if utf8.ValidString(left) && utf8.ValidString(sub) && utf8.ValidString(right) {
		return left + sub + right
	}
	result := make([]rune, 0, 码点数(left)+码点数(sub)+码点数(right))
	for _, part := range [...]string{left, sub, right} {
		for _, r := range part {
			result = append(result, r)
		}
	}
	return string(result)
}

// E子文本替换 从指定字节位置开始替换非重叠子串，首字节位置为 1。起点小于 1 时从头开始。
// 次数为 0、查找串为空或起点越界时不替换。负次数表示不限，最后一个参数为 false 时忽略大小写。
func E子文本替换(欲被替换的文本, 欲被替换的子文本, 用作替换的子文本 string, 进行替换的起始位置, 替换进行的次数 int, 是否区分大小写 bool) string {
	if 替换进行的次数 == 0 || 欲被替换的子文本 == "" || 进行替换的起始位置 > len(欲被替换的文本) {
		return 欲被替换的文本
	}
	start := 0
	if 进行替换的起始位置 > 1 {
		start = 进行替换的起始位置 - 1
	}
	part := 欲被替换的文本[start:]
	literal := 是否区分大小写
	// strings.Replace 即使限次也会先统计所有匹配。超过 1 MiB 的查找串仍由正则检查大小。
	if !literal && 替换进行的次数 < 0 && len(欲被替换的子文本) <= 1<<20 {
		// 正则会拒绝无效的 UTF-8 查找串，并让 U+FFFD 匹配原文中的无效字节。
		first := strings.IndexFunc(欲被替换的子文本, func(r rune) bool {
			return r == unicode.ReplacementChar || unicode.SimpleFold(r) != r
		})
		// 正则能利用固定前缀跳过不匹配的文本。
		if first == 0 && len(欲被替换的子文本) <= 32 && utf8.ValidString(欲被替换的子文本) {
			return 折叠替换(欲被替换的文本, 欲被替换的子文本, 用作替换的子文本, start)
		}
		literal = first < 0
	}
	if literal {
		return 欲被替换的文本[:start] + strings.Replace(part, 欲被替换的子文本, 用作替换的子文本, 替换进行的次数)
	}
	re, err := regexp.Compile("(?i)" + regexp.QuoteMeta(欲被替换的子文本))
	if err != nil {
		return 欲被替换的文本
	}
	var result strings.Builder
	result.WriteString(欲被替换的文本[:start])
	last := 0
	for _, m := range re.FindAllStringIndex(part, 替换进行的次数) {
		result.WriteString(part[last:m[0]])
		result.WriteString(用作替换的子文本)
		last = m[1]
	}
	result.WriteString(part[last:])
	return result.String()
}

// 折叠替换 从字节偏移 start 开始按码点数匹配，old 须为非空的有效 UTF-8 字符串。
func 折叠替换(s, old, next string, start int) string {
	width := utf8.RuneCountInString(old)
	var result strings.Builder
	at, last, count := start, 0, 0
	for end := start; end < len(s); {
		_, size := utf8.DecodeRuneInString(s[end:])
		end += size
		count++
		if count < width {
			continue
		}
		if !strings.EqualFold(s[at:end], old) {
			_, step := utf8.DecodeRuneInString(s[at:])
			at += step
			count--
			continue
		}
		if last == 0 && len(next) >= end-at {
			result.Grow(len(s))
		}
		result.WriteString(s[last:at])
		result.WriteString(next)
		last, at, count = end, end, 0
	}
	if last == 0 {
		return s
	}
	result.WriteString(s[last:])
	return result.String()
}

// E取空白文本 返回指定数量的半角空格，次数非正时返回空串。
func E取空白文本(重复次数 int) string {
	return E取重复文本(重复次数, " ")
}

// E取重复文本 将文本连续拼接指定次数。次数非正或文本为空时返回空串。
func E取重复文本(重复次数 int, 待重复文本 string) string {
	if 重复次数 <= 0 {
		return ""
	}
	return strings.Repeat(待重复文本, 重复次数)
}

// E分割文本 用指定分隔串拆分文本，保留相邻分隔符之间的空串。空分隔串按 UTF-8 序列拆分。
func E分割文本(待分割文本 string, 用作分割的文本 string) []string {
	return strings.Split(待分割文本, 用作分割的文本)
}

// E格式化文本 按 [fmt.Sprintf] 的格式和参数生成文本。
func E格式化文本(format string, a ...interface{}) string {
	return fmt.Sprintf(format, a...)
}

// StrCut 用一个美元符号分隔左右标记，提取第一次匹配的内容。
//
// 省略美元符号时取左标记后的全部内容。存在多个美元符号或找不到标记时返回空串。
func StrCut(内容 string, 表达式 string) string {
	left, right, _ := strings.Cut(表达式, "$")
	if strings.Contains(right, "$") {
		return ""
	}
	return E文本取出中间文本(内容, left, right)
}

// E文本取左边 取首次匹配的标记之前的文本。找不到标记返回空串，标记为空返回全文。
func E文本取左边(被查找的文本 string, 欲寻找的文本 string) string {
	return E文本取出中间文本(被查找的文本, "", 欲寻找的文本)
}

// E文本取右边 取首次匹配的标记之后的文本。找不到标记返回空串，标记为空返回全文。
func E文本取右边(被查找的文本 string, 欲寻找的文本 string) string {
	return E文本取出中间文本(被查找的文本, 欲寻找的文本, "")
}

// E文本取出中间文本 取首个左标记与其后首个右标记之间的内容，不含标记。
//
// 任一非空标记未找到时返回空串。左标记为空时从开头取，右标记为空时取到末尾。
func E文本取出中间文本(内容 string, 左边文本 string, 右边文本 string) string {
	_, s, found := strings.Cut(内容, 左边文本)
	if !found {
		return ""
	}
	if 右边文本 != "" {
		s, _, found = strings.Cut(s, 右边文本)
		if !found {
			return ""
		}
	}
	if len(s) == len(内容) {
		return 内容
	}
	return strings.Clone(s)
}

// E文本取随机字母 生成指定长度的随机英文字母串。类型 0、1、2 分别表示小写、大写和大小写混合。
func E文本取随机字母(要取的字符数 int, 字母类型 int) string {
	var str string
	if 字母类型 == 0 {
		str = "abcdefghijklmnopqrstuvwxyz"
	}
	if 字母类型 == 1 {
		str = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	}
	if 字母类型 == 2 {
		str = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	}
	return 随机文本(str, 要取的字符数)
}

// E文本取随机字母和数字 从大小写英文字母与十进制数字中随机选取指定数量的字符。
func E文本取随机字母和数字(要取的字符数 int) string {
	return 随机文本("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ", 要取的字符数)
}

// E文本取随机数字 生成指定长度的十进制数字串，可能以零开头。
func E文本取随机数字(要取的字符数 int) string {
	return 随机文本("0123456789", 要取的字符数)
}

// E文本删左边 从左端删除指定数量的码点，删除长度达到文本长度时返回空串。
func E文本删左边(欲处理文本 string, 删除长度 int64) string {
	i, _ := 字节偏移(欲处理文本, 删除长度)
	return 码点片段(欲处理文本[i:], len(欲处理文本))
}

// E文本删右边 从右端删除指定数量的码点，删除长度达到文本长度时返回空串。
func E文本删右边(欲处理文本 string, 删除长度 int64) string {
	i, _ := 尾部偏移(欲处理文本, 删除长度)
	return 码点片段(欲处理文本[:i], len(欲处理文本))
}

// E文本删中间 从 0 起算的码点偏移处删除指定数量的码点，超出末尾的部分忽略。起点和长度应为非负数。
func E文本删中间(欲处理文本 string, 起始位置 int64, 删除长度 int64) string {
	if 起始位置 < 0 || 删除长度 < 0 {
		return E取文本左边(欲处理文本, 起始位置) + E文本删左边(欲处理文本, 起始位置+删除长度)
	}
	i, _ := 字节偏移(欲处理文本, 起始位置)
	n, _ := 字节偏移(欲处理文本[i:], 删除长度)
	return 拼接码点(欲处理文本[:i], "", 欲处理文本[i+n:])
}

// E文本取出文本中汉字 按原顺序保留文本中属于 Unicode 汉字脚本的码点。
func E文本取出文本中汉字(s string) string {
	return E文本区分_只取汉子(s)
}

// E文本逐字分割 按 Unicode 码点分割文本，每个无效 UTF-8 字节替换为一个 U+FFFD。空串返回非 nil 的空切片。
// 各项共享底层字符串。若只需长期保留其中一项，可用 [strings.Clone] 复制该项，避免占用整段文本的内存。
func E文本逐字分割(s string) []string {
	return strings.Split(码点片段(s, len(s)), "")
}

// E文本颠倒 按 Unicode 码点逆序排列文本，组合字符的各部分也会逆序。每个无效 UTF-8 字节按一个 U+FFFD 处理。
func E文本颠倒(s string) string {
	if !utf8.ValidString(s) {
		runes := []rune(s)
		for from, to := 0, len(runes)-1; from < to; from, to = from+1, to-1 {
			runes[from], runes[to] = runes[to], runes[from]
		}
		return string(runes)
	}

	var result strings.Builder
	result.Grow(len(s))
	for end := len(s); end > 0; {
		start := end - 1
		if b := s[start]; b < utf8.RuneSelf {
			result.WriteByte(b)
		} else {
			for !utf8.RuneStart(s[start]) {
				start--
			}
			result.WriteString(s[start:end])
		}
		end = start
	}
	return result.String()
}

// E文本取随机姓氏 从内置姓氏表中随机选出一个汉字。
func E文本取随机姓氏() string {
	百家姓 := "赵钱孙李周吴郑王冯陈褚卫蒋沈韩杨朱秦尤许何吕施张孔曹严华金魏陶姜戚谢邹喻柏水窦章云苏潘葛奚范彭郎鲁韦昌马苗凤花方俞任袁柳酆鲍史唐费廉岑薛雷贺倪汤滕殷罗毕郝邬安常乐于时傅皮卞齐康伍余元卜顾孟平黄和穆萧尹姚邵湛汪祁毛禹狄米贝明臧计伏成戴谈宋茅庞熊纪舒屈项祝董梁杜阮蓝闵席季麻强贾路娄危江童颜郭梅盛林刁钟徐邱骆高夏蔡田樊胡凌霍虞万支柯昝管卢莫柯房裘缪干解应宗丁宣贲邓郁单杭洪包诸左石崔吉钮龚程嵇邢滑裴陆荣翁荀羊于惠甄曲家封芮羿储靳汲邴糜松井段富巫乌焦巴弓牧隗山谷车侯宓蓬全郗班仰秋仲伊宫宁仇栾暴甘钭历戎祖武符刘景詹束龙叶幸司韶郜黎蓟溥印宿白怀蒲邰从鄂索咸籍赖卓蔺屠蒙池乔阳郁胥能苍双闻莘党翟谭贡劳逄姬申扶堵冉宰郦雍却璩桑桂濮牛寿通边扈燕冀浦尚农温别庄晏柴瞿阎充慕连茹习宦艾鱼容向古易慎戈廖庾终暨居衡步都耿满弘匡国文寇广禄阙东欧殳沃利蔚越夔隆师巩厍聂晁勾敖融冷訾辛阚那简饶空曾毋沙乜养鞠须丰巢关蒯相查后荆红游竺权逮盍益桓公"
	return 随机文本(百家姓, 1)
}

// E文本自动补零 将文本转为整数并在左侧补零到指定的最小宽度，已有位数超过宽度时不截断。
func E文本自动补零(s string, len int) string {
	return E格式化文本("%0*d", len, convert.E到整数(s))
}

// E文本是否为小写字母 报告文本中是否至少包含一个 Unicode 小写字母。
func E文本是否为小写字母(s string) bool {
	return strings.IndexFunc(s, unicode.IsLower) >= 0
}

// E文本是否为大写字母 报告文本中是否至少包含一个 Unicode 大写字母。
func E文本是否为大写字母(s string) bool {
	return strings.IndexFunc(s, unicode.IsUpper) >= 0
}

// E文本是否为字母 报告文本中是否至少有一个具备大写或小写属性的字符，单独的汉字不满足此条件。
func E文本是否为字母(s string) bool {
	return strings.IndexFunc(s, 大小写字母) >= 0
}

// E文本是否为数字 报告文本中是否至少含有一个 Unicode 数字字符，包括非十进制数字。
func E文本是否为数字(s string) bool {
	return strings.IndexFunc(s, unicode.IsNumber) >= 0
}

// E文本是否为汉字 报告文本中是否至少含有一个 Unicode 汉字脚本字符。
func E文本是否为汉字(s string) bool {
	return strings.IndexFunc(s, 汉字) >= 0
}

// E文本区分_只取字母 按原顺序保留具有大写或小写属性的字母。
func E文本区分_只取字母(s string) string {
	return 筛选字符(s, 大小写字母)
}

// E文本区分_只取数字 按原顺序保留 Unicode 数字字符。
func E文本区分_只取数字(s string) string {
	return 筛选字符(s, unicode.IsNumber)
}

// E文本区分_只取汉子 按原顺序保留 Unicode 汉字脚本字符，另见 [E文本取出文本中汉字]。
func E文本区分_只取汉子(s string) string {
	return 筛选字符(s, 汉字)
}

// E文本区分_只取符号 保留 Unicode 符号类别的字符，如货币和数学符号。一般标点会被滤掉。
func E文本区分_只取符号(s string) string {
	return 筛选字符(s, unicode.IsSymbol)
}

// E文本首字母改大写 若首个码点是 ASCII 小写字母，则将其改为大写。每个无效 UTF-8 字节按一个 U+FFFD 处理。
func E文本首字母改大写(s string) string {
	if len(s) == 0 || s[0] < 'a' || s[0] > 'z' {
		return 码点片段(s, len(s))
	}
	const upper = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	i := s[0] - 'a'
	return 拼接码点("", upper[i:i+1], s[1:])
}

// E取文本字数 返回文本中的 Unicode 码点数，结果类型为 int。参见 [E取文本长度]。
func E取文本字数(value string) int {
	return 码点数(value)
}

// E判断文本 将关键字逐个转为文本，报告是否至少有一个出现在内容中。无关键字时返回 false。
func E判断文本(内容 string, 关键字 ...interface{}) bool {
	for _, v := range 关键字 {
		str := convert.E到文本(v)
		if strings.Contains(内容, str) {
			return true
		}
	}
	return false
}

// E判断文本s 按参数顺序返回首个出现在内容中的关键字文本，没有匹配时返回空串。
func E判断文本s(内容 string, 关键字 ...interface{}) string {
	for _, v := range 关键字 {
		str := convert.E到文本(v)
		if strings.Contains(内容, str) {
			return str
		}
	}
	return ""
}

// E判断文本前缀 报告文本是否以指定前缀开头。空前缀总能匹配。
func E判断文本前缀(s string, 前缀 string) bool {
	return strings.HasPrefix(s, 前缀)
}

// E判断文本后缀 报告文本是否以指定后缀结尾。空后缀总能匹配。
func E判断文本后缀(s string, 后缀 string) bool {
	return strings.HasSuffix(s, 后缀)
}

// E文本单词首字母大写 将文本开头的 ASCII 小写字母改为大写，后续单词保持原样。
func E文本单词首字母大写(s string) string {
	return E文本首字母改大写(s)
}

// E文本句子首字母大写 将每个单词的首字母转为标题形式，保留其余字符。
func E文本句子首字母大写(s string) string {
	start := true
	return strings.Map(func(r rune) rune {
		was := start
		start = unicode.IsSpace(r)
		if was {
			return unicode.ToTitle(r)
		}
		return r
	}, s)
}

// E文本自动换行 按单词边界尝试换行，分隔符为空时使用换行符。
//
// 宽度判断使用 UTF-8 字节数，长单词可能超过指定宽度。
func E文本自动换行(s string, 每行几个字符 int, 分隔符 string) string {
	if 每行几个字符 <= 0 || len(s) <= 每行几个字符 {
		return s
	}
	if 分隔符 == "" {
		分隔符 = "\n"
	}
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		words := strings.Split(line, " ")
		size := len(words[0])
		for j := 1; j < len(words); j++ {
			if size > 0 && size+1+len(words[j]) > 每行几个字符 {
				words[j] = 分隔符 + words[j]
				size = len(words[j]) - len(分隔符)
			} else {
				words[j] = " " + words[j]
				size += len(words[j])
			}
		}
		lines[i] = strings.Join(words, "")
	}
	return strings.Join(lines, "\n")
}

// E文本相似文本 返回递归匹配得到的相同字节数。
//
// 两串不全为空且 percent 非 nil 时，写入相同字节数乘 200 除以两个字节长度之和得到的百分比。
func E文本相似文本(first, second string, percent *float64) int {
	n := 相同字节数(first, second)
	total := uint(len(first)) + uint(len(second))
	if percent != nil && total > 0 {
		*percent = float64(n) * 200 / float64(total)
	}
	return n
}

// E文本随机文本 按码点打乱文本，保留每个码点的出现次数。
func E文本随机文本(s string) string {
	r := []rune(s)
	for i := len(r) - 1; i > 0; i-- {
		j := random.E取随机数(0, i)
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// E文本搜索切片文本 返回首个与目标完全相等的元素下标，从 0 起算，未找到返回 -1。
func E文本搜索切片文本(a []string, s string) int {
	for i, item := range a {
		if item == s {
			return i
		}
	}
	return -1
}

// 大小写字母 判断码点是否具有大写或小写属性。
func 大小写字母(r rune) bool { return unicode.IsLower(r) || unicode.IsUpper(r) }

// 汉字 判断码点是否属于 Unicode 汉字脚本。
func 汉字(r rune) bool { return unicode.Is(unicode.Han, r) }

// 筛选字符 按顺序保留符合条件的码点，一次遍历完成输出。
func 筛选字符(s string, keep func(rune) bool) string {
	return strings.Map(func(r rune) rune {
		if keep(r) {
			return r
		}
		return -1
	}, s)
}
