package charset

import "math"

// 每行保存同一词的参考频率与各编码的字节值，单字在前，字对在后。
// 使用显式的字节值，避免程序启动时用各个编码器重新转换文本。
var (
	chineseRate                           [80]float64
	japaneseRate, koreanRate              [50]float64
	gbIndex, big5Index                    = make(map[uint32]int, 80), make(map[uint32]int, 80)
	eucJPIndex, shiftJISIndex, isoJPIndex = make(map[uint32]int, 50), make(map[uint32]int, 50), make(map[uint32]int, 50)
	eucKRIndex                            = make(map[uint32]int, 50)
)

// init 将同一语言的字频与各编码的查找下标关联。运行期间只读。
func init() {
	for i, row := range [...]struct {
		rate     float64
		gb, big5 uint32
	}{
		{11.096582, 0xB5C4, 0xAABA},  // 的
		{3.6654361, 0xD2BB, 0xA440},  // 一
		{2.6676806, 0xD4DA, 0xA662},  // 在
		{2.6263398, 0xC8CB, 0xA448},  // 人
		{2.5763892, 0xC1CB, 0xA446},  // 了
		{2.5239474, 0xD3D0, 0xA6B3},  // 有
		{2.4985507, 0xD6D0, 0xA4A4},  // 中
		{2.4750994, 0xCAC7, 0xAC4F},  // 是
		{2.3198212, 0xC4EA, 0xA67E},  // 年
		{2.1991706, 0xBACD, 0xA94D},  // 和
		{2.1485313, 0xB4F3, 0xA46A},  // 大
		{2.0583049, 0xB2BB, 0xA4A3},  // 不
		{1.6294498, 0xB9A4, 0xA475},  // 工
		{1.5714877, 0xC9CF, 0xA457},  // 上
		{1.5505652, 0xB5D8, 0xA661},  // 地
		{1.5171042, 0xCAD0, 0xA5AB},  // 市
		{1.4632588, 0xD2AA, 0xAD6E},  // 要
		{1.3827674, 0xB3F6, 0xA558},  // 出
		{1.3586011, 0xD0D0, 0xA6E6},  // 行
		{1.3175501, 0xD7F7, 0xA740},  // 作
		{1.2955099, 0xC9FA, 0xA5CD},  // 生
		{1.2891391, 0xBCD2, 0xAE61},  // 家
		{1.2473995, 0xD2D4, 0xA548},  // 以
		{1.2101566, 0xB3C9, 0xA6A8},  // 成
		{1.2006361, 0xB5BD, 0xA8EC},  // 到
		{1.1811662, 0xC8D5, 0xA4E9},  // 日
		{1.1687556, 0xC3F1, 0xA5C1},  // 民
		{1.1265230, 0xCED2, 0xA7DA},  // 我
		{1.0738254, 0xB2BF, 0xB3A1},  // 部
		{1.0529029, 0xB6E0, 0xA668},  // 多
		{1.0516987, 0xC8AB, 0xA5FE},  // 全
		{1.0421782, 0xBDA8, 0xABD8},  // 建
		{1.0221174, 0xCBFB, 0xA54C},  // 他
		{1.0187194, 0xB9AB, 0xA4BD},  // 公
		{0.99280710, 0xD5B9, 0xAE69}, // 展
		{0.97053741, 0xC0ED, 0xB27A}, // 理
		{0.94195711, 0xD0C2, 0xB773}, // 新
		{0.92766508, 0xB7BD, 0xA4E8}, // 方
		{0.90901544, 0xD6F7, 0xA544}, // 主
		{0.89599532, 0xC6F3, 0xA5F8}, // 企
		{0.87450082, 0xD6C6, 0xA8EE}, // 制
		{0.87105764, 0xD5FE, 0xAC46}, // 政
		{0.86749028, 0xD3C3, 0xA5CE}, // 用
		{0.84886698, 0xCDAC, 0xA650}, // 同
		{0.84326005, 0xB7A8, 0xAA6B}, // 法
		{0.83719403, 0xB8DF, 0xB0AA}, // 高
		{0.81264394, 0xB1BE, 0xA5BB}, // 本
		{0.79300463, 0xD4C2, 0xA4EB}, // 月
		{0.78911364, 0xB6A8, 0xA977}, // 定
		{0.77508878, 0xBBAF, 0xA4C6}, // 化
		{0.77478774, 0xBCD3, 0xA55B}, // 加
		{0.77030219, 0xBACF, 0xA658}, // 合
		{0.76452216, 0xC6B7, 0xAB7E}, // 品
		{0.76275353, 0xD6D8, 0xADAB}, // 重
		{0.75337227, 0xB7D6, 0xA4C0}, // 分
		{0.74597789, 0xC1A6, 0xA44F}, // 力
		{0.73151276, 0xCDE2, 0xA57E}, // 外
		{0.70293998, 0xBECD, 0xB44E}, // 就
		{0.70249971, 0xB5C8, 0xB5A5}, // 等
		{0.69440917, 0xCFC2, 0xA455}, // 下
		{0.67208680, 0xD4AA, 0xA4B8}, // 元
		{0.67004723, 0xC9E7, 0xAAC0}, // 社
		{0.66755610, 0xC7B0, 0xAB65}, // 前
		{0.65572510, 0xC3E6, 0xADB1}, // 面
		{0.64185452, 0xD2B2, 0xA45D}, // 也
		{0.62394997, 0xD6AE, 0xA4A7}, // 之
		{0.61391394, 0xB6F8, 0xA6D3}, // 而
		{0.61310865, 0xC0FB, 0xA751}, // 利
		{0.60858923, 0xCEC4, 0xA4E5}, // 文
		{0.60489393, 0xCAC2, 0xA8C6}, // 事
		{0.60081479, 0xBFC9, 0xA569}, // 可
		{0.58719258, 0xB8C4, 0xA7EF}, // 改
		{0.57844351, 0xB8F7, 0xA655}, // 各
		{0.56740650, 0xBAC3, 0xA66E}, // 好
		{0.56673668, 0xBDF0, 0xAAF7}, // 金
		{0.56579968, 0xCBBE, 0xA571}, // 司
		{0.56292096, 0xC6E4, 0xA8E4}, // 其
		{0.54127970, 0xC6BD, 0xA5AD}, // 平
		{0.54109531, 0xB4FA, 0xA54E}, // 代
		{0.53594371, 0xCCEC, 0xA4D1}, // 天
	} {
		chineseRate[i] = row.rate
		gbIndex[row.gb] = i
		big5Index[row.big5] = i
	}
	for i, row := range [...]struct {
		rate                   float64
		eucJP, shiftJIS, isoJP uint32
	}{
		{13.519689, 0x0000A4CE, 0x000082CC, 0x0000244E}, // の
		{7.8064841, 0x0000A1BC, 0x0000815B, 0x0000213C}, // ー
		{7.0557495, 0x0000A4CB, 0x000082C9, 0x0000244B}, // に
		{6.1269885, 0x0000A5F3, 0x00008393, 0x00002573}, // ン
		{5.5134635, 0x0000A4F2, 0x000082F0, 0x00002472}, // を
		{5.4387525, 0x0000A4A4, 0x000082A2, 0x00002424}, // い
		{5.1905212, 0x0000A4C7, 0x000082C5, 0x00002447}, // で
		{5.1375574, 0x0000A4BF, 0x000082BD, 0x0000243F}, // た
		{5.0791404, 0x0000A4AC, 0x000082AA, 0x0000242C}, // が
		{5.0040049, 0x0000A4B7, 0x000082B5, 0x00002437}, // し
		{4.8368521, 0x0000A4EB, 0x000082E9, 0x0000246B}, // る
		{4.3371569, 0x0000A4CF, 0x000082CD, 0x0000244F}, // は
		{3.7442689, 0x0000C6FC, 0x000093FA, 0x0000467C}, // 日
		{3.7163829, 0x0000A4CA, 0x000082C8, 0x0000244A}, // な
		{3.6933949, 0x0000A5B9, 0x00008358, 0x00002539}, // ス
		{3.5203645, 0x0000A4C6, 0x000082C4, 0x00002446}, // て
		{3.4846090, 0x0000A4C8, 0x000082C6, 0x00002448}, // と
		{3.4105837, 0x0000A4B9, 0x000082B7, 0x00002439}, // す
		{3.3840365, 0x0000A4DE, 0x000082DC, 0x0000245E}, // ま
		{6.3838022, 0xA4B7A4BF, 0x82B582BD, 0x2437243F}, // した
		{5.4266445, 0xA4B9A1A3, 0x82B78142, 0x24392123}, // す。
		{5.1850429, 0xA4DEA4B9, 0x82DC82B7, 0x245E2439}, // ます
		{4.8647572, 0xA4C6A4A4, 0x82C482A2, 0x24462424}, // てい
		{4.5490246, 0xA4B9A4EB, 0x82B782E9, 0x2439246B}, // する
		{4.3128299, 0xA4B7A4C6, 0x82B582C4, 0x24372446}, // して
		{4.1220244, 0xA4ABA4E9, 0x82A982E7, 0x242B2469}, // から
		{4.1159061, 0xBFB7CAB9, 0x905695B7, 0x3F374A39}, // 新聞
		{4.1069421, 0xA4C3A4BF, 0x82C182BD, 0x2443243F}, // った
		{3.9265235, 0xA4BFA1A3, 0x82BD8142, 0x243F2123}, // た。
		{3.5267000, 0xC6FCCBDC, 0x93FA967B, 0x467C4B5C}, // 日本
		{3.4137249, 0xA5E5A1BC, 0x8385815B, 0x2565213C}, // ュー
		{3.0992729, 0xA4B5A4EC, 0x82B382EA, 0x2435246C}, // され
		{3.0696774, 0xA1BCA5B9, 0x815B8358, 0x213C2539}, // ース
		{2.8562485, 0xA4C3A4C6, 0x82C182C4, 0x24432446}, // って
		{2.8340519, 0xA4B5A4F3, 0x82B382F1, 0x24352473}, // さん
		{2.6256029, 0xA5CBA5E5, 0x836A8385, 0x254B2565}, // ニュ
		{2.5968612, 0xA5A4A5F3, 0x83438393, 0x25242573}, // イン
		{2.5271410, 0xA4CAA4A4, 0x82C882A2, 0x244A2424}, // ない
		{2.4870164, 0xA4A4A4EB, 0x82A282E9, 0x2424246B}, // いる
		{2.4750644, 0xA5F3A5C8, 0x83938367, 0x25732548}, // ント
		{2.4464649, 0xA4A4A4BF, 0x82A282BD, 0x2424243F}, // いた
		{2.2826938, 0xA4CAA4C9, 0x82C882C7, 0x244A2449}, // など
		{2.2466954, 0xA1BCA5C8, 0x815B8367, 0x213C2548}, // ート
		{2.2151079, 0xB5ADBBF6, 0x8B4C8E96, 0x352D3B76}, // 記事
		{2.1274598, 0xA5C3A5AF, 0x8362834E, 0x2543252F}, // ック
		{2.0685534, 0xA5BFA1BC, 0x835E815B, 0x253F213C}, // ター
		{2.0681265, 0xA1BCA5EB, 0x815B838B, 0x213C256B}, // ール
		{2.0476373, 0xA5B3A5F3, 0x83528393, 0x25332573}, // コン
		{1.9984064, 0xA5BFA5EB, 0x835E838B, 0x253F256B}, // タル
		{1.9939955, 0xA5C7A5B8, 0x83668357, 0x25472538}, // デジ
	} {
		japaneseRate[i] = row.rate
		eucJPIndex[row.eucJP] = i
		shiftJISIndex[row.shiftJIS] = i
		isoJPIndex[row.isoJP] = i
	}
	for i, row := range [...]struct {
		rate  float64
		eucKR uint32
	}{
		{12.029239, 0x0000C0CC}, // 이
		{9.3873130, 0x0000B4D9}, // 다
		{6.8661594, 0x0000B4C2}, // 는
		{6.6461597, 0x0000C0C7}, // 의
		{6.5611274, 0x0000BFA1}, // 에
		{5.8846364, 0x0000B0A1}, // 가
		{5.7211411, 0x0000C1F6}, // 지
		{4.8970494, 0x0000B0ED}, // 고
		{4.8446335, 0x0000B1E2}, // 기
		{4.7994759, 0x0000C7D1}, // 한
		{4.5382234, 0x0000C0BB}, // 을
		{4.5302760, 0x0000B7CE}, // 로
		{4.2252441, 0x0000C7CF}, // 하
		{4.0689611, 0x0000BBE7}, // 사
		{3.9018826, 0x0000BEC6}, // 아
		{3.7093082, 0x0000C0CE}, // 인
		{3.7068735, 0x0000B4EB}, // 대
		{3.6822963, 0x0000BCAD}, // 서
		{9.0615969, 0xB4CFB4D9}, // 니다
		{8.1209906, 0xC0B8B7CE}, // 으로
		{8.0476394, 0xBFA1BCAD}, // 에서
		{5.0127652, 0xC7CFB4C2}, // 하는
		{4.5314464, 0xC7DFB4D9}, // 했다
		{4.3660822, 0xBDC0B4CF}, // 습니
		{3.7699416, 0xC0D6B4D9}, // 있다
		{3.4368804, 0xC7D1B1B9}, // 한국
		{3.1274056, 0xC7CFB0ED}, // 하고
		{3.1027824, 0xC0CCB6F3}, // 이라
		{2.9760377, 0xC0CCB4D9}, // 이다
		{2.7979731, 0xB4EBC5EB}, // 대통
		{2.7977139, 0xC5EBB7C9}, // 통령
		{2.5605536, 0xB1EEC1F6}, // 까지
		{2.5094929, 0xC1F6B8B8}, // 지만
		{2.4934230, 0xC7D1B4D9}, // 한다
		{2.4211086, 0xC0D6B4C2}, // 있는
		{2.1100787, 0xB5E9C0CC}, // 들이
		{2.1051540, 0xBFF9C8A3}, // 월호
		{2.0893433, 0xBEC6C0CC}, // 아이
		{2.0551300, 0xBCBCBFF9}, // 세월
		{2.0543525, 0xB4D9B0ED}, // 다고
		{1.9416041, 0xB6F3B0ED}, // 라고
		{1.9154258, 0xBACEC5CD}, // 부터
		{1.8959864, 0xC7CFC1F6}, // 하지
		{1.8770654, 0xB4D9B4C2}, // 다는
		{1.8524422, 0xB1E2C0DA}, // 기자
		{1.8304109, 0xBEFAB4D9}, // 었다
		{1.8148595, 0xC7D4B2B2}, // 함께
		{1.7977528, 0xB6F3B4C2}, // 라는
		{1.7643171, 0xBFA1B0D4}, // 에게
		{1.7622436, 0xBCADBFEF}, // 서울
	} {
		koreanRate[i] = row.rate
		eucKRIndex[row.eucKR] = i
	}
}

// hanCounts 汇总 GBK、Big5 和 HZ 检测器命中的汉字。
type hanCounts struct {
	rune
	hold  [80]int
	total int
}

// count 累计当前字符在指定字典中的命中数。
func (h *hanCounts) count(dict map[uint32]int) {
	if i, ok := dict[uint32(h.rune)]; ok {
		h.hold[i]++
		h.total++
	}
}

// Priority 用样本的百分比分布与参考分布的绝对偏差打分，无命中时返回 0。
func (h *hanCounts) Priority() float64 {
	if h.total == 0 {
		return 0
	}
	var deviation float64
	for i, n := range h.hold {
		deviation += math.Abs(100*float64(n)/float64(h.total) - chineseRate[i])
	}
	return 100 - deviation
}

// wordCounts 汇总日文和韩文的单字、相邻字对命中数。
type wordCounts struct {
	last, curr     rune
	hold           [50]int
	singles, pairs int
}

// count 按字典区分单字与前后相邻的两个字符。
func (w *wordCounts) count(dict map[uint32]int) {
	if i, ok := dict[uint32(w.curr)]; ok {
		w.hold[i]++
		w.singles++
	}
	if w.last != 0 {
		if i, ok := dict[uint32(w.last)<<16|uint32(w.curr)]; ok {
			w.hold[i]++
			w.pairs++
		}
	}
	w.last = w.curr
}

// score 在 split 处分开单字和字对。沿用单字计数作为分母，只有字对时用字对数，避免除零。
func (w *wordCounts) score(freq []float64, split int) float64 {
	var deviation float64
	total := w.singles
	if total == 0 {
		if w.pairs == 0 {
			return 0
		}
		total = w.pairs
		deviation = 100
	} else {
		for i, n := range w.hold[:split] {
			deviation += math.Abs(100*float64(n)/float64(total) - freq[i])
		}
	}
	if w.pairs == 0 {
		deviation += 100
	} else {
		for i, n := range w.hold[split:] {
			deviation += math.Abs(100*float64(n)/float64(total) - freq[split+i])
		}
	}
	return 100 - deviation/2
}
