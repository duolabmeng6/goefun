package text

import (
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v2/convert"
	"github.com/duolabmeng6/goefun/v2/internal/prng"
	"github.com/duolabmeng6/goefun/v2/internal/utf8scan"
	"github.com/duolabmeng6/goefun/v2/random"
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

// 全角字符 按照空格至波浪号的次序，列出三个字节的全角编码。
const 全角字符 = "　！＂＃＄％＆＇（）＊＋，－．／" +
	"０１２３４５６７８９：；＜＝＞？" +
	"＠ＡＢＣＤＥＦＧＨＩＪＫＬＭＮＯ" +
	"ＰＱＲＳＴＵＶＷＸＹＺ［＼］＾＿" +
	"｀ａｂｃｄｅｆｇｈｉｊｋｌｍｎｏ" +
	"ｐｑｒｓｔｕｖｗｘｙｚ｛｜｝～"

// E到全角 将 ASCII 空格和可见字符转为全角，保留其他字符。
func E到全角(value string) string {
	// 可见 ASCII 字节不会出现在多字节码点内部。每个待转换字符和损坏字节都增加两字节。
	count := 0
	for i := 0; i < len(value); i++ {
		if value[i] >= ' ' && value[i] <= '~' {
			count++
		}
	}
	if count == 0 {
		return 码点片段(value, len(value))
	}
	bad := utf8scan.InvalidBytes(value)
	var out strings.Builder
	预留转换空间(&out, len(value), count+bad)
	start := 0
	for i := 0; i < len(value); i++ {
		c := value[i]
		switch {
		case c >= ' ' && c <= '~':
			if start < i {
				out.WriteString(value[start:i])
			}
			pos := int(c-' ') * 3
			out.WriteString(全角字符[pos : pos+3])
		case bad != 0 && c >= utf8.RuneSelf:
			if _, size := utf8.DecodeRuneInString(value[i:]); size > 1 {
				i += size - 1
				continue
			}
			out.WriteString(value[start:i])
			out.WriteString("\ufffd")
			bad--
		default:
			continue
		}
		start = i + 1
	}
	out.WriteString(value[start:])
	return out.String()
}

// E到半角 将全角空格和全角 ASCII 可见字符转为半角。沿用历史行为，U+FF00 也会转为空格。
func E到半角(value string) string {
	// U+3000 的首字节是 E3，U+FF00 到 U+FF5E 的首字节是 EF。
	if strings.IndexByte(value, 0xef) < 0 && strings.IndexByte(value, 0xe3) < 0 {
		return 码点片段(value, len(value))
	}
	bad := utf8scan.InvalidBytes(value)
	var out strings.Builder
	start := 0
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c < utf8.RuneSelf || bad == 0 && c != 0xe3 && c != 0xef {
			continue
		}
		// 后缀合法时，两个候选首字节一定开启一个完整三字节码点。
		// 有损坏字节时先逐个解码，只有单字节错误和目标码点需要改写。
		n := 3
		if bad != 0 {
			_, n = utf8.DecodeRuneInString(value[i:])
		}
		var b byte
		switch n {
		case 1:
			// 非 ASCII 字节只解出一字节，写入 U+FFFD。
		case 3:
			b = 对应半角(value[i : i+3])
			if b == 0 {
				i += 2
				continue
			}
		default:
			i += n - 1
			continue
		}
		if start == 0 {
			预留转换空间(&out, len(value), bad)
		}
		if start < i {
			out.WriteString(value[start:i])
		}
		if n == 1 {
			out.WriteString("\ufffd")
			bad--
		} else {
			out.WriteByte(b)
		}
		start = i + n
		i += n - 1
	}
	if start == 0 {
		return value
	}
	out.WriteString(value[start:])
	return out.String()
}

// 对应半角 将合法的三字节编码映射到空格至波浪号，零表示保持原样。范围见 P124。
func 对应半角(s string) byte {
	switch {
	case s[0] == 0xef && s[1] == 0xbc: // U+FF00 至 U+FF3F
		return ' ' + (s[2] - 0x80)
	case s[0] == 0xef && s[1] == 0xbd && s[2] <= 0x9e: // U+FF40 至 U+FF5E
		return 0x60 + (s[2] - 0x80)
	case s[0] == 0xe3 && s[1] == 0x80 && s[2] == 0x80: // U+3000
		return ' '
	}
	return 0
}

// 预留转换空间 仅当输出上界可以用 int 表示时预分配，其余情况由 Builder 按实际输出扩容。
func 预留转换空间(out *strings.Builder, size, extra int) {
	if extra <= (math.MaxInt-size)/2 {
		out.Grow(size + 2*extra)
	}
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
	s := strings.TrimSpace(内容)
	i, next := 下一空白(s)
	if i == len(s) {
		return s
	}
	rest := strings.TrimSpace(s[next:])
	var out strings.Builder
	out.Grow(删空容量(i, rest))
	out.WriteString(s[:i])
	for len(rest) > 0 {
		n, next := 下一空白(rest)
		if n > 0 {
			// 直接复制原字节，不把删除后相邻的损坏字节拼成新码点再解码。
			out.WriteString(rest[:n])
		}
		rest = rest[next:]
		if n == 0 && len(rest) > 0 && rest[0] <= ' ' {
			// 连续多次遇到空白时，交给标准库批量跳过余下的空白。
			rest = strings.TrimSpace(rest)
		}
	}
	return out.String()
}

// 删空容量 计算输出长度的上界。长文先核对一部分内容，避免为零星几个字预留整段空间。
func 删空容量(kept int, rest string) int {
	// 退出时，余量至多 4 KiB 或不足已知保留量的八倍加八。见 P122。
	for len(rest) > 4096 && kept < len(rest)/8 {
		n, next := 下一空白(rest)
		kept += n
		rest = strings.TrimSpace(rest[next:])
	}
	return kept + len(rest)
}

// 下一空白 返回首个 Unicode 空白的起止字节位置，没有空白时两个位置均为文本长度。
func 下一空白(s string) (int, int) {
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == ' ' || c >= '\t' && c <= '\r':
			return i, i + 1
		case c == 0xc2 || c >= 0xe1 && c <= 0xe3:
			// 这四个首字节覆盖非 ASCII 空白。损坏字节原样保留。
			r, n := utf8.DecodeRuneInString(s[i:])
			if unicode.IsSpace(r) {
				return i, i + n
			}
		}
	}
	return len(s), len(s)
}

// E文本替换 从指定位置起，用替换文本的前 n 个码点覆盖原文中的 n 个码点。
//
// 位置按码点从 0 起算，n 为替换长度。区间越界、n 小于 1 或替换文本过短时，返回原文，保留无效字节。
// 覆盖成功时，保留部分和替换部分的每个无效 UTF-8 字节都按一个 U+FFFD 处理。
func E文本替换(欲被替换的文本 string, 起始替换位置, 替换长度 int, 用作替换的文本 string) string {
	r, sub := 欲被替换的文本, 用作替换的文本
	if 起始替换位置 < 0 || 替换长度 <= 0 || 替换长度 > len(r)-起始替换位置 || 替换长度 > len(sub) {
		return r
	}
	k, ok, subBad := 前移(sub, int64(替换长度), true)
	if !ok {
		return r
	}
	i, _, leftBad := 前移(r, int64(起始替换位置), true)
	n, ok := 字节偏移(r[i:], int64(替换长度))
	if !ok {
		return r
	}
	if i == 0 && n == len(r) {
		return 截取片段(sub[:k], len(sub), subBad)
	}
	return 拼接码点(r[:i], sub[:k], r[i+n:], leftBad+subBad)
}

// 拼接码点 补查右段后拼接。bad 是左段与替换段各自解码时的损坏字节数之和。
// 三段单独处理，避免切口两侧的损坏字节拼成有效码点。
func 拼接码点(left, sub, right string, bad int) string {
	bad += utf8scan.InvalidBytes(right)
	if bad == 0 {
		return left + sub + right
	}
	return 修复码点(bad, left, sub, right)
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
	s, old, next, n := 欲被替换的文本, 欲被替换的子文本, 用作替换的子文本, 替换进行的次数
	if 是否区分大小写 {
		return 定宽替换(s, old, next, start, n, false)
	}
	// 特长模式仍交给正则引擎检查大小限制。
	if len(old) <= 1<<20 {
		fold, fixed := 折叠宽度(s[start:], old)
		if fixed && (!fold || len(old) <= 128) {
			return 定宽替换(s, old, next, start, n, fold)
		}
		if len(old) <= 32 {
			if !utf8.ValidString(old) {
				return s
			}
			return 折叠替换(s, old, next, start, n)
		}
	}
	return 正则折叠替换(s, old, next, start, n)
}

// 空白块 在编译期按四倍展开为 4 KiB。只读前缀可同时用于不同长度的缩进和填充。
const (
	空白16   = "                "
	空白64   = 空白16 + 空白16 + 空白16 + 空白16
	空白256  = 空白64 + 空白64 + 空白64 + 空白64
	空白1024 = 空白256 + 空白256 + 空白256 + 空白256
	空白块    = 空白1024 + 空白1024 + 空白1024 + 空白1024
)

// E取空白文本 返回指定数量的半角空格，次数非正时返回空串。
func E取空白文本(重复次数 int) string {
	return E取重复文本(重复次数, " ")
}

// E取重复文本 将文本连续拼接指定次数。次数非正或文本为空时返回空串。
func E取重复文本(重复次数 int, 待重复文本 string) string {
	if 重复次数 <= 0 {
		return ""
	}
	if 待重复文本 == " " && 重复次数 <= len(空白块) {
		return 空白块[:重复次数]
	}
	return strings.Repeat(待重复文本, 重复次数)
}

// E分割文本 用指定分隔串拆分文本，保留相邻分隔符之间的空串。空分隔串按 UTF-8 序列拆分。
func E分割文本(待分割文本 string, 用作分割的文本 string) []string {
	s, sep := 待分割文本, 用作分割的文本
	// 空串按码点拆分，单字节使用标准库的批量计数。长串的分隔位置要能放入 uint32。
	if len(sep) < 2 || len(s) < 128 || uint64(len(s)) > 1<<32-1 {
		return strings.Split(s, sep)
	}

	first := strings.Index(s, sep)
	if first < 0 {
		return []string{s}
	}
	return 按分隔位置拆分(s, sep, first)
}

// 按分隔位置拆分 把前 1,024 个分隔串的起点存入 4 KiB 局部数组，按实际片段数分配结果。
func 按分隔位置拆分(s, sep string, first int) []string {
	var ends [1024]uint32
	ends[0] = uint32(first)
	offset, n := first+len(sep), 1
	for n < len(ends) {
		i := 下个分隔串(s[offset:], sep)
		if i < 0 {
			break
		}
		offset += i
		ends[n] = uint32(offset)
		offset += len(sep)
		n++
	}
	// 每次跳过整个分隔串。位置表已满时只需统计尚未访问的尾部。
	size := n + 1
	if n == len(ends) {
		size += strings.Count(s[offset:], sep)
	}
	out := make([]string, size)
	start := 0
	for i, end := range ends[:n] {
		out[i] = s[start:int(end)]
		start = int(end) + len(sep)
	}
	s = s[start:]
	for ; n < size-1; n++ {
		i := 下个分隔串(s, sep)
		out[n] = s[:i]
		s = s[i+len(sep):]
	}
	out[n] = s
	return out
}

// 下个分隔串 返回首个分隔串的字节偏移。双字节分隔串先查末字节，候选不符时交由标准库处理。
func 下个分隔串(s, sep string) int {
	if len(sep) == 2 && len(s) > 1 {
		i := strings.IndexByte(s[1:], sep[1])
		if i < 0 {
			return -1
		}
		if s[i] == sep[0] {
			return i
		}
	}
	return strings.Index(s, sep)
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
	i, _ := 尾部偏移(欲处理文本, 删除长度, false)
	return 码点片段(欲处理文本[:i], len(欲处理文本))
}

// E文本删中间 从 0 起算的码点偏移处删除指定数量的码点，超出末尾的部分忽略。起点和长度应为非负数。
func E文本删中间(欲处理文本 string, 起始位置 int64, 删除长度 int64) string {
	if 起始位置 < 0 || 删除长度 < 0 {
		return E取文本左边(欲处理文本, 起始位置) + E文本删左边(欲处理文本, 起始位置+删除长度)
	}
	i, _, bad := 前移(欲处理文本, 起始位置, true)
	n, _ := 字节偏移(欲处理文本[i:], 删除长度)
	return 拼接码点(欲处理文本[:i], "", 欲处理文本[i+n:], bad)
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
	var out strings.Builder
	// 限制长度，保证即使全部字节都损坏，重复段的输出字节数仍可用 int 表示。
	if len(s) <= math.MaxInt/3 {
		if p, end := utf8scan.RepeatPrefix(s); p != 0 {
			unit, tail := s[:p], s[end:]
			b, rest := utf8scan.InvalidBytes(unit), utf8scan.InvalidBytes(tail)
			bad := b * (end / p)
			out.Grow(len(s) + 2*(bad+rest))
			// 逆序时尾部在前，后面是若干份相同的逆序片段。
			写入逆序(&out, tail, rest)
			start := out.Len()
			写入逆序(&out, unit, b)
			重复末段(&out, start, end+2*bad)
			return out.String()
		}
	}
	bad := utf8scan.InvalidBytes(s)
	if bad == len(s) {
		return strings.Repeat("\ufffd", bad)
	}
	out.Grow(len(s) + 2*bad)
	写入逆序(&out, s, bad)
	return out.String()
}

// 写入逆序 按输入长度和损坏密度选择分块方式。bad 是这一段独立解码时的损坏字节数。
func 写入逆序(out *strings.Builder, s string, bad int) {
	// 短串直接解码。没有向量计数时，少量损坏仍用单次正向解码，避免为每块生成掩码。
	if bad == 0 {
		逆序有效(out, s)
	} else if len(s) < 256 || !utf8scan.Available() && bad <= len(s)/32 {
		少量损坏逆序(out, s)
	} else {
		颠倒损坏文本(out, s)
	}
}

// 姓氏表 每个码点均为三个字节。顺序和重复项决定固定种子的输出。
const 姓氏表 = "赵钱孙李周吴郑王冯陈褚卫蒋沈韩杨朱秦尤许何吕施张孔曹严华金魏陶姜戚谢邹喻柏水窦章云苏潘葛奚范彭郎鲁韦昌马苗凤花方俞任袁柳酆鲍史唐费廉岑薛雷贺倪汤滕殷罗毕郝邬安常乐于时傅皮卞齐康伍余元卜顾孟平黄和穆萧尹姚邵湛汪祁毛禹狄米贝明臧计伏成戴谈宋茅庞熊纪舒屈项祝董梁杜阮蓝闵席季麻强贾路娄危江童颜郭梅盛林刁钟徐邱骆高夏蔡田樊胡凌霍虞万支柯昝管卢莫柯房裘缪干解应宗丁宣贲邓郁单杭洪包诸左石崔吉钮龚程嵇邢滑裴陆荣翁荀羊于惠甄曲家封芮羿储靳汲邴糜松井段富巫乌焦巴弓牧隗山谷车侯宓蓬全郗班仰秋仲伊宫宁仇栾暴甘钭历戎祖武符刘景詹束龙叶幸司韶郜黎蓟溥印宿白怀蒲邰从鄂索咸籍赖卓蔺屠蒙池乔阳郁胥能苍双闻莘党翟谭贡劳逄姬申扶堵冉宰郦雍却璩桑桂濮牛寿通边扈燕冀浦尚农温别庄晏柴瞿阎充慕连茹习宦艾鱼容向古易慎戈廖庾终暨居衡步都耿满弘匡国文寇广禄阙东欧殳沃利蔚越夔隆师巩厍聂晁勾敖融冷訾辛阚那简饶空曾毋沙乜养鞠须丰巢关蒯相查后荆红游竺权逮盍益桓公"

// E文本取随机姓氏 从内置姓氏表中随机选出一个汉字。
func E文本取随机姓氏() string {
	const width = len("赵")
	i := width * random.E取随机数(0, len(姓氏表)/width-1)
	return 姓氏表[i : i+width]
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
	return 拼接码点("", upper[i:i+1], s[1:], 0)
}

// E取文本字数 返回文本中的 Unicode 码点数，结果类型为 int。参见 [E取文本长度]。
func E取文本字数(value string) int {
	return utf8scan.Count(value)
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
	if 每行几个字符 <= 0 || len(s) <= 每行几个字符 || 分隔符 == " " {
		return s
	}
	if 分隔符 == "" {
		分隔符 = "\n"
	}
	// 只替换触发换行的半角空格。保留原换行、制表符、空单词和损坏字节。
	var out strings.Builder
	last, start := 0, 0
	for line := range strings.SplitSeq(s, "\n") {
		end := start + len(line)
		start = end + 1
		if len(line) <= 每行几个字符 {
			continue
		}
		first, rest, found := strings.Cut(line, " ")
		size := len(first)
		for found {
			at := end - len(rest) - 1
			var word string
			word, rest, found = strings.Cut(rest, " ")
			if size == 0 || size+1+len(word) <= 每行几个字符 {
				size += 1 + len(word)
				continue
			}
			if last == 0 {
				out.Grow(len(s))
			}
			out.WriteString(s[last:at])
			out.WriteString(分隔符)
			last = at + 1
			size = len(word)
		}
	}
	if last == 0 {
		return s
	}
	out.WriteString(s[last:])
	return out.String()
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
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return 打乱码点(s)
		}
	}
	b := []byte(s)
	prng.Shuffle(b)
	return string(b)
}

// 打乱码点 保留多字节码点，按每个损坏字节补一个替代字符的规则预留输出空间。
func 打乱码点(s string) string {
	// 32 个码点最多占 128 字节。短串保留直接转换，让编译器可用栈缓冲。
	if len(s) <= 128 {
		r := []rune(s)
		prng.Shuffle(r)
		return string(r)
	}
	n, bad := utf8scan.CountAndErrors(s)
	r := make([]rune, 0, n)
	for _, c := range s {
		r = append(r, c)
	}
	prng.Shuffle(r)
	var out strings.Builder
	out.Grow(len(s) + 2*bad)
	for _, c := range r {
		out.WriteRune(c)
	}
	return out.String()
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
