package charset

import (
	"bytes"
	"strings"

	"github.com/duolabmeng6/goefun/v2/internal/bom"
	"github.com/duolabmeng6/goefun/v2/internal/utf8scan"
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
// 短样本可能有歧义。带标记时的名称可能与 [Codec] 的键不同，例如 utf8 对应 utf-8。可将检测结果和带标记的预读数据一起传给 [NewReader]。评分相同时按候选顺序选择第一项。
func Mostlike(data []byte) string {
	if s := bom.Detect(data).Name; s != "" {
		return s
	}
	utf8无需评分 := utf8scan.Valid(data) && !bytes.Contains(data, []byte(hzShiftIn))
	if utf8无需评分 {
		return "utf-8"
	}
	return mostlikeByScore(data)
}

// MostlikeString 根据字符串中的原始字节推测编码。名称和选择规则与 [Mostlike] 相同，无候选时返回空串。
func MostlikeString(data string) string {
	if s := bom.Detect(data).Name; s != "" {
		return s
	}
	utf8无需评分 := utf8scan.ValidString(data) && !strings.Contains(data, hzShiftIn)
	if utf8无需评分 {
		return "utf-8"
	}
	return mostlikeByScore([]byte(data))
}

const hzShiftIn = "~{"

// mostlikeByScore 按分组评分，首选组没有候选时才尝试后备组。
func mostlikeByScore(data []byte) string {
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
	if s := bom.Detect(data).Name; s != "" {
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
