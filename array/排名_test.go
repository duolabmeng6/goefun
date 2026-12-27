package array

import (
	"math/bits"
	"math/rand"
	"slices"
	"testing"
)

// Test块内排名属性 按照逐个清除最低位的模型核对每一个有效排名，覆盖跨字节进位与最高位。
func Test块内排名属性(t *testing.T) {
	check := func(mask uint64) {
		v := mask
		for rank := 0; v != 0; rank++ {
			if got, want := selectBit(mask, rank), bits.TrailingZeros64(v); got != want {
				t.Fatalf("掩码 %016x 排名 %d 获得 %d，期望 %d", mask, rank, got, want)
			}
			v &= v - 1
		}
	}
	for mask := uint64(1); mask <= 65535; mask++ {
		for shift := 0; shift < 64; shift += 16 {
			check(mask << shift)
		}
	}
	check(^uint64(0))
	rng := rand.New(rand.NewSource(1234))
	for i := 0; i < 8192; i++ {
		check(rng.Uint64())
	}
}

// Test移除排名属性 同一批次分别用平台索引和纯 Go 树状数组，逐批核对下标、掩码和重复移除。
// 连续选择首项和末项使若干子区间完全变空，可以检查相等的起点与不足整块的边界。
func Test移除排名属性(t *testing.T) {
	rng := rand.New(rand.NewSource(2530))
	for _, n := range []int{65, 127, 128, 129, 511, 512, 513, 4095, 4096, 4097, 32767, 32768, 32769, 131072, 262145} {
		for mode := 0; mode < 3; mode++ {
			var actual rankIndex
			var reference binaryIndex
			blocks := (n + 63) / 64
			actual.build(blocks)
			reference.build(blocks)
			removed := make([]uint64, blocks)
			model := make([]uint64, blocks)
			seen := make([]bool, n)
			var ranks, other, got, want [64]int
			for i := 0; i < n; {
				size := min(n-i, 1+rng.Intn(len(ranks)))
				for j := range ranks[:size] {
					switch mode {
					case 0:
						ranks[j] = 0
					case 1:
						ranks[j] = n - i - j - 1
					case 2:
						ranks[j] = rng.Intn(n - i - j)
					}
				}
				other = ranks
				actual.take(removed, ranks[:size], got[:size])
				reference.take(model, other[:size], want[:size])
				if !slices.Equal(got[:size], want[:size]) || !slices.Equal(removed, model) {
					t.Fatalf("总数 %d 模式 %d 第 %d 项起，平台与纯 Go 结果不同", n, mode, i)
				}
				for j, pos := range got[:size] {
					if pos < 0 || pos >= n || seen[pos] || (mode == 0 && pos != i+j) || (mode == 1 && pos != n-i-j-1) {
						t.Fatalf("总数 %d 模式 %d 第 %d 项下标 %d", n, mode, i+j, pos)
					}
					seen[pos] = true
				}
				i += size
			}
		}
	}
}

// Test移除工作区复用 交替缩小、放大树的深度与宽度。把复用后的每次移除与全新索引对照。
func Test移除工作区复用(t *testing.T) {
	var w removalState
	rng := rand.New(rand.NewSource(3783))
	for _, blocks := range []int{2, 3, 8, 9, 65, 513, 4097, 2, 64, 7, 513, 4096, 4097, maxRemovalBlocks, 3, 8, 65, maxRemovalBlocks - 1} {
		w.reset(blocks)
		if len(w.removed) != blocks {
			t.Fatalf("期望 %d 个掩码，实际 %d", blocks, len(w.removed))
		}
		for i, mask := range w.removed {
			if mask != 0 {
				t.Fatalf("%d 块，第 %d 个掩码未清空", blocks, i)
			}
		}
		var ref binaryIndex
		ref.build(blocks)
		model := make([]uint64, blocks)
		var ranks, other, got, want [64]int
		remain := 64*blocks - 7
		for step := 0; step < 120 && remain > 0; step++ {
			n := min(remain, 1+rng.Intn(len(ranks)))
			for i := range n {
				ranks[i] = rng.Intn(remain)
				remain--
			}
			other = ranks
			w.tree.take(w.removed, ranks[:n], got[:n])
			ref.take(model, other[:n], want[:n])
			if !slices.Equal(got[:n], want[:n]) {
				t.Fatalf("%d 块，第 %d 批的排名不同", blocks, step)
			}
		}
		if !slices.Equal(w.removed, model) {
			t.Fatalf("%d 块，最终掩码不符", blocks)
		}
		// 污染全部位置，下一次缩短再变长时也必须清零。
		for i := range w.removed {
			w.removed[i] = ^uint64(0)
		}
	}
}

// Test分层排名与逐项删除 对照逐个删除后的剩余下标，同时核对每个树节点累计的删除数。
func Test分层排名与逐项删除(t *testing.T) {
	rng := rand.New(rand.NewSource(78123))
	for _, n := range []int{65, 66, 127, 128, 129, 191, 192, 193, 255, 256, 257, 511, 512, 513, 1023, 1024, 1025, 4095, 4096, 4097, 6001} {
		blocks := (n + 63) / 64
		for mode := range 4 {
			alive := make([]int, n)
			for i := range alive {
				alive[i] = i
			}
			var index binaryIndex
			index.build(blocks)
			removed := make([]uint64, blocks)
			var batch, got, want [64]int
			for len(alive) > 0 {
				size := min(len(alive), 1+rng.Intn(len(batch)))
				for i := range size {
					k := rng.Intn(len(alive))
					switch mode {
					case 0:
						k = 0
					case 1:
						k = len(alive) - 1
					case 2:
						k = len(alive) / 2
					}
					batch[i] = k
					want[i] = alive[k]
					alive = slices.Delete(alive, k, k+1)
				}
				index.take(removed, batch[:size], got[:size])
				if !slices.Equal(got[:size], want[:size]) {
					t.Fatalf("长度 %d，模式 %d，剩余 %d，得到 %v，期望 %v", n, mode, len(alive), got[:size], want[:size])
				}
				for i, lost := range index.lost {
					end := i + 1
					count := 0
					for _, word := range removed[end&(end-1) : end] {
						count += bits.OnesCount64(word)
					}
					if count != lost {
						t.Fatalf("长度 %d，节点 %d 的删除数 %d，期望 %d", n, end, lost, count)
					}
				}
			}
		}
	}
}
