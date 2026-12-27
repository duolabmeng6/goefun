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
	"sync"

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
	// 小样本按交换历史反查，无需为每次调用建立映射表。
	if size <= 8 {
		return tinySample(a.Array, size)
	}
	if size <= len(a.Array)/32 {
		return sparseSample(a.Array, size)
	}
	// 大批量时交换下标以减少字符串写入。小数组直接复制，超出 uint32 范围时也按原宽度处理。
	if len(a.Array) >= 256 && uint64(len(a.Array)) <= 1<<32 {
		return indexedSample(a.Array, size)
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

// tinySample 反向重放前几次交换，找到当前选中位置在原数组中的下标。只处理至多八项。
func tinySample(src []string, size int) []string {
	var swapped [8]int
	var ranks prng.Ranks
	out := make([]string, size)
	for i := range out {
		j := i + ranks.Next(i, len(src), size)
		swapped[i] = j
		// 第 k 轮左侧的位置已不再参与抽取。若选中右侧，回到交换前的左侧。
		for k := i - 1; k >= 0; k-- {
			if j == swapped[k] {
				j = k
			}
		}
		out[i] = src[j]
	}
	return out
}

// sampleIndexes 只缓存数字下标，不保存调用方的字符串或结果切片。
var sampleIndexes sync.Pool

// indexedSample 用原数组下标执行部分洗牌。只需更新尚未选出的右侧，左侧直接写入结果。
func indexedSample(src []string, size int) []string {
	work, _ := sampleIndexes.Get().(*[]uint32)
	if work == nil || cap(*work) < len(src) {
		buf := make([]uint32, len(src))
		work = &buf
	}
	idx := (*work)[:len(src)]
	for i := range idx {
		idx[i] = uint32(i)
	}
	out := make([]string, size)
	var ranks prng.Ranks
	for i := range out {
		j := i + ranks.Next(i, len(src), size)
		out[i] = src[idx[j]]
		idx[j] = idx[i]
	}
	// 不让一次超大输入留下超过 1 MiB 的空闲缓冲区。
	if cap(*work) <= 1<<18 {
		sampleIndexes.Put(work)
	}
	return out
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
	var ranks prng.Ranks
	for i := range out {
		j := i + ranks.Next(i, len(src), size)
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
	if size <= 0 || len(a.Array) == 0 {
		return []string{}
	}
	if size > len(a.Array) {
		size = len(a.Array)
	}
	out := make([]string, size)
	// 单次保留直接左移。小数组取少量时复用同一批排名。
	if size == 1 {
		index := random.E取随机数(0, len(a.Array)-1)
		out[0] = a.Array[index]
		a.Array = append(a.Array[:index], a.Array[index+1:]...)
		return out
	}
	if size > len(prng.Ranks{}) || (len(a.Array) >= 1024 && size >= 4) {
		removeSample(a.Array, out)
		a.Array = a.Array[:len(a.Array)-size]
		return out
	}
	var ranks prng.Ranks
	for i, index := range ranks.Batch(len(a.Array), size) {
		out[i] = a.Array[index]
		a.Array = append(a.Array[:index], a.Array[index+1:]...)
	}
	return out
}

// removeSample 按剩余位置抽取，每次抽中末项时记录抽取序号，最后统一整理原数组。
func removeSample(src, out []string) {
	var ranks prng.Ranks
	var positions [len(ranks)]int
	ends := make([]int, 0, 16)
	if len(out) <= len(ranks) {
		// 少量抽取只需记录有序下标。每遇到一个不晚于目标的已删位置，原下标就向后推一位。
		for i, rank := range ranks.Batch(len(src), len(out)) {
			if rank == len(src)-i-1 {
				ends = append(ends, i)
			}
			k := 0
			for k < i && positions[k] <= rank {
				rank++
				k++
			}
			copy(positions[k+1:i+1], positions[k:i])
			positions[k], out[i] = rank, src[rank]
		}
		read, write := 0, 0
		for _, pos := range positions[:len(out)] {
			write += copy(src[write:], src[read:pos])
			read = pos + 1
		}
		copy(src[write:], src[read:])
	} else {
		removed := make([]uint64, (len(src)+63)/64)
		var tree rankIndex
		tree.build(len(removed))
		for i := 0; i < len(out); i += len(ranks) {
			batch := ranks.Batch(len(src)-i, len(out)-i)
			for j, rank := range batch {
				if rank == len(src)-i-j-1 {
					ends = append(ends, i+j)
				}
			}
			tree.take(removed, batch, positions[:len(batch)])
			dst := out[i : i+len(batch)]
			for j, pos := range positions[:len(batch)] {
				dst[j] = src[pos]
			}
		}
		if len(out) < len(src) {
			compactSample(src, removed)
		}
	}
	restoreTail(src, out, ends)
}

// compactSample 顺序压紧剩余成员。写入位置不会超过当前读取位置，最后一块只处理真实元素。
func compactSample(src []string, removed []uint64) {
	write := 0
	for i, mask := range removed {
		start := 64 * i
		width := min(64, len(src)-start)
		if mask == 0 {
			write += copy(src[write:], src[start:start+width])
			continue
		}
		live := ^mask & ((uint64(1) << width) - 1)
		for ; live != 0; live &= live - 1 {
			src[write] = src[start+bits.TrailingZeros64(live)]
			write++
		}
	}
}

// restoreTail 还原调用者通过原切片能读到的尾部。连续未抽中末项时，逐次左移留下的尾值相同。
func restoreTail(src, out []string, ends []int) {
	stop := len(src)
	for _, i := range ends {
		start := len(src) - i - 1
		v := out[i]
		for j := start; j < stop; j++ {
			src[j] = v
		}
		stop = start
	}
	// 最后一段取剩余数组末项。若全部抽空，最后一步必命中末项，此时 stop 为零。
	start := len(src) - len(out)
	if start < stop {
		v := src[start-1]
		for j := start; j < stop; j++ {
			src[j] = v
		}
	}
}
