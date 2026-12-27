package array

import "math/bits"

// rankTree 每 64 项作为一个块，按区间保存累计删除数。64 位平台至多把底部十二层两两合并。
type rankTree struct {
	lost   []int
	step   int
	packed int
}

// build 为至少两个块建立索引。合并后的节点最多覆盖 64 × 4⁶ 项，三个分界均可用 19 位表示。
func (t *rankTree) build(blocks int) {
	depth := bits.Len(uint(blocks - 1))
	pairs := 0
	if bits.UintSize == 64 {
		pairs = min(depth/2, 6)
	}
	t.reset(blocks, pairs)
}

// reset 从根向叶存放各层。上层用每节点一个计数的树状数组，下层每节点用一个机器字保存三个前缀。
// pairs 是从叶子开始合并的层对数，32 位平台必须为零。传零也能独立核对二分和四分的结果。
func (t *rankTree) reset(blocks, pairs int) {
	t.step = 1 << (bits.Len(uint(blocks-1)) - 1)
	t.packed = pairs
	n := 0
	for range pairs {
		blocks = (blocks + 3) / 4
		n += blocks
	}
	n += blocks - 1
	if cap(t.lost) < n {
		t.lost = make([]int, n)
	} else {
		t.lost = t.lost[:n]
		clear(t.lost)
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
	const ones = 0x0101010101010101
	const high = ones << 7
	x := mask - ((mask >> 1) & 0x5555555555555555)
	x = (x & 0x3333333333333333) + ((x >> 2) & 0x3333333333333333)
	sums := ((x + (x >> 4)) & 0x0f0f0f0f0f0f0f0f) * ones
	// 各前缀和至多 64，置高位再减不会跨字节借位。第一个保留高位的字节包含目标。
	candidates := ((sums | high) - uint64(rank+1)*ones) & high
	shift := bits.TrailingZeros64(candidates) & 56
	before := byte((sums << 8) >> shift)
	return shift + int(bytePositions[byte(mask>>shift)][rank-int(before)])
}
