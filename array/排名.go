package array

import "math/bits"

// binaryIndex 按每 64 项一个块，用树状数组保存各区间的删除数。最后一块永远不能被越过。
type binaryIndex struct {
	lost []int
	step int
}

// build 为至少两个块建立索引。各层的块数按二次幂递减。
func (t *binaryIndex) build(blocks int) {
	if cap(t.lost) < blocks-1 {
		t.lost = make([]int, blocks-1)
	} else {
		t.lost = t.lost[:blocks-1]
		clear(t.lost)
	}
	t.step = 1 << (bits.Len(uint(blocks-1)) - 1)
}

// take 逐层按抽取顺序更新排名，最后在每个块内取出原下标。
func (t *binaryIndex) take(removed []uint64, ranks, positions []int) {
	positions = positions[:len(ranks)]
	clear(positions)
	for width := t.step; width > 0; width >>= 1 {
		for i, rank := range ranks {
			b := positions[i]
			next := b + width
			if next > len(t.lost) {
				continue
			}
			live := width*64 - t.lost[next-1]
			skip := 0
			if rank >= live {
				skip = 1
			}
			t.lost[next-1] += 1 - skip
			positions[i] = b + skip*width
			ranks[i] = rank - skip*live
		}
	}
	for i, rank := range ranks {
		b := positions[i]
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
