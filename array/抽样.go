// Copyright 2018 gf Author(https://github.com/gogf/gf). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.
//
// 数组接口源自 GoFrame garray，抽样与按排名移除逻辑由 GoEfun 实现。

package array

import (
	"math/bits"

	"github.com/duolabmeng6/goefun/v2/internal/prng"
	"github.com/duolabmeng6/goefun/v2/random"
)

// Rand 随机读取一项，保留原元素。空数组返回空串。
func (a *StrArray) Rand() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if len(a.Array) == 0 {
		return ""
	}
	return a.Array[random.E取随机数(0, len(a.Array)-1)]
}

// Rands 随机读取不同位置的元素，最多取当前长度，原数组不变。数量非正时返回空切片。
func (a *StrArray) Rands(size int) []string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if size <= 0 {
		return []string{}
	}
	if size > len(a.Array) {
		size = len(a.Array)
	}
	if size == 1 {
		return []string{a.Array[random.E取随机数(0, len(a.Array)-1)]}
	}
	// 样本很少时只记录交换过的位置，抽取比例较高时直接复制洗牌更省时。
	if size <= len(a.Array)/32 {
		return sparseSample(a.Array, size)
	}
	n := make([]string, len(a.Array))
	copy(n, a.Array)
	var ranks prng.Ranks
	for i := 0; i < size; i++ {
		j := i + ranks.Next(i, len(n), size)
		n[i], n[j] = n[j], n[i]
	}
	return n[:size:size]
}

// sparseSample 按原来的部分洗牌顺序只记录被换过的位置。左侧已输出的成员不再被访问。
func sparseSample(src []string, size int) []string {
	swaps := make(map[int]string, size)
	at := func(i int) string {
		if v, ok := swaps[i]; ok {
			return v
		}
		return src[i]
	}
	out := make([]string, size)
	for i := range out {
		j := random.E取随机数(i, len(src)-1)
		out[i] = at(j)
		swaps[j] = at(i)
	}
	return out
}

// Shuffle 原地打乱数组元素，返回原数组。
func (a *StrArray) Shuffle() *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i := len(a.Array) - 1; i > 0; i-- {
		j := random.E取随机数(0, i)
		a.Array[i], a.Array[j] = a.Array[j], a.Array[i]
	}
	return a
}

// PopRand 随机移除并返回一个元素，空数组返回空串。
func (a *StrArray) PopRand() string {
	items := a.PopRands(1)
	if len(items) == 0 {
		return ""
	}
	return items[0]
}

// PopRands 随机移除并返回指定数量的元素，保留剩余项的相对顺序。数量非正时返回空切片，超过长度时取出全部元素。
func (a *StrArray) PopRands(size int) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if size <= 0 {
		return []string{}
	}
	if size > len(a.Array) {
		size = len(a.Array)
	}
	out := make([]string, size)
	// 很短的数组和单次抽取用直接移动。大数组抽取多项时统一整理剩余成员。
	if len(a.Array) >= 1024 && size >= 4 {
		removeSample(a.Array, out)
		a.Array = a.Array[:len(a.Array)-size]
		return out
	}
	for i := range out {
		index := random.E取随机数(0, len(a.Array)-1)
		out[i] = a.Array[index]
		a.Array = append(a.Array[:index], a.Array[index+1:]...)
	}
	return out
}

// sampleBlock 的 mask 对应单个块，lost 对应该块结尾的树状数组区间。
type sampleBlock struct {
	mask uint64
	lost int
}

// takeRanks 按抽取顺序移除一批成员，将 ranks 改为块内排名，把原下标写入 positions。
func takeRanks(blocks []sampleBlock, step int, ranks, positions []int) {
	positions = positions[:len(ranks)]
	for i := range positions {
		positions[i] = 0
	}
	for width := step; width > 0; width >>= 1 {
		for i, rank := range ranks {
			b := positions[i]
			next := b + width
			if next > len(blocks) {
				continue
			}
			node := &blocks[next-1]
			live := width*64 - node.lost
			skip := 0
			if rank >= live {
				skip = 1
			}
			node.lost += 1 - skip
			positions[i] = b + skip*width
			ranks[i] = rank - skip*live
		}
	}
	// 从可用位置中清掉 rank 个最低位，下一位就是原下标。
	for i, rank := range ranks {
		b := positions[i]
		avail := ^blocks[b].mask
		for ; rank > 0; rank-- {
			avail &= avail - 1
		}
		pos := bits.TrailingZeros64(avail)
		blocks[b].mask |= 1 << pos
		positions[i] = b*64 + pos
	}
}

// removeSample 按剩余位置抽取，分开记录已删下标和历次末项，最后只整理一次原数组。
func removeSample(src, out []string) {
	// 少量移除时只保留有序下标。批量移除再按 64 项一组建立索引。
	var ranks prng.Ranks
	var positions [len(ranks)]int
	var blocks []sampleBlock
	step := 0
	if len(out) > len(positions) {
		blocks = make([]sampleBlock, (len(src)+63)/64)
		step = 1 << (bits.Len(uint(len(blocks))) - 1)
	}
	ends := make([]int, 0, 16)
	for i := range out {
		last := len(src) - i - 1
		rank := ranks.Next(i, len(src), len(out))
		if rank == last {
			ends = append(ends, i)
		}
		if blocks == nil {
			// 每遇到一个已删除且不晚于目标的位置，原下标就要向后推一位。
			k := 0
			for k < i && positions[k] <= rank {
				rank++
				k++
			}
			copy(positions[k+1:i+1], positions[k:i])
			positions[k], out[i] = rank, src[rank]
			continue
		}
		j := i % len(positions)
		if j+1 == len(positions) || i+1 == len(out) {
			takeRanks(blocks, step, ranks[:j+1], positions[:])
			batch := out[i-j : i+1]
			for k := range batch {
				batch[k] = src[positions[k]]
			}
		}
	}

	if blocks == nil {
		// 只移动相邻删除位置之间保留的整段。
		read, write := 0, 0
		for _, pos := range positions[:len(out)] {
			write += copy(src[write:], src[read:pos])
			read = pos + 1
		}
		copy(src[write:], src[read:])
	} else if len(out) < len(src) {
		write := 0
		for i, value := range src {
			if blocks[i/64].mask&(1<<(i%64)) == 0 {
				src[write] = value
				write++
			}
		}
	}
	// NewStrArrayFrom 允许调用者持有原切片。逐次左移时旧尾项会保留，按相反顺序还原这些位置。
	for i := len(out) - 1; i >= 0; i-- {
		tail := len(src) - i - 1
		if n := len(ends); n > 0 && ends[n-1] == i {
			src[tail] = out[i]
			ends = ends[:n-1]
		} else {
			src[tail] = src[tail-1]
		}
	}
}
