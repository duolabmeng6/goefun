//go:build amd64 && !purego && !asan && !msan

package array

var useVectorRanks = vectorRanksAvailable()

// rankStarts 保存八个孩子在本节点内的首个排名。空孩子与下一个孩子的起点相同。
type rankStarts [8]int32

// rankIndex 从叶向根记录各层，排名较大或缺少指令集时回退到树状数组。
type rankIndex struct {
	binaryIndex
	layers [8][]rankStarts
	depth  int
}

// build 为至少两个块建立索引。八层最多覆盖 64 × 8⁸ 项，全部起点和排名都能用有符号 32 位整数表示。
func (t *rankIndex) build(blocks int) {
	// 第一层从整块存储的开头开始。先保存容量，再丢弃旧层，避免较浅的树引用过期节点。
	nodes := t.layers[0]
	t.layers = [8][]rankStarts{}
	t.depth = 0
	if !useVectorRanks || blocks > 1<<24 {
		t.binaryIndex.build(blocks)
		return
	}
	// 每层向右补齐。虚拟位置只出现在所有真实位置之后，合法排名永远选不到它。
	total := 0
	for n := blocks; n > 1; {
		n = (n + 7) / 8
		total += n
	}
	if cap(nodes) < total {
		nodes = make([]rankStarts, total)
	} else {
		nodes = nodes[:total]
	}
	for width := 64; blocks > 1; width *= 8 {
		blocks = (blocks + 7) / 8
		var starts rankStarts
		for j := range starts {
			starts[j] = int32(j * width)
		}
		level := nodes[:blocks]
		for i := range level {
			level[i] = starts
		}
		t.layers[t.depth] = level
		t.depth++
		nodes = nodes[blocks:]
	}
}

// take 对非空的一批排名，从根向下逐层选择子区间。同一层内必须保持抽取顺序。
func (t *rankIndex) take(removed []uint64, ranks, positions []int) {
	if t.depth == 0 {
		t.binaryIndex.take(removed, ranks, positions)
		return
	}
	for i := t.depth - 1; i >= 0; i-- {
		chooseRanks(t.layers[i], ranks, positions)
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

// depositRanks 将每个块内的合法排名映射回原始下标，同时标记已删除位置。
//
//go:noescape
func depositRanks(removed []uint64, ranks, positions []int)
