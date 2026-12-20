package charset

import (
	"bytes"
	"unicode/utf8"
)

// 同分时，Mostlike 的后备组将 EUC-JP 排在 EUC-KR 前，Possible 的顺序相反。
var (
	primary  = [...]*prefixRules{utf8Rules, utf16BE, utf16LE, utf32BE, utf32LE, hzgb2312}
	fallback = [...]*prefixRules{gbk, big5, eucJP, shiftJIS, iso2022JP, eucKR, gb18030}
	allRules = append(primary[:], gbk, big5, gb18030, eucKR, eucJP, shiftJIS, iso2022JP)
)

type ranked struct {
	name  string
	score float64
}

// check 复用 buf，按得分从高到低返回接受样本的候选，同分时保留 rules 中的顺序。非空样本无候选时返回 nil。
func check(data []byte, rules []*prefixRules, buf []ranked) []ranked {
	valid := buf[:0]
	for _, r := range rules {
		d := detector{prefixRules: r}
		if !d.scan(data) {
			continue
		}
		valid = append(valid, ranked{r.name, d.Priority()})
		for i := len(valid) - 1; i > 0 && valid[i].score > valid[i-1].score; i-- {
			valid[i], valid[i-1] = valid[i-1], valid[i]
		}
	}
	if len(valid) == 0 && len(data) > 0 {
		return nil
	}
	return valid
}

// Mostlike 推测样本最可能使用的编码，优先根据字节顺序标记判断。无候选时返回空串。
//
// 短样本可能有歧义。带标记时的名称可能与 [Codec] 的键不同，例如 utf8 对应 utf-8，使用前须核对。评分相同时按候选顺序选择第一项。
func Mostlike(data []byte) string {
	if s := checkbom(data); s != "" {
		return s
	}
	// 合法 UTF-8 一定通过前缀检测，且在同为 0 分的 Unicode 候选中排首位。
	// 其余首选只有 HZ-GB2312，必须先读到 "~{" 才能统计汉字并得分。
	if utf8.Valid(data) && !bytes.Contains(data, []byte("~{")) {
		return "utf-8"
	}
	var buf [len(fallback)]ranked
	candidates := check(data, primary[:], buf[:])
	if len(candidates) == 0 {
		candidates = check(data, fallback[:], buf[:])
	}
	if len(candidates) == 0 {
		return ""
	}
	return candidates[0].name
}

// Possible 按启发式评分从高到低返回候选编码。识别出字节顺序标记时仅返回该名称，无候选时返回 nil。
//
// 名称规则与限制见 [Mostlike]。候选列表不能保证数据一定能被完整解码。
func Possible(data []byte) []string {
	if s := checkbom(data); s != "" {
		return []string{s}
	}
	var buf [len(primary) + len(fallback)]ranked
	ranks := check(data, allRules, buf[:])
	if len(ranks) == 0 {
		return nil
	}
	names := make([]string, len(ranks))
	for i, r := range ranks {
		names[i] = r.name
	}
	return names
}
