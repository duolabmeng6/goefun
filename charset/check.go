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
		valid := lst[:0]
		for _, d := range lst {
			if d.Feed(c) {
				valid = append(valid, d)
			}
		}
		if len(valid) == 0 {
			return nil
		}
		lst = valid
	}
	return lst
}

// primary 构造优先检测的候选，每个样本使用独立状态。
func primary() []detect {
	return []detect{&unicodePrefix{name: "utf-8"}, &unicodePrefix{name: "utf-16be"}, &unicodePrefix{name: "utf-16le"}, &unicodePrefix{name: "utf-32be"}, &unicodePrefix{name: "utf-32le"}, &hzgb2312{}}
}

// Mostlike 推测样本最可能使用的编码，优先根据字节顺序标记判断。无候选时返回空串。
//
// 短样本可能有歧义。带标记时的名称可能与 [Codec] 的键不同，例如 utf8 对应 utf-8，使用前须核对。评分相同时按候选顺序选择第一项。
func Mostlike(data []byte) string {
	if s := checkbom(data); s != "" {
		return s
	}
	candidates := check(data, primary())
	if len(candidates) == 0 {
		candidates = check(data, []detect{&gbk{}, &big5{}, &eucJP{}, &shiftJIS{}, &iso2022JP{}, &eucKR{}, &gb18030{}})
	}
	if len(candidates) == 0 {
		return ""
	}
	best, score := candidates[0], candidates[0].Priority()
	for _, candidate := range candidates[1:] {
		if s := candidate.Priority(); s > score {
			best, score = candidate, s
		}
	}
	return best.String()
}

// Possible 按启发式评分从高到低返回候选编码。识别出字节顺序标记时仅返回该名称，无候选时返回 nil。
//
// 名称规则与限制见 [Mostlike]。候选列表不能保证数据一定能被完整解码。
func Possible(data []byte) []string {
	if s := checkbom(data); s != "" {
		return []string{s}
	}
	candidates := append(primary(), &gbk{}, &big5{}, &gb18030{}, &eucKR{}, &eucJP{}, &shiftJIS{}, &iso2022JP{})
	candidates = check(data, candidates)
	if len(candidates) == 0 {
		return nil
	}
	type ranked struct {
		score float64
		name  string
	}
	ranks := make([]ranked, len(candidates))
	for i, d := range candidates {
		ranks[i] = ranked{d.Priority(), d.String()}
	}
	sort.SliceStable(ranks, func(i, j int) bool { return ranks[i].score > ranks[j].score })
	names := make([]string, len(candidates))
	for i, r := range ranks {
		names[i] = r.name
	}
	return names
}
