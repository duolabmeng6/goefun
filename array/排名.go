package array

import "math/bits"

// rankTree 每 64 项作为一个块，按区间保存累计删除数。64 位平台至多把底部十二层两两合并。
type rankTree struct {
	lost   []int
	step   int
	packed uint8
	cached bool
}

// build 为至少两个块建立索引，draws 为本次要移除的总项数。合并后的节点最多覆盖 64 × 4⁶ 项，三个分界均可用 19 位表示。
func (t *rankTree) build(blocks, draws int) {
	depth := bits.Len(uint(blocks - 1))
	pairs := 0
	if bits.UintSize == 64 {
		pairs = min(depth/2, 6)
	}
	// 每块另用一个机器字缓存八个字节的前缀计数。抽取较少时直接按位计算。
	t.reset(blocks, pairs, draws/16 >= blocks)
}

// reset 从根向叶存放各层。上层用每节点一个计数的树状数组，下层每节点用一个机器字保存三个前缀。
// pairs 是从叶子开始合并的层对数，32 位平台必须为零。二分对照传零。
// cache 表示抽取量足以使用缓存，实际启用还取决于位宽和池内的存储上限。
func (t *rankTree) reset(blocks, pairs int, cache bool) {
	leaves := blocks
	t.step = 1 << (bits.Len(uint(blocks-1)) - 1)
	t.packed = uint8(pairs)
	n := 0
	for range pairs {
		blocks = (blocks + 3) / 4
		n += blocks
	}
	n += blocks - 1
	// 同一份分配先放树节点，再放前缀表。可复用的索引容量不超过原来的 511 个机器字。
	need := n
	t.cached = bits.UintSize == 64 && cache && (leaves > maxRemovalBlocks || leaves+n < maxRemovalBlocks)
	if t.cached {
		need += leaves
	}
	if cap(t.lost) < need {
		t.lost = make([]int, need)[:n]
	} else {
		t.lost = t.lost[:n]
		clear(t.lost)
	}
	prefix := t.lost[n:need]
	// 最后一块的补位排在真实位置之后，与直接按位计算时一样，合法排名不会选到它。
	// 低字节至高字节依次保存 8、16、…、64。只有 64 位平台上的前缀表才非空。
	initial := uint64(0x4038302820181008)
	for i := range prefix {
		prefix[i] = int(initial)
	}
}

// take 按层更新排名。x 是当前区间的原始起点加上区间内的剩余排名，两者共用一个整数。
// 进入宽度为 64 的块后，高位是块号，低六位是块内排名。
func (t *rankTree) take(removed []uint64, ranks, positions []int) {
	positions = positions[:len(ranks)]
	// 四分部分的根节点各自覆盖 1<<shift 块。上层树状数组把这些节点作为叶子。
	shift := uint(2 * t.packed)
	top := (len(removed) - 1) >> shift
	lost := t.lost[:top]
	for width := t.step * 64; width >= 64<<shift; width >>= 1 {
		// 半宽 width 以元素计，是二次幂。清除低位后得到对齐的区间起点。
		mask := width + (width - 1)
		for i, x := range ranks {
			split := (x &^ mask) + width
			node := (split >> ((shift + 6) & 63)) - 1
			if uint(node) >= uint(len(lost)) {
				continue
			}
			// 把左半段已删数加回，越过分界时就得到右半段的起点加剩余排名。
			// 落在左半段则维持 x，只增加本节点的删除数。见 P118 和 P119。
			count := lost[node]
			next := x + count
			if next < split {
				next = x
				count++
			}
			lost[node] = count
			ranks[i] = next
		}
	}
	// 从上向下，每层覆盖的块数缩小为四分之一。最后一个节点可以不满。
	levels := t.lost[top:]
	for ; shift > 0; shift -= 2 {
		nodes := ((len(removed) - 1) >> shift) + 1
		layer := levels[:nodes]
		levels = levels[nodes:]
		// 一个节点内有三个分界，每个字段占 20 位。最高字段对应第一处分界。
		// 位置在层内的高位给出节点号，低位为局部排名。见 P128、P129。
		logWidth := (shift + 6) & 63
		const ones = 1<<40 | 1<<20 | 1
		const high = ones << 19
		offset := uint64(high) - (uint64(1<<40|2<<20|3) << (logWidth - 2))
		mask := 1<<logWidth - 1
		for i, x := range ranks {
			node := uint(x) >> logWidth
			prev := uint64(layer[node])
			// 每个字段在排名加上左边删除数后达到原分界时置位，未越过的分界才增加删除数。
			crossed := ((uint64(x&mask)*ones + prev + offset) & high) >> 19
			// 最低置位指向最后越过的分界。未越过任何分界时，取恒为零的第 63 位。
			at := bits.TrailingZeros64(crossed|1<<63) & 63
			layer[node] = int(prev + (ones ^ crossed))
			ranks[i] = x + int((prev>>at)&0xfffff)
		}
	}
	if t.cached {
		// 有效树节点之后的区域保存每个块的八个累计值。复用时只取本次的块数。
		prefix := t.lost[len(t.lost) : len(t.lost)+len(removed)]
		for i, x := range ranks {
			b, rank := x>>6, x&63
			sums := uint64(prefix[b])
			pos := locateBit(^removed[b], rank, sums)
			// 目标所在字节及其后各字节的可选数都至少为一，逐字节减一不会借位。
			prefix[b] = int(sums - (prefixOnes << (pos & 56)))
			removed[b] |= 1 << (pos & 63)
			positions[i] = b*64 + pos
		}
		return
	}
	for i, x := range ranks {
		b, rank := x>>6, x&63
		pos := selectBit(^removed[b], rank)
		removed[b] |= 1 << pos
		positions[i] = b*64 + pos
	}
}

// bytePositions 记录每个字节从低到高的置位下标。
var bytePositions = func() (table [256][8]uint8) {
	for i := range table {
		v := i
		for j := 0; v != 0; j++ {
			table[i][j] = uint8(bits.TrailingZeros(uint(v)))
			v &= v - 1
		}
	}
	return table
}()

// selectBit 在非零掩码中选出从低位数起第 rank 个 1，排名从零开始且小于置位数。
func selectBit(mask uint64, rank int) int {
	// 两位、四位、八位分组计数。乘法让每个字节保存本字节及其左侧低位字节的置位总数。
	x := mask - ((mask >> 1) & 0x5555555555555555)
	x = (x & 0x3333333333333333) + ((x >> 2) & 0x3333333333333333)
	sums := ((x + (x >> 4)) & 0x0f0f0f0f0f0f0f0f) * prefixOnes
	return locateBit(mask, rank, sums)
}

// prefixOnes 用每个字节的最低位代表一项。
const prefixOnes = 0x0101010101010101

// locateBit 按从低到高的八个字节的累计置位数定位目标字节和字节内排名。
func locateBit(mask uint64, rank int, sums uint64) int {
	const high = prefixOnes << 7
	// 各前缀和至多 64，置高位再减不会跨字节借位。第一个保留高位的字节包含目标。
	candidates := ((sums | high) - uint64(rank+1)*prefixOnes) & high
	shift := bits.TrailingZeros64(candidates) & 56
	before := byte((sums << 8) >> shift)
	return shift + int(bytePositions[byte(mask>>shift)][rank-int(before)])
}
