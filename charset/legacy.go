package charset

type action byte

const (
	reject action = iota
	skip
	saveLead
	countPair
	breakPair
)

type transition struct {
	lo, hi, next byte
	action       action
}

type byteRow struct {
	next   [8]byte
	action [8]action
}

type prefixRules struct {
	name       string
	table      [256]byteRow
	index      map[uint32]int
	rates      []float64
	split      int  // 字对频率的起始下标
	mask       rune // HZ 的两个字节均需补高位才能查 GBK 字典
	fixedScore float64
}

// compile 将每个状态的字节闭区间展开为只读转移表，最多支持 8 个状态。
// 区间重叠时选用首个匹配项，使 HZ 和 ISO-2022-JP 的转义符优先于普通 ASCII。
func (r prefixRules) compile(rows [][]transition) *prefixRules {
	for i, row := range rows {
		for _, t := range row {
			for x := int(t.lo); x <= int(t.hi); x++ {
				if r.table[x].action[i] == reject {
					r.table[x].next[i] = t.next
					r.table[x].action[i] = t.action
				}
			}
		}
	}
	return &r
}

type detector struct {
	*prefixRules
	state byte
	lead  rune
	han   hanCounts
	words wordCounts
}

// scan 延续上次的状态检查样本前缀并累计字频。遇到不匹配的字节返回 false，末尾字符不完整仍可返回 true。
func (d *detector) scan(data []byte) bool {
	table, state := &d.table, d.state
	for _, x := range data {
		row := &table[x]
		op := row.action[state]
		if op == reject {
			d.state = state
			return false
		}
		state = row.next[state]
		if op == skip {
			continue
		}
		switch op {
		case saveLead:
			d.lead = rune(x) << 8
		case countPair:
			d.count(d.lead | rune(x))
		case breakPair:
			d.words.last = 0 // Shift-JIS 字典只含双字节字符，单字节只隔断字对。
		}
	}
	d.state = state
	return true
}

// count 按当前编码的字典统计汉字，或统计日文、韩文的单字和相邻字对。
func (d *detector) count(code rune) {
	if d.rates != nil {
		d.words.curr = code
		d.words.count(d.index)
		return
	}
	d.han.rune = code | d.mask
	d.han.count(d.index)
}

// Priority 按字频评分。Unicode 固定为 0，GB 18030 固定为 -100。
func (d *detector) Priority() float64 {
	if d.rates != nil {
		return d.words.score(d.rates, d.split)
	}
	if d.index != nil {
		return d.han.Priority()
	}
	return d.fixedScore
}

var gbk = prefixRules{name: "gbk", index: gbIndex}.compile([][]transition{
	0: {{0, 0x7f, 0, skip}, {0x81, 0xfe, 1, saveLead}},
	1: {{0x40, 0x7e, 0, countPair}, {0x80, 0xfe, 0, countPair}},
})

var big5 = prefixRules{name: "big5", index: big5Index}.compile([][]transition{
	0: {{0, 0x7f, 0, skip}, {0xa1, 0xf9, 1, saveLead}},
	1: {{0x40, 0x7e, 0, countPair}, {0xa1, 0xfe, 0, countPair}},
})

var gb18030 = prefixRules{name: "gb18030", fixedScore: -100}.compile([][]transition{
	0: {{0, 0x7f, 0, skip}, {0x81, 0xfe, 1, skip}},
	1: {{0x40, 0x7e, 0, skip}, {0x80, 0xfe, 0, skip}, {'0', '9', 2, skip}},
	2: {{0x81, 0xfe, 3, skip}},
	3: {{'0', '9', 0, skip}},
})

var eucKR = prefixRules{name: "euc-kr", index: eucKRIndex, rates: koreanRate[:], split: 18}.compile([][]transition{
	0: {{0, 0x7f, 0, skip}, {0xa1, 0xfe, 1, saveLead}},
	1: {{0xa1, 0xfe, 0, countPair}},
})

var eucJP = prefixRules{name: "euc-jp", index: eucJPIndex, rates: japaneseRate[:], split: 19}.compile([][]transition{
	0: {{0, 0x7f, 0, skip}, {0xa1, 0xfe, 1, saveLead}, {0x8f, 0x8f, 2, skip}, {0x8e, 0x8e, 4, skip}},
	1: {{0xa1, 0xfe, 0, countPair}},
	2: {{0xa1, 0xfe, 3, skip}},
	3: {{0xa1, 0xfe, 0, skip}},
	4: {{0xa1, 0xde, 0, skip}}, // 沿用半角假名的上界 0xde
})

var shiftJIS = prefixRules{name: "shift-jis", index: shiftJISIndex, rates: japaneseRate[:], split: 19}.compile([][]transition{
	0: {{0, 0x7f, 0, breakPair}, {0xa1, 0xdf, 0, breakPair}, {0x81, 0x9f, 1, saveLead}, {0xe0, 0xef, 1, saveLead}},
	1: {{0x40, 0x7e, 0, countPair}, {0x80, 0xfc, 0, countPair}},
})

var hzgb2312 = prefixRules{name: "hz-gb2312", index: gbIndex, mask: 0x8080}.compile([][]transition{
	0: {{'~', '~', 1, skip}, {0, 0x7f, 0, skip}},
	1: {{'~', '~', 0, skip}, {'{', '{', 2, skip}},
	2: {{'~', '~', 3, skip}, {0x21, 0x77, 4, saveLead}},
	3: {{'}', '}', 0, skip}},
	4: {{0x21, 0x7e, 2, countPair}},
})

var iso2022JP = prefixRules{name: "iso-2022-jp", index: isoJPIndex, rates: japaneseRate[:], split: 19}.compile([][]transition{
	0: {{0x1b, 0x1b, 1, skip}, {0, 0x7f, 0, skip}, {0xa1, 0xdf, 0, skip}},
	1: {{0x1b, 0x1b, 1, skip}, {'(', '(', 2, skip}, {'$', '$', 3, skip}},
	2: {{'B', 'B', 0, skip}, {'J', 'J', 4, skip}},
	3: {{'@', '@', 4, skip}, {'B', 'B', 6, skip}},
	// ESC ( J 和 ESC $ @ 只校验双字节，ESC $ B 还参与统计。
	4: {{0x1b, 0x1b, 1, skip}, {0x21, 0x7e, 5, skip}},
	5: {{0x21, 0x7e, 4, skip}},
	6: {{0x1b, 0x1b, 1, skip}, {0x21, 0x7e, 7, saveLead}},
	7: {{0x21, 0x7e, 6, countPair}},
})
