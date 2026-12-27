package text_test

import (
	"math"
	"math/rand"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v2/text"
)

// 搜索参考 按旧命令的逐码点定义枚举所有匹配，同时求 1 基正向位置和 0 基逆向偏移。
func 搜索参考(s, needle string, start int, fold bool) (int, int) {
	if fold {
		s, needle = strings.ToLower(s), strings.ToLower(needle)
	}
	r, sub := []rune(s), []rune(needle)
	first, last := -1, -1
	limit := start
	if limit <= 0 || limit > len(r) {
		limit = len(r)
	}
	for i := 0; i+len(sub) <= len(r); i++ {
		matched := true
		for j, c := range sub {
			if r[i+j] != c {
				matched = false
				break
			}
		}
		if matched {
			if first < 0 && i+1 >= start {
				first = i + 1
			}
			if i+len(sub) <= limit {
				last = i
			}
		}
	}
	return first, last
}

// 验证码点 直接用切片计算截取结果，任意无效 UTF-8 字节按独立替代字符处理。
func 验证码点(t *testing.T, s, needle string, start int, count int64, fold bool) {
	t.Helper()
	first, last := 搜索参考(s, needle, start, fold)
	if f, l := text.E寻找文本(s, needle, start, fold), text.E倒找文本(s, needle, start, fold); f != first || l != last {
		t.Fatalf("搜索 %q 中的 %q 起点 %d 忽略大小写 %v，得到 (%d,%d)，期望 (%d,%d)", s, needle, start, fold, f, l, first, last)
	}
	r := []rune(s)
	n := int64(len(r))
	offset := int64(start)
	if offset < 0 {
		offset = 0
	}
	if offset > n {
		offset = n
	}
	size := count
	if size < 0 {
		size = 0
	}
	if size > n {
		size = n
	}
	width := size
	if width > n-offset {
		width = n - offset
	}
	if left, right, mid := text.E取文本左边(s, count), text.E取文本右边(s, count), text.E取文本中间(s, int64(start), count); left != string(r[:size]) || right != string(r[n-size:]) || mid != string(r[offset:offset+width]) {
		t.Fatalf("截取 %q 起点 %d 长度 %d，实际左 %q 右 %q 中间 %q", s, start, count, left, right, mid)
	}
	rev := make([]rune, len(r))
	for i, c := range r {
		rev[len(r)-1-i] = c
	}
	if got := text.E文本颠倒(s); text.E取文本长度(s) != n || got != string(rev) || text.E文本颠倒(got) != string(r) {
		t.Fatalf("长度或逆序不符 %q", s)
	}
	initial := []rune(s)
	if len(initial) > 0 && initial[0] >= 'a' && initial[0] <= 'z' {
		initial[0] -= 'a' - 'A'
	}
	if got := text.E文本首字母改大写(s); got != string(initial) || text.E文本首字母改大写(got) != got {
		t.Fatalf("首字母 %q 得到 %q", s, got)
	}
	want := s
	k, sub := int(count), []rune(needle)
	if k > 0 && k <= len(sub) && start >= 0 && start <= len(r)-k {
		copy(r[start:], sub[:k])
		want = string(r)
	}
	if got := text.E文本替换(s, start, k, needle); got != want {
		t.Fatalf("覆盖 %q 起点 %d 长度 %d 替换串 %q，得到 %q，期望 %q", s, start, k, needle, got, want)
	}
}

// Test文本位置属性 同时检查边界整数、连续损坏字节、变长度大小写和组合字符。
func Test文本位置属性(t *testing.T) {
	for c := byte('a'); c <= 'z'; c++ {
		验证码点(t, string(c)+"A\xff", "好", 1, 1, false)
	}
	values := []string{"", "张三", "aAa", "İKΣß", "\x00", "\xff\xfe", "\xef\xbf\xbd", "a\xf0\x9f🌱", "Go语言e\u0301", "𠮷野家"}
	for _, s := range values {
		for _, sub := range append(values[:len(values):len(values)], "a", "😀", "i", "k", "三", "\xff") {
			for _, start := range []int{math.MinInt, -1, 0, 1, 2, 3, utf8.RuneCountInString(s), len(s) + 1, math.MaxInt} {
				for _, fold := range []bool{false, true} {
					for _, count := range []int64{math.MinInt64, 0, 1, 3, math.MaxInt64} {
						验证码点(t, s, sub, start, count, fold)
					}
				}
			}
		}
	}
}

// Fuzz文本位置 搜索和截取必须与逐码点模型一致，限制单次模型计算的成本。
func Fuzz文本位置(f *testing.F) {
	f.Add("🍐AB甲", "ab", 1, int64(3), true)
	f.Add("\xfe\xff", "�", 2, int64(math.MaxInt64), false)
	f.Add("", "", 0, int64(-1), true)
	f.Add(strings.Repeat("a", 511)+"猫Z", "Z", 512, int64(1), false)
	f.Add("\xc2X", "\x80", 1, int64(1), false)
	f.Add("aX\x80", "\xc2", 1, int64(1), true)
	f.Add("A\x80\x80", "北🌱海", 0, int64(2), true)
	f.Add(strings.Repeat("甲", 513)+"\xc2X\x80", "\x80\xc2", 514, int64(2), false)
	f.Add("ABC🌱"+strings.Repeat("a", 2045), "a", 1, int64(2048), false)
	f.Add(strings.Repeat("甲x\xff", 1500), "\xff", 512, int64(2049), false)
	f.Fuzz(func(t *testing.T, s, sub string, start int, count int64, fold bool) {
		if len(s) > 8192 || len(sub) > 128 {
			return
		}
		验证码点(t, s, sub, start, count, fold)
	})
}

// 替换参考 按原文从左到右消费非重叠的匹配。起点使用字节，忽略大小写时按 Unicode 简单折叠比较。
func 替换参考(s, old, next string, start, n int, sensitive bool) string {
	if old == "" || n == 0 || start > len(s) || !sensitive && !utf8.ValidString(old) {
		return s
	}
	at := 0
	if start > 1 {
		at = start - 1
	}
	var result strings.Builder
	result.WriteString(s[:at])
	width := utf8.RuneCountInString(old)
	for at < len(s) && n != 0 {
		end := at
		match := false
		if sensitive {
			if strings.HasPrefix(s[at:], old) {
				end = at + len(old)
				match = true
			}
		} else {
			for i := 0; i < width && end < len(s); i++ {
				_, w := utf8.DecodeRuneInString(s[end:])
				end += w
			}
			match = strings.EqualFold(s[at:end], old)
		}
		if match {
			result.WriteString(next)
			at = end
			if n > 0 {
				n--
			}
		} else {
			step := 1
			if !sensitive {
				_, step = utf8.DecodeRuneInString(s[at:])
			}
			result.WriteString(s[at : at+step])
			at += step
		}
	}
	return result.String() + s[at:]
}

// Test变长替换属性 按独立模型验证空串、删除、替换成更长文本、大小写和特殊替换符。
func Test变长替换属性(t *testing.T) {
	rng := rand.New(rand.NewSource(261219))
	alphabet := []string{"", "a", "A", "K", "K", "s", "ſ", "梨", "👋", "$1", ".", "[", "\x00", "\xff", "�"}
	pick := func() string { return alphabet[rng.Intn(len(alphabet))] }
	for i := 0; i < 1500; i++ {
		old := pick()
		s := pick() + strings.Repeat(old+pick(), 3) + old
		next := pick() + pick()
		start, n, sensitive := rng.Intn(len(s)+3)-1, rng.Intn(6)-2, rng.Intn(2) == 0
		want := 替换参考(s, old, next, start, n, sensitive)
		if got := text.E子文本替换(s, old, next, start, n, sensitive); got != want {
			t.Fatalf("样本 %d，%q 查找 %q 替换 %q 起点 %d 次数 %d 区分大小写 %v，得到 %q，期望 %q", i, s, old, next, start, n, sensitive, got, want)
		}
	}
}

// Test子文本折叠属性 核对大小写等价的码点、无效字节及替换串中的字面量符号。
func Test子文本折叠属性(t *testing.T) {
	check := func(s, old string, start, n int) {
		t.Helper()
		want := 替换参考(s, old, "$1\\", start, n, false)
		if got := text.E子文本替换(s, old, "$1\\", start, n, false); got != want {
			t.Fatalf("输入 %q 查找 %q 起点 %d 次数 %d，得到 %q，期望 %q", s, old, start, n, got, want)
		}
	}
	for r := rune(0); r <= utf8.MaxRune; r++ {
		if next := unicode.SimpleFold(r); next != r {
			check("甲"+string(next)+string(r), string(r), 2, -1)
		}
	}
	for _, old := range []string{"梨", "。*", "\n", "�", "\xff", "K", "ſ", "Σ", "ß", "Ⅰ", "Ka"} {
		s := "中\xff\xfe" + old + "kSςẞⅰKA" + old
		for _, n := range []int{math.MinInt, -1, 0, 1, 2, math.MaxInt} {
			for at := 1; at <= len(s)+1; at++ {
				check(s, old, at, n)
			}
		}
	}
}

// Test折叠匹配边界 核对变宽等价字符、重叠候选及固定前缀前后的匹配位置。
func Test折叠匹配边界(t *testing.T) {
	for _, pattern := range []string{
		"Go", "Kſ", "ΣΣ", "订单KO", "�K", "S�", "K🌿", "aa", "aba",
		strings.Repeat("k", 31), strings.Repeat("k", 32), strings.Repeat("k", 33),
	} {
		for _, body := range []string{"GOgo", "KsKs", "σςσΣΣ", "订单ko", "\xffKſ\xff", "k🌿", "aaababa", strings.Repeat("K", 65)} {
			s := "前" + body + pattern + body + "尾"
			for _, start := range []int{0, 2, 4, len(body) + 4, len(s)} {
				for _, next := range []string{"", "$1", "新增字段"} {
					want := 替换参考(s, pattern, next, start, -1, false)
					if got := text.E子文本替换(s, pattern, next, start, -1, false); got != want {
						t.Fatalf("输入 %q 查找 %q 起点 %d 替换 %q，得到 %q，期望 %q", s, pattern, start, next, got, want)
					}
				}
			}
		}
	}
}

// Test逐字分割属性 穷举所有双字节输入，逐项核对码点，确保每个损坏字节各占一项。
func Test逐字分割属性(t *testing.T) {
	check := func(s string) {
		t.Helper()
		got, want := text.E文本逐字分割(s), []rune(s)
		if got == nil || len(got) != len(want) {
			t.Fatalf("分割 %q 得到 %#v，期望非 nil 切片且长度为 %d", s, got, len(want))
		}
		for i, r := range want {
			if got[i] != string(r) {
				t.Fatalf("分割 %q 下标 %d 得到 %q，期望 %q", s, i, got[i], string(r))
			}
		}
	}
	for _, s := range []string{"", "e\u0301甲🙂", "\xff�\xfe", "甲\xf0\x9f乙\xe2\x82"} {
		check(s)
	}
	for pair := 0; pair < 1<<16; pair++ {
		check(string([]byte{byte(pair >> 8), byte(pair)}))
	}
}

// Test字符分类属性 各类筛选保留原顺序、允许重复，重复筛选保持结果不变。
func Test字符分类属性(t *testing.T) {
	for _, tc := range []struct {
		keep  func(rune) bool
		apply func(string) string
	}{
		{unicode.IsNumber, text.E文本区分_只取数字},
		{unicode.IsSymbol, text.E文本区分_只取符号},
		{func(r rune) bool { return unicode.Is(unicode.Han, r) }, text.E文本区分_只取汉子},
		{func(r rune) bool { return unicode.IsLower(r) || unicode.IsUpper(r) }, text.E文本区分_只取字母},
	} {
		for _, s := range []string{"", "甲a3℃😀A😀甲", "é$₁⒋2Ｆ", "A\xffβ ⑦\t𠮷"} {
			var want []rune
			for _, c := range s {
				if tc.keep(c) {
					want = append(want, c)
				}
			}
			if got := tc.apply(s); got != string(want) || tc.apply(got) != got {
				t.Fatalf("筛选 %q 得到 %q，期望 %q", s, got, string(want))
			}
		}
	}
}

// Test删除边界属性 用码点切片验证删除，起点与长度之和超过 int64 时也不能复制前缀。
func Test删除边界属性(t *testing.T) {
	for _, s := range []string{"", "甲", "甲A乙🌱", "a\xffb", "a\xc2X\x80b"} {
		r := []rune(s)
		n := int64(len(r))
		for _, start := range []int64{0, 1, 2, n, n + 1, math.MaxInt64} {
			for _, size := range []int64{0, 1, 2, 12, math.MaxInt64} {
				i := start
				if i > n {
					i = n
				}
				k := size
				if k > n-i {
					k = n - i
				}
				want := string(r[:i]) + string(r[i+k:])
				if got := text.E文本删中间(s, start, size); got != want {
					t.Fatalf("%q 删除 (%d,%d) 得到 %q，期望 %q", s, start, size, got, want)
				}
				k = size
				if k > n {
					k = n
				}
				if text.E文本删左边(s, size) != string(r[k:]) || text.E文本删右边(s, size) != string(r[:n-k]) {
					t.Fatalf("%q 两侧删除 %d", s, size)
				}
			}
		}
	}
}

// Test字符宽度属性 穷举全部 Unicode 标量值。按旧实现定义逐个计算期望，保留 U+FF00 的空格例外。
func Test字符宽度属性(t *testing.T) {
	var input, wide, narrow strings.Builder
	for c := rune(0); c <= utf8.MaxRune; c++ {
		if !utf8.ValidRune(c) {
			continue
		}
		input.WriteRune(c)
		w, n := c, c
		if c == ' ' {
			w = '　'
		} else if c >= '!' && c <= '~' {
			w += 65248
		}
		if c == '　' {
			n = ' '
		} else if c >= 65280 && c <= 65374 {
			n -= 65248
		}
		wide.WriteRune(w)
		narrow.WriteRune(n)
	}
	if got := text.E到全角(input.String()); got != wide.String() || text.E到全角(got) != got {
		t.Fatal("全角转换偏离逐码点定义或不满足幂等性")
	}
	if got := text.E到半角(input.String()); got != narrow.String() || text.E到半角(got) != got {
		t.Fatal("半角转换偏离逐码点定义或不满足幂等性")
	}
}

// Test填充属性 对长度为零、负值、普通文本、损坏字节和大块填充逐项核对。
func Test填充属性(t *testing.T) {
	for _, n := range []int{-9, 0, 1, 8, 4096} {
		want := n
		if want < 0 {
			want = 0
		}
		if s := text.E取空白文本(n); len(s) != want || strings.Trim(s, " ") != "" {
			t.Fatalf("空白数 %d 得到长度 %d", n, len(s))
		}
		for _, part := range []string{"", "A", "雪", "\xff"} {
			got := text.E取重复文本(n, part)
			if len(got) != want*len(part) || part != "" && strings.Count(got, part) != want {
				t.Fatalf("重复 %q %d 次", part, n)
			}
		}
	}
}

// Test长文本计数属性 在整块交界处插入多字节、残缺序列和替代字符，检查字节计数切换到码点计数的位置。
func Test长文本计数属性(t *testing.T) {
	for i := 0; i <= 129; i++ {
		for _, suffix := range []string{"x", "甲", "👩‍💻", "\x80\x81", "\xe2\x82", "�", ""} {
			s := strings.Repeat("a", i) + suffix + strings.Repeat("b", 70)
			n := utf8.RuneCountInString(s)
			if text.E取文本字数(s) != n || text.E取文本长度(s) != int64(n) {
				t.Fatalf("分界 %d 后接 %q 应为 %d 个码点", i, suffix, n)
			}
			验证码点(t, s, "b", 1, 8, false)
		}
	}
}

// Test搜索末字节属性 强制覆盖预筛选阈值、重叠前缀、损坏字节和落在字符内部的跳过位置。
func Test搜索末字节属性(t *testing.T) {
	for _, unit := range []string{"a", "Ab", "甲", "😀", "甲\xff乙"} {
		for _, copies := range []int{0, 1, 15, 16, 21, 31, 32, 63, 64, 65, 127, 256} {
			prefix := strings.Repeat(unit, copies)
			s := prefix + "a甲b🍐尾"
			for _, sub := range []string{"", "甲", "a甲", "🍐尾", "甲b", "尾甲", "x尾", "aaaaaab", unit + unit + "b", prefix + "a", prefix + "x", s + "x", "\xff甲", "�乙", "a甲B"} {
				for _, start := range []int{0, 1, 2, 8, 64, len(s)} {
					for _, fold := range []bool{true, false} {
						want, _ := 搜索参考(s, sub, start, fold)
						if got := text.E寻找文本(s, sub, start, fold); got != want {
							t.Fatalf("单元 %q，次数 %d，查找 %q，起点 %d，忽略大小写 %t，得到 %d，期望 %d", unit, copies, sub, start, fold, got, want)
						}
					}
				}
			}
		}
	}
}

// Test码点成组计数属性 穷举所有 Unicode 标量和快速路径各字节的单点替换，校验非法序列和短尾巴。
func Test码点成组计数属性(t *testing.T) {
	check := func(s string) {
		want := utf8.RuneCountInString(s)
		if got := text.E取文本字数(s); got != want || text.E取文本长度(s) != int64(want) {
			t.Fatalf("%x 得到 %d，期望 %d", s, got, want)
		}
	}
	for r := rune(0); r <= utf8.MaxRune; r++ {
		if utf8.ValidRune(r) {
			check(string(r) + "甲AB甲乙" + string(r) + "\xff")
		}
	}
	for _, s := range []string{"中文🌿Hello世界", "\xe0\xa0\x80\xed\x9f\xbf甲乙丙丁", "\xf0\x90\x80\x80\xf4\x8f\xbf\xbf", "甲乙" + strings.Repeat("a", 71) + "文档"} {
		data := []byte(s)
		for i, v := range data {
			for b := 0; b < 256; b++ {
				data[i] = byte(b)
				check(string(data))
			}
			data[i] = v
			check(s[:i])
		}
	}
}

// Fuzz码点计数 以长短混排、损坏的续字节和代理项边界验证两种返回类型。
func Fuzz码点计数(f *testing.F) {
	f.Add(strings.Repeat("交错é🙂A", 45) + "\xf0\x90")
	f.Add(strings.Repeat("\x80\xc2", 5000))
	f.Add(strings.Repeat("中文🌿Go文档", 1024) + "\xea\xbc")
	for _, s := range []string{"中文🌿Go文档", "甲乙\xed\xa0\x80\u3000", strings.Repeat("a", 32) + "汉字😀", "🌿🌿🌿", "\xf0\x8f\x80\x80www你好"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 65536 {
			t.Skip()
		}
		n := utf8.RuneCountInString(s)
		want := string([]rune(s))
		if text.E文本删左边(s, 0) != want || text.E取文本右边(s, int64(n)) != want || text.E取文本左边(s, int64(n)) != want {
			t.Fatalf("损坏字节处理与标准库不同，输入 %x", s)
		}
		if text.E取文本字数(s) != n || text.E取文本长度(s) != int64(n) {
			t.Fatalf("输入 %x 期望 %d", s, n)
		}
	})
}

// Test截取块边界属性 穷举两个相邻字节在纯 ASCII 块之间的组合，以逐码点结果核对双向扫描。
func Test截取块边界属性(t *testing.T) {
	for pair := 0; pair < 1<<16; pair++ {
		s := "abcdefgh" + string([]byte{byte(pair >> 8), byte(pair)}) + "12345678"
		r := []rune(s)
		for _, n := range []int{7, 8, 9, 10, 16, 17} {
			left, right := text.E取文本左边(s, int64(n)), text.E取文本右边(s, int64(n))
			if left != string(r[:n]) || right != string(r[len(r)-n:]) {
				t.Fatalf("字节 %04x 长度 %d，得到 %q、%q", pair, n, left, right)
			}
		}
	}
	for _, n := range []int{255, 256, 257, 511, 512, 513, 4096} {
		s := strings.Repeat("a", n) + "中文\xf0\x9f" + strings.Repeat("b", n)
		for _, start := range []int{0, n - 1, n, n + 1, n + 3, 2 * n} {
			for _, width := range []int{0, 1, 7, 8, n - 1, n, n + 1, 2*n + 4} {
				验证码点(t, s, "文", start, int64(width), false)
			}
		}
	}
}

// Test长文偏移属性 将完整码点、截断序列和孤立续字节放在长前缀的切口两侧，核对截取及双向查找。
func Test长文偏移属性(t *testing.T) {
	for _, n := range []int{511, 512, 513, 8191, 8192, 8193} {
		for k := 0; k < utf8.UTFMax; k++ {
			prefix := strings.Repeat("a", n-k)
			for _, edge := range []string{"é", "猫", "🌿", "\xe7\x8c", "\xed\xa0\x80", "\xf0\xbf\xbf", "\x80\x80\x80\x80", "\xff"} {
				s := prefix + edge + "Z晴"
				验证码点(t, s, "Z", n, 2, false)
				验证码点(t, s, "", n+1, 1, false)
			}
		}
	}
	for _, unit := range []string{"🌿", "甲x\xffé", "\x80"} {
		s := strings.Repeat(unit, 8192) + "Z"
		n := utf8.RuneCountInString(s)
		for _, start := range []int{n / 2, n - 1, n, n + 1, math.MaxInt} {
			验证码点(t, s, "Z", start, 3, false)
			验证码点(t, s, "", start, 1, false)
		}
	}
}

// Test长文本分组属性 遍历所有字节起点与长度类别，在八字节块、二十四字节块和结尾处检查完整与损坏序列。
func Test长文本分组属性(t *testing.T) {
	prefix := strings.Repeat("甲乙丙丁", 16)
	data := []byte(prefix)
	for _, i := range []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 22, 23, 24, 25, 127, 128, 129, 188, 189, 190, 191} {
		for x := 0; x <= 255; x++ {
			data[i] = byte(x)
			s := string(data)
			if n, want := text.E取文本字数(s), utf8.RuneCountInString(s); n != want {
				t.Fatalf("位置 %d，字节 %x，得到 %d，期望 %d", i, x, n, want)
			}
		}
		data[i] = prefix[i]
	}
	for offset := 0; offset < 8; offset++ {
		first := strings.Repeat("A", offset)
		for lead := 0xc0; lead <= 0xff; lead++ {
			for tail := 0; tail <= 255; tail++ {
				s := first + string([]byte{byte(lead), byte(tail), 0x80, 0x80}) + prefix
				if n, want := text.E取文本字数(s), utf8.RuneCountInString(s); n != want {
					t.Fatalf("位置 %d，字节 %x %x，得到 %d，期望 %d", offset, lead, tail, n, want)
				}
			}
		}
	}
}

// Test周期计数属性 检验每段完整、末段残缺、各处单点变化和无效编码跨段组合时的计数和查找结果。
func Test周期计数属性(t *testing.T) {
	check := func(s string) {
		t.Helper()
		n := utf8.RuneCountInString(s)
		if text.E取文本字数(s) != n || text.E取文本长度(s) != int64(n) ||
			text.E寻找文本(s+"结尾", "结尾", 1, false) != n+1 || text.E倒找文本(s+"结尾", "结尾", 0, false) != n {
			t.Fatalf("长度 %d，前 16 字节 %x，期望 %d 个码点", len(s), s[:16], n)
		}
	}
	const marker = 32
	prefix := "A" + strings.Repeat("x", 2048-marker-1)
	check(prefix + prefix[:marker] + strings.Repeat("中A😀\xff", 1024) + "\xe2\x82")
	for _, unit := range []string{"a", "中", "ab日本🌱e\u0301", "👨‍👩‍👧‍👦", "\x80\xc2", "\x82\xac\xe2", "a\xff", strings.Repeat("a", 32) + "b", "首" + strings.Repeat("x", 2013), "首" + strings.Repeat("x", 2014)} {
		content := strings.Repeat(unit, 32769/len(unit)+1)
		for _, n := range []int{8191, 8192, 8193, 12288, 16384, 16385, 32768, 32769} {
			check(content[:n])
		}
		for _, i := range []int{0, 1, 31, 32, 2047, 2048, 8191, 8192, 8193, 12345, 16383, 16384, 32767, 32768} {
			for _, tail := range []string{"\xff", "新", "a", ""} {
				check(content[:i] + tail + content[i+1:])
			}
		}
	}
}

// Test日志计数属性 在文本块的八种位置改变三字节首字符和续字节，检查特殊范围与常见范围之间的切换。
func Test日志计数属性(t *testing.T) {
	for offset := 0; offset < 8; offset++ {
		for lead := 0xdf; lead <= 0xf0; lead++ {
			for _, tail := range []byte{0x00, 0x7f, 0x80, 0x8f, 0x90, 0x9f, 0xa0, 0xbf, 0xc0, 0xff} {
				s := strings.Repeat("1", offset) + strings.Repeat("甲1234567890123"+string([]byte{byte(lead), tail, 0x80})+" ID=7 ", 12)
				if got, want := text.E取文本字数(s), utf8.RuneCountInString(s); got != want {
					t.Fatalf("偏移 %d，首字节 %x，次字节 %x，得到 %d，期望 %d", offset, lead, tail, got, want)
				}
			}
		}
	}
}

// Test删空属性 所有 Unicode 空格与换行都应消失，非空白字节顺序不变，第二次处理无影响。
func Test删空属性(t *testing.T) {
	space := []rune{'\t', '\n', '\v', '\f', '\r', ' ', 0x85, 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000}
	for r := rune(0x2000); r <= 0x200a; r++ {
		space = append(space, r)
	}
	for _, a := range space {
		for _, b := range space {
			for _, part := range []string{"", "汉字", "a😀é", "\ufffd\xff", "\u200b\ufeff"} {
				s := string(a) + part + string(b) + string(a) + part + string(b)
				want := part + part
				if got := text.E删全部空(s); got != want || text.E删全部空(got) != got {
					t.Fatalf("%x 删除空白得到 %x，期望 %x", s, got, want)
				}
			}
		}
	}
}

// Test向量分界属性 穷举前两个字节，第三、四字节覆盖续字节区间两侧及两个端点。
// 用五字节一组轮换对齐，独立以标准库核对每一批的实际码点数。
func Test向量分界属性(t *testing.T) {
	check := func(s string) {
		t.Helper()
		want := utf8.RuneCountInString(s)
		if got := text.E取文本字数(s); got != want || text.E取文本长度(s) != int64(want) {
			t.Fatalf("长度 %d，开头 %x，得到 %d，期望 %d", len(s), s[:8], got, want)
		}
	}
	edges := [...]byte{0x7f, 0x80, 0xbf, 0xc0}
	for _, third := range edges {
		for _, fourth := range edges {
			for first := 0; first < 256; first++ {
				var b strings.Builder
				for second := 0; second < 256; second++ {
					b.WriteByte(byte(first))
					b.WriteByte(byte(second))
					b.WriteByte(third)
					b.WriteByte(fourth)
					b.WriteByte('/')
				}
				check(b.String())
			}
		}
	}
	// 每四字节一个字符，使同一计数通道持续累加三。
	for _, blocks := range []int{79, 80, 81, 85, 86, 128, 160, 161} {
		check("A" + strings.Repeat("😀", blocks*16) + "xyz")
	}
	// 非重复开头，跨 CPU 向量、累加、周期判断和单批上限。尾部逐字节截断。
	prefix := "引导" + strings.Repeat("甲a🙂β\x80\xc2", 110000)
	for _, size := range []int{256, 64 * 80, 8192, 1 << 20} {
		for j := -67; j <= 67; j++ {
			check(prefix[:size+j])
		}
	}
	for off := 0; off < 64; off++ {
		s := strings.Repeat("A", 128+off) + "汉😀" + prefix[:5257]
		check(s)
		if got := text.E寻找文本(s+"末尾", "末尾", 1, false); got != utf8.RuneCountInString(s)+1 {
			t.Fatalf("前缀 %d，位置 %d", off, got)
		}
	}
}

// Test搜索分块属性 在完整块的两侧移动目标与干扰字节，核对不同末字符和不完整尾块。
func Test搜索分块属性(t *testing.T) {
	for i := 0; i < 256; i++ {
		mark := byte(i)
		needle := "%%" + string(rune(i))
		for _, n := range []int{1023, 1024, 1025, 1277, 1278, 1279, 1280, 1281, 4095, 4096, 4097} {
			unit := byte('x')
			if mark == unit {
				unit = 'y'
			}
			prefix := strings.Repeat(string(unit), n)
			for _, data := range []string{prefix + needle, prefix + "%%", prefix + needle + prefix + needle, "x" + string(rune(i)) + prefix + needle} {
				want := strings.Index(data, needle)
				if want >= 0 {
					want = utf8.RuneCountInString(data[:want]) + 1
				}
				if got := text.E寻找文本(data, needle, 1, false); got != want {
					t.Fatalf("长度 %d 标志 %x，位置 %d，期望 %d", n, mark, got, want)
				}
			}
		}
	}
	for _, pos := range []int{(1 << 20) - 2, 1 << 20, (1 << 20) + 2} {
		s := strings.Repeat("a", pos) + "结束"
		if got := text.E寻找文本(s, "结束", 1, false); got != pos+1 {
			t.Fatalf("预筛上限 %d，位置 %d", pos, got)
		}
	}
}

// Benchmark逐字分割 分别测量短消息、长英文、汉字和损坏字节，计时后逐项核对最后一批。
func Benchmark逐字分割(b *testing.B) {
	for _, tc := range []struct{ name, input string }{
		{"短信", "订单 23 🌱"},
		{"英文", strings.Repeat("abc", 4096)},
		{"汉字", strings.Repeat("甲乙中", 4096)},
		{"损坏", strings.Repeat("中\xffA", 4096)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var parts []string
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				parts = text.E文本逐字分割(tc.input)
			}
			b.StopTimer()
			runes := []rune(tc.input)
			if len(runes) != len(parts) {
				b.Fatal("分割数量错误")
			}
			for i, c := range runes {
				if parts[i] != string(c) {
					b.Fatalf("第 %d 项不一致", i)
				}
			}
		})
	}
}

// Test长片段属性 从两端截取，逐个核对切口附近的完整编码、截断序列、损坏字节以及超长请求。
func Test长片段属性(t *testing.T) {
	check := func(s string, n int64) {
		t.Helper()
		r := []rune(s)
		end := int64(len(r))
		if n < end {
			end = n
		}
		start := int64(len(r)) - end
		if text.E取文本左边(s, n) != string(r[:end]) || text.E取文本右边(s, n) != string(r[start:]) || text.E文本删右边(s, n) != string(r[:start]) {
			t.Fatalf("%d 字节取 %d 个码点或从末尾删除时与码点序列不符", len(s), n)
		}
		if text.E取文本中间("前"+s, 1, n) != string(r[:end]) {
			t.Fatalf("%d 字节按非零偏移取 %d 个码点与期望不符", len(s), n)
		}
	}
	for _, n := range []int{511, 512, 513, 2047, 2048, 2049, 8192} {
		check(strings.Repeat("A", n+1), int64(n))
		for _, edge := range []string{"é", "猫", "🌱", "�", "\xc0\x80", "\xf0\xbf\xbf", "\x80\x80\x80\x80", "\xff"} {
			for k := 0; k <= 4; k++ {
				padding := strings.Repeat("a", n-k)
				check("ABC"+edge+padding, int64(n))
				check(padding+edge+"ABC", int64(n))
			}
		}
	}
	for _, unit := range []string{"a", "🌱", "甲xé🌱\xff", "\x80\xc2", "\xf4\x90\x80\x80"} {
		s := strings.Repeat(unit, 10000)
		for _, n := range []int64{511, 512, 513, 2048, 8193, 10000, math.MaxInt32 + 1, math.MaxInt64} {
			check(s, n)
		}
	}
}

// Test逆序分块属性 穷举尾部八字节中所有合法码点宽度组合，并把损坏序列放在分块切口附近。
func Test逆序分块属性(t *testing.T) {
	check := func(s string) {
		t.Helper()
		runes := []rune(s)
		for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
			runes[i], runes[j] = runes[j], runes[i]
		}
		if got := text.E文本颠倒(s); got != string(runes) {
			t.Fatalf("输入 %d 字节，逆序不一致，得到 %q，期望 %q", len(s), got, string(runes))
		}
	}
	var build func(string)
	build = func(tail string) {
		if len(tail) >= 8 {
			check(tail)
			check(strings.Repeat(tail+"z", 37))
			return
		}
		for _, r := range []rune{'a', 'ß', '林', '🦉'} {
			build(string(r+rune(len(tail))) + tail)
		}
	}
	build("")
	for _, seq := range []string{"\x80\x80\x80\x80", "\xf0\x9f\x8c", "\xed\xa0\x80", "\xff", "�", "🦉", "\x00", "中", "a\u0301"} {
		for pos := 1019; pos <= 1029; pos++ {
			check("起点\xff" + strings.Repeat("m", 1023) + seq + strings.Repeat("n", pos))
		}
	}
	rng := rand.New(rand.NewSource(123))
	for _, size := range []int{0, 1, 7, 8, 9, 16, 255, 256, 257, 1024, 2049, 65537} {
		data := make([]byte, size)
		for i := range data {
			data[i] = byte(rng.Intn(256))
		}
		check(string(data))
	}
}

// Test搜索首尾切口 用可能跨越首尾切口的字节检查正向位置与倒找偏移。合法多字节码点的一部分不能单独匹配。
func Test搜索首尾切口(t *testing.T) {
	check := func(s, sub string, start int, fold bool) {
		wantFirst, wantLast := 搜索参考(s, sub, start, fold)
		first := text.E寻找文本(s, sub, start, fold)
		last := text.E倒找文本(s, sub, start, fold)
		if first != wantFirst || last != wantLast {
			t.Fatalf("原文 %x，查找 %x，起点 %d，转小写 %t，得到 (%d,%d)，期望 (%d,%d)", s, sub, start, fold, first, last, wantFirst, wantLast)
		}
	}
	for lead := 0; lead < 256; lead++ {
		for next := 0x80; next < 0xc0; next++ {
			edge := string([]byte{byte(lead), byte(next)})
			s := edge + "AbC西湖😀İ" + edge
			for _, fold := range []bool{false, true} {
				check(s, edge[:1], 0, fold)
				check(s, edge[1:], 0, fold)
			}
		}
	}
	for _, unit := range []string{"🍐", "\xe4\xb8", "\x80\xff", "�", "İK", "\xed\xa0\x80", "\xf4\x8f\xbf\xbf", "AABAB"} {
		for _, size := range []int{0, 7, 8, 9, 23, 24, 25, 63, 64, 65, 255, 256, 257} {
			s := unit + strings.Repeat("a", size) + "aabaaba" + unit
			for _, sub := range []string{"", unit, unit[:len(unit)-1], unit[1:], "ABA", "aaba", "aabaaba", "aabaabaab", "�", "\xff"} {
				for _, start := range []int{math.MinInt, 0, 1, 2, size + 2, math.MaxInt} {
					check(s, sub, start, false)
					check(s, sub, start, true)
				}
			}
		}
	}
}

// Test定长覆盖分段属性 以独立解码的三段为准，核对区间两端、长前缀、替换串不足和损坏字节。
func Test定长覆盖分段属性(t *testing.T) {
	for _, n := range []int{0, 1, 15, 16, 63, 64, 65, 127, 128, 255, 256, 510, 511, 512, 513, 2047, 2048, 2049, 8191, 8192, 8193} {
		left := strings.Repeat("🌱", n) + "\xe2"
		right := "\xac" + strings.Repeat("甲\xff☀", n/4)
		at := n + 1
		for _, sub := range []string{"\x82", "\x82" + strings.Repeat("乙", n) + "\xe2", strings.Repeat("a中\xff", n) + "\ufffd"} {
			k := utf8.RuneCountInString(sub)
			src := left + strings.Repeat("文", k) + right
			want := string([]rune(left)) + string([]rune(sub)) + string([]rune(right))
			if text.E文本替换(src, at, k, sub+"\xff") != want {
				t.Fatalf("分段覆盖不一致，前缀 %d，替换 %d", at, k)
			}
			if text.E文本替换(src, at, k+1, sub) != src || text.E文本替换(src, utf8.RuneCountInString(src), 1, sub) != src {
				t.Fatalf("失败时改变了原文，前缀 %d，替换 %d", at, k)
			}
			if got := text.E文本删中间(src, int64(at), int64(k)); got != string([]rune(left))+string([]rune(right)) {
				t.Fatalf("删除改变了切口解码，前缀 %d，删除 %d", at, k)
			}
			if got := text.E文本替换(strings.Repeat("文", k), 0, k, sub+"后缀"); got != string([]rune(sub)) {
				t.Fatalf("全文覆盖不一致，替换 %d", k)
			}
		}
	}
}
