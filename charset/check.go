package charset

import "sort"

// detect 表示逐字节更新状态的候选编码检测器。
type detect interface {

	// String 返回候选编码名称。
	String() string

	// Feed 消耗一个字节并报告是否继续保留候选。
	Feed(byte) bool

	// Priority 返回当前样本的排序分数，分数越高越优先。
	Priority() float64
}

// check 逐字节就地淘汰不匹配的检测器，返回仍可能匹配的子切片。检测器状态会随输入改变。
func check(data []byte, lst []detect) []detect {
	for _, c := range data {
		for i, l := 0, len(lst); i < l; {
			if !lst[i].Feed(c) {
				copy(lst[i:], lst[i+1:])
				l--
				lst = lst[:l]
			} else {
				i++
			}
		}
	}
	if len(lst) == 0 {
		return nil
	}
	return lst
}

// Mostlike 推测样本最可能使用的编码，优先根据字节顺序标记判断。无候选时返回空串。
//
// 短样本可能有歧义。带标记时的名称可能与 [Codec] 的键不同，例如 utf8 对应 utf-8，使用前须核对。评分相同时按候选顺序选择第一项。
func Mostlike(data []byte) string {
	if s := checkbom(data); s != "" {
		return s
	}
	lb := check(data, []detect{&utf8{}, &utf16BE{}, &utf16LE{}, &utf32BE{}, &utf32LE{}, &hzgb2312{}})
	if len(lb) > 0 {
		x, y := 0, lb[0].Priority()
		for i, l := range lb {
			if r := l.Priority(); y < r {
				x, y = i, r
			}
		}
		return lb[x].String()
	}
	lp := check(data, []detect{&gbk{}, &big5{}, &eucJP{}, &shiftJIS{}, &iso2022JP{}, &eucKR{}, &gb18030{}})
	if len(lp) > 0 {
		x, y := 0, lp[0].Priority()
		for i, l := range lp {
			if r := l.Priority(); y < r {
				x, y = i, r
			}
		}
		return lp[x].String()
	}
	return ""
}

// Possible 按启发式评分从高到低返回候选编码。识别出字节顺序标记时仅返回该名称，无候选时返回 nil。
//
// 名称规则与限制见 [Mostlike]。候选列表不能保证数据一定能被完整解码。
func Possible(data []byte) []string {
	if s := checkbom(data); s != "" {
		return []string{s}
	}
	lb := check(data, []detect{
		&utf8{}, &utf16BE{}, &utf16LE{}, &utf32BE{}, &utf32LE{},
		&hzgb2312{}, &gbk{}, &big5{}, &gb18030{},
		&eucKR{}, &eucJP{}, &shiftJIS{}, &iso2022JP{}})
	if l := len(lb); l > 0 {
		x := make(tks, l)
		for i, e := range lb {
			x[i] = tk{e.Priority(), e.String()}
		}
		sort.Stable(sort.Reverse(x))
		s := make([]string, l)
		for i, y := range x {
			s[i] = y.s
		}
		return s
	}
	return nil
}

type tk struct {
	f float64
	s string
}

type tks []tk

// Len 返回参与排序的编码候选数。
func (t tks) Len() int { return len(t) }

// Less 按分数从小到大比较两项，供调用方反向稳定排序。
func (t tks) Less(i, j int) bool { return t[i].f < t[j].f }

// Swap 交换候选及其评分，两个下标必须有效。
func (t tks) Swap(i, j int) { t[i], t[j] = t[j], t[i] }
