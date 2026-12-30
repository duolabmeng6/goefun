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
func (a *StrArray) Rands(size int) []string { return a.readSample(size, nil) }

// RandsInto 随机读取不同位置的元素并依次写入 dst，返回写入数量。原数组不变。
//
// 最多取 len(dst) 项，未写入的位置保留原值。dst 不能与原数组重叠。
// 连续抽样时可复用同一个切片。需要保留每一批的结果时，请用 [StrArray.Rands]。
func (a *StrArray) RandsInto(dst []string) int { return len(a.readSample(len(dst), dst)) }

// sampleOutput 将复用的切片截到实际大小。原方法传入 nil 时，返回独立且非 nil 的切片。
func sampleOutput(dst []string, size int) []string {
	if dst == nil {
		return make([]string, size)
	}
	return dst[:size]
}

// singleSample 保留单项返回的定长分配，也支持复用首个位置。
func singleSample(dst []string, v string) []string {
	if dst == nil {
		return []string{v}
	}
	dst[0] = v
	return dst[:1]
}

// readSample 在同一次读锁内确定数量和读取位置。密集抽样在完成下标交换后才申请结果切片。
func (a *StrArray) readSample(size int, dst []string) []string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	src := a.Array
	n := len(src)
	size = min(n, max(0, size))
	switch {
	case size == 0:
		return []string{}
	case size == 1:
		return singleSample(dst, src[random.E取随机数(0, n-1)])
	case n <= 256 && size > 4:
		// 取四项以内时，反查至多比较六次，省去整张下标表。
		var idx [256]uint8
		return permutedSample(src, idx[:n], size, dst)
	case size <= len(prng.Ranks{}):
		return tinySample(src, sampleOutput(dst, size))
	default:
		return indexedSample(src, size, dst)
	}
}

// tinySample 反向追溯一批以内的交换。位图只排除未出现过的下标，碰撞时仍逐个核对。
func tinySample(src, out []string) []string {
	var ranks prng.Ranks
	var seen [8]uint64
	swapped := ranks.Batch(len(src), len(out))
	for i, v := range swapped {
		j := i + v
		swapped[i] = j
		word := &seen[(j>>6)&7]
		bit := uint64(1) << (j & 63)
		if *word&bit == 0 {
			*word |= bit
		} else {
			// 第 k 轮左侧的位置已不再参与抽取。若选中右侧，回到交换前的左侧。
			for k := i - 1; k >= 0; k-- {
				if j == swapped[k] {
					j = k
				}
			}
		}
		out[i] = src[j]
	}
	return out
}

// sampleIndexes 只缓存数字下标，不保存调用方的字符串或结果切片。
var sampleIndexes sync.Pool

// maxSampleIndexes 将池中每张下标表的容量限制在 1 MiB 以内。
const maxSampleIndexes = 1 << 18

// indexedSample 密集读取时清空整张表，稀疏时只清空桶头，桶后另存每次交换的位置和旧桶头。
func indexedSample(src []string, size int, dst []string) []string {
	n := len(src)
	count, reset, buckets := n, n, 0
	if size <= n/128 || (n > maxSampleIndexes && size <= n/32) {
		// 桶数是不小于两倍样本数的最小二次幂。总单元数小于 6*size，不超过原长度。
		buckets = 2 << bits.Len(uint(size-1))
		count, reset = buckets+2*size, buckets
	}
	if uint64(n) > 1<<32 {
		return drawIndexes(src, make([]int, count), size, buckets, dst)
	}
	if count > maxSampleIndexes {
		return drawIndexes(src, make([]uint32, count), size, buckets, dst)
	}
	work, _ := sampleIndexes.Get().(*[]uint32)
	if work == nil || cap(*work) < count {
		buf := make([]uint32, count)
		work = &buf
	} else {
		clear((*work)[:reset])
	}
	out := drawIndexes(src, (*work)[:count], size, buckets, dst)
	sampleIndexes.Put(work)
	return out
}

// drawIndexes 根据桶数选择稀疏表或完整下标表。两种算法执行相同的部分洗牌。
func drawIndexes[T uint32 | int](src []string, idx []T, size, buckets int, dst []string) []string {
	if buckets == 0 {
		return permutedSample(src, idx, size, dst)
	}
	return sampleWithIndex(src, idx, size, buckets, dst)
}

// permutedSample 用清零的下标表执行部分洗牌。尚未选出的位置 p 存放原下标与 p 的异或，零表示原位。
// 已选出的位置不再参与后面的交换，直接存放最终下标。T 须能容纳原数组的最大下标。
func permutedSample[T uint8 | uint32 | int](src []string, idx []T, size int, dst []string) []string {
	var ranks prng.Ranks
	for first := 0; first < size; {
		batch := ranks.Batch(len(src)-first, size-first)
		for k, v := range batch {
			i := first + k
			j := i + v
			pick := idx[j] ^ T(j)
			idx[j] = idx[i] ^ T(i^j)
			// i 和 j 可能相同，最后写入本次选中的下标。
			idx[i] = pick
		}
		first += len(batch)
	}
	out := sampleOutput(dst, size)
	for i, v := range idx[:size] {
		out[i] = src[v]
	}
	return out
}

// sampleWithIndex 在稀疏表上反查选中位置的原下标。桶数须为二次幂，桶头须清零。
// T 须能容纳原数组的最大下标，桶头之后还要有 2*size 个单元。
func sampleWithIndex[T uint32 | int](src []string, idx []T, size, buckets int, dst []string) []string {
	// 第 i 次交换把当时位置 i 的值移至 j，只记录 i < j 的情况。
	// head 和 prev 以 i+1 表示第 i 步，零为链尾。swapped[i] 保存完整的 j。
	head := idx[:buckets]
	prev := idx[buckets : buckets+size]
	swapped := idx[buckets+size:]
	var ranks prng.Ranks
	out := sampleOutput(dst, size)
	for i := range out {
		j := i + ranks.Next(i, len(src), size)
		v := j
		// 同桶冲突时查旧桶头，位置命中时回到交换前的左端，接下来只可能命中更早的一步。
		for at := head[v&(buckets-1)]; at != 0; {
			step := int(at) - 1
			if int(swapped[step]) == v {
				v = step
				at = head[v&(buckets-1)]
			} else {
				at = prev[step]
			}
		}
		out[i] = src[v]
		if j != i {
			off := j & (buckets - 1)
			prev[i] = head[off]
			swapped[i] = T(j)
			head[off] = T(i + 1)
		}
	}
	return out
}

// Shuffle 原地打乱数组元素，返回原数组。
func (a *StrArray) Shuffle() *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	prng.Shuffle(a.Array)
	return a
}

// PopRand 随机移除并返回一个元素，空数组返回空串。
func (a *StrArray) PopRand() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.Array) == 0 {
		return ""
	}
	return a.popOne()
}

// popOne 从非空数组随机移除一项。调用方持有写锁，左移后保留共享切片原有的尾值。
func (a *StrArray) popOne() string {
	src := a.Array
	i := random.E取随机数(0, len(src)-1)
	value := src[i]
	copy(src[i:], src[i+1:])
	a.Array = a.Array[:len(src)-1]
	return value
}

// PopRands 随机移除并返回指定数量的元素，保留剩余项的相对顺序。数量非正时返回空切片，超过长度时取出全部元素。
func (a *StrArray) PopRands(size int) []string { return a.popSample(size, nil) }

// PopRandsInto 随机移除最多 len(dst) 项并依次写入 dst，返回写入数量。剩余元素保持原有顺序。
//
// dst 不能与原数组重叠。若元素不足，未写入的位置保留原值。
// 连续抽样时可复用同一个切片。需要保留每一批的结果时，请用 [StrArray.PopRands]。
func (a *StrArray) PopRandsInto(dst []string) int { return len(a.popSample(len(dst), dst)) }

// popSample 在同一次写锁内确定数量、抽取和移除元素。
func (a *StrArray) popSample(size int, dst []string) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	size = min(max(0, size), len(a.Array))
	if size == 0 {
		return []string{}
	}
	if size == 1 {
		return singleSample(dst, a.popOne())
	}
	out := sampleOutput(dst, size)
	src := a.Array
	switch {
	case size > len(prng.Ranks{}) || len(src) >= 512 && size >= 4:
		// 分批定位，或在长数组中按段移动，避免反复复制后缀。
		removeSample(src, out)
	case size >= 8 && len(src) <= len(originalPositions) && 16*size >= len(src):
		// 此处 size 至多为一批。较密集时才值得初始化整张字节表。
		removeByIndex(src, out)
	default:
		var ranks prng.Ranks
		for i, index := range ranks.Batch(len(src), size) {
			out[i] = src[index]
			copy(src[index:], src[index+1:])
			src = src[:len(src)-1]
		}
	}
	a.Array = a.Array[:len(a.Array)-size]
	return out
}

// originalPositions 是只读的原始下标。每个下标占一个字节，最多表示 256 项。
var originalPositions = func() (table [256]byte) {
	for i := range table {
		table[i] = byte(i)
	}
	return table
}()

// removeByIndex 在至多 256 项中移除一批。先在下标表上逐次左移，再合并写回字符串。
// 每次移动都保留原尾值，因此连共享切片可见的尾部也与逐次移除相同。
func removeByIndex(src, out []string) {
	var ranks prng.Ranks
	var idx [len(originalPositions)]byte
	copy(idx[:], originalPositions[:len(src)])
	first := len(src) - 1
	for i, pos := range ranks.Batch(len(src), len(out)) {
		out[i] = src[idx[pos]]
		first = min(first, pos)
		copy(idx[pos:], idx[pos+1:len(src)-i])
	}
	// 左移后 idx[i] 始终不小于 i，正向写回不会覆盖后续要读的原成员。
	// 首次发生变化的位置之前以及原数组最后一项均无须写回。
	for i := first; i < len(src)-1; i++ {
		src[i] = src[idx[i]]
	}
}

// removalState 只保存整数掩码和排名索引，不能持有原数组或返回切片。
type removalState struct {
	removed []uint64
	tree    rankIndex
}

// 小型工作区的掩码和索引合计不超过 8 KiB。更大的工作区按次分配。
const maxRemovalBlocks = 512

var removalStates sync.Pool

// reset 按块数和本次移除量重建排名索引。至少要有两个块。复用旧容量时也要清除重新变长的区间。
func (w *removalState) reset(blocks, draws int) {
	if cap(w.removed) < blocks {
		w.removed = make([]uint64, blocks)
	} else {
		w.removed = w.removed[:blocks]
		clear(w.removed)
	}
	w.tree.build(blocks, draws)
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
		blocks := (len(src) + 63) / 64
		var local removalState
		work := &local
		var pooled *removalState
		if blocks <= maxRemovalBlocks {
			pooled, _ = removalStates.Get().(*removalState)
			if pooled == nil {
				pooled = new(removalState)
			}
			work = pooled
		}
		work.reset(blocks, len(out))
		removed := work.removed
		for i := 0; i < len(out); i += len(ranks) {
			batch := ranks.Batch(len(src)-i, len(out)-i)
			for j, rank := range batch {
				if rank == len(src)-i-j-1 {
					ends = append(ends, i+j)
				}
			}
			work.tree.take(removed, batch, positions[:len(batch)])
			dst := out[i : i+len(batch)]
			for j, pos := range positions[:len(batch)] {
				dst[j] = src[pos]
			}
		}
		if len(out) < len(src) {
			compactSample(src, removed)
		}
		if pooled != nil {
			removalStates.Put(pooled)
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
		fillStrings(src[start:stop], out[i])
		stop = start
	}
	// 最后一段取剩余数组末项。若全部抽空，最后一步必命中末项，此时 stop 为零。
	start := len(src) - len(out)
	if start < stop {
		fillStrings(src[start:stop], src[start-1])
	}
}
