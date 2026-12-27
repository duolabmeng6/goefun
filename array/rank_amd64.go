//go:build amd64 && !purego && !asan && !msan

package array

import "math/bits"

var useVectorRanks = vectorRanksAvailable()

// rankStarts 保存子区间在本节点内的起始排名。等值的相邻起点允许空区间。
// 通常是八个 int32，底部至多两层可在同一空间内保存十六个 int16。
type rankStarts [8]int32

// rankIndex 从叶向根记录各层，排名较大或缺少指令集时使用纯 Go 排名索引。
type rankIndex struct {
	rankTree
	layers [8][]rankStarts
	depth  int
	narrow int
}

// narrowLevels 只在能减少一层时使用十六路节点，始终为根节点保留八个子区间。
// 每层八路使用块号中的三位，十六路可再用一位。余数至多为二。
func narrowLevels(blocks int) int {
	n := bits.Len(uint(blocks - 1))
	extra := n % 3
	if extra >= n/3 {
		return 0
	}
	return extra
}

// build 为至少两个块建立索引。最多覆盖 64 × 2²⁴ 项，全部起点和排名均在 int32 范围内。
func (t *rankIndex) build(blocks, draws int) {
	// 第一层从整块存储的开头开始。先保存容量，再丢弃旧层，避免较浅的树引用过期节点。
	nodes := t.layers[0]
	t.layers = [8][]rankStarts{}
	t.depth = 0
	t.narrow = 0
	if !useVectorRanks || blocks > 1<<24 {
		t.rankTree.build(blocks, draws)
		return
	}
	// 每层向右补齐。虚拟位置只出现在所有真实位置之后，合法排名永远选不到它。
	t.narrow = narrowLevels(blocks)
	var sizes [8]int
	total := 0
	for blocks > 1 {
		if t.depth < t.narrow {
			blocks = (blocks + 15) / 16
		} else {
			blocks = (blocks + 7) / 8
		}
		sizes[t.depth] = blocks
		t.depth++
		total += blocks
	}
	if cap(nodes) < total {
		nodes = make([]rankStarts, total)
	} else {
		nodes = nodes[:total]
	}
	width := 64
	for i, count := range sizes[:t.depth] {
		var starts rankStarts
		if i < t.narrow {
			// amd64 为小端。每个 int32 的低半部存偶数项，高半部存奇数项。
			// 第二层的末起点至多为 15 × 16 × 64，局部排名小于 16 × 16 × 64。
			for j := range starts {
				starts[j] = int32(j*2*width) | int32((j*2+1)*width)<<16
			}
			width *= 16
		} else {
			for j := range starts {
				starts[j] = int32(j * width)
			}
			width *= 8
		}
		level := nodes[:count]
		for j := range level {
			level[j] = starts
		}
		t.layers[i] = level
		nodes = nodes[count:]
	}
}

// take 对非空的一批排名，从根向下逐层选择子区间。同一层内必须保持抽取顺序。
func (t *rankIndex) take(removed []uint64, ranks, positions []int) {
	if t.depth == 0 {
		t.rankTree.take(removed, ranks, positions)
		return
	}
	for i := t.depth - 1; i >= t.narrow; i-- {
		chooseRanks(t.layers[i], ranks, positions)
	}
	for i := t.narrow - 1; i >= 0; i-- {
		chooseNarrow(t.layers[i], ranks, positions)
	}
	depositRanks(removed, ranks, positions)
}

// vectorRanksAvailable 检查处理器和操作系统是否同时支持所用的向量与位操作。
func vectorRanksAvailable() bool

// chooseRanks 在一层内扣减各节点的后续起点，把排名变为子区间内的排名。根层初始化 positions。
// ranks 与 positions 等长且非空，每个排名小于对应节点的剩余项数。
//
//go:noescape
func chooseRanks(nodes []rankStarts, ranks, positions []int)

// chooseNarrow 在十六路节点内定位并扣减后续起点。父层已为每个排名写入有效的节点编号。
// 排名和起点均为非负的有符号 16 位整数，两个批次切片等长且非空。
//
//go:noescape
func chooseNarrow(nodes []rankStarts, ranks, positions []int)

// depositRanks 将每个块内的合法排名映射回原始下标，同时标记已删除位置。
//
//go:noescape
func depositRanks(removed []uint64, ranks, positions []int)
