package array

import (
	"math/bits"
	"math/rand"
	"slices"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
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
	for _, n := range []int{65, 127, 128, 129, 511, 512, 513, 4095, 4096, 4097, 8191, 8192, 8193, 32767, 32768, 32769, 65535, 65536, 65537, 131071, 131072, 131073, 262145} {
		for mode := 0; mode < 3; mode++ {
			var actual rankIndex
			var reference rankTree
			blocks := (n + 63) / 64
			actual.build(blocks, n)
			reference.reset(blocks, 0, false)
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
	for _, blocks := range []int{2, 3, 8, 9, 65, 128, 129, 512, 513, 1024, 1025, 2048, 2049, 4097, 2, 64, 7, 513, 4096, 4097, maxRemovalBlocks, 3, 8, 65, maxRemovalBlocks - 1} {
		w.reset(blocks, blocks*64-7)
		testcheck.Requiref(t, len(w.removed) == blocks, "期望 %d 个掩码，实际 %d", blocks, len(w.removed))
		for i, mask := range w.removed {
			if mask != 0 {
				t.Fatalf("%d 块，第 %d 个掩码未清空", blocks, i)
			}
		}
		var ref rankTree
		ref.reset(blocks, 0, false)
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
		testcheck.Requiref(t, slices.Equal(w.removed, model), "%d 块，最终掩码不符", blocks)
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
			var index rankTree
			index.build(blocks, n)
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
				checkRankCounts(t, &index, removed)
			}
		}
	}
}

// checkRankCounts 根据每块的实际掩码独立计算各层的前缀。最后一组不满时，补位的删除数恒为零。
func checkRankCounts(t *testing.T, tree *rankTree, removed []uint64) {
	t.Helper()
	if len(tree.lost) > len(removed)-1 {
		t.Fatalf("%d 块的索引占用 %d 个整数", len(removed), len(tree.lost))
	}
	count := func(start, end int) int {
		n := 0
		for _, mask := range removed[start:min(end, len(removed))] {
			n += bits.OnesCount64(mask)
		}
		return n
	}
	group := 1 << (2 * tree.packed)
	at := 0
	for end := 1; end*group < len(removed); end++ {
		n := count((end&(end-1))*group, end*group)
		if tree.lost[at] != n {
			t.Fatalf("二分节点 %d 的删除数 %d，期望 %d", end, tree.lost[at], n)
		}
		at++
	}
	for ; group > 1; group /= 4 {
		for i := 0; i < len(removed); i += group {
			var want uint64
			for k := 1; k < 4; k++ {
				want = want<<20 | uint64(count(i, i+k*group/4))
			}
			if got := uint64(tree.lost[at]); got != want {
				t.Fatalf("每组 %d 块，从块 %d 开始的三个分界为 %#x，期望 %#x", group, i, got, want)
			}
			at++
		}
	}
	if at != len(tree.lost) {
		t.Fatalf("使用了 %d 个整数，分配了 %d 个", at, len(tree.lost))
	}
}

// Test四分排名边界 在六层的上下界改变树高，核对相邻子区间被抽空、最后一个块不满和工作区复用。
func Test四分排名边界(t *testing.T) {
	rng := rand.New(rand.NewSource(61))
	var tree, reference rankTree
	for _, blocks := range []int{2, 3, 4, 5, 15, 16, 17, 64, 65, 255, 256, 257, 1024, 1025, 4095, 4096, 4097, 8193, 3, 512, 2049} {
		tree.build(blocks, blocks*64-29)
		reference.reset(blocks, 0, false)
		removed, model := make([]uint64, blocks), make([]uint64, blocks)
		checkRankCounts(t, &tree, removed)
		var ranks, other, got, want [64]int
		remain := blocks*64 - 29
		for round := 0; round < 196 && remain > 0; round++ {
			size := min(remain, 1+rng.Intn(len(ranks)))
			for j := range size {
				switch round % 4 {
				case 0:
					ranks[j] = 0
				case 1:
					ranks[j] = remain - 1
				case 2:
					ranks[j] = remain / 2
				default:
					ranks[j] = rng.Intn(remain)
				}
				remain--
			}
			other = ranks
			tree.take(removed, ranks[:size], got[:size])
			reference.take(model, other[:size], want[:size])
			if !slices.Equal(got[:size], want[:size]) {
				t.Fatalf("%d 块第 %d 轮的下标不符", blocks, round)
			}
			if round%64 == 0 {
				checkRankCounts(t, &tree, removed)
			}
		}
		checkRankCounts(t, &tree, removed)
		testcheck.Requiref(t, slices.Equal(removed, model), "%d 块的删除掩码不同", blocks)
	}
}

// Fuzz平台排名 对照纯二分索引。覆盖更换底层节点布局的数组长度，批内混合首项、末项和任意排名。
func Fuzz平台排名(f *testing.F) {
	for _, n := range []uint32{65, 64 * 382, 64 * 383, 64*512 - 17, 64*513 - 17, 4096, 4097, 8192, 8193, 32768, 32769, 65536, 65537, 131072, 131073, 262145, 524289} {
		f.Add(n, int64(5713))
	}
	f.Fuzz(func(t *testing.T, size uint32, seed int64) {
		n := max(65, int(size%((1<<19)+2)))
		blocks := (n + 63) / 64
		var index rankIndex
		var ref rankTree
		index.build(blocks, n)
		ref.reset(blocks, 0, false)
		actual, model := make([]uint64, blocks), make([]uint64, blocks)
		rng := rand.New(rand.NewSource(seed))
		var ranks, other, got, want [64]int
		remain := n
		for step := 0; step < 6 && remain > 0; step++ {
			count := min(remain, 1+rng.Intn(len(ranks)))
			for i := range count {
				switch rng.Intn(6) {
				case 0:
					ranks[i] = 0
				case 1:
					ranks[i] = remain - 1
				default:
					ranks[i] = rng.Intn(remain)
				}
				remain--
			}
			other = ranks
			index.take(actual, ranks[:count], got[:count])
			ref.take(model, other[:count], want[:count])
			if !slices.Equal(got[:count], want[:count]) || !slices.Equal(actual, model) {
				t.Fatalf("长度 %d，第 %d 批的原下标或移除掩码与二分索引不符", n, step)
			}
		}
	})
}

// checkBytePrefixes 独立按掩码逐字节计数，最后不足 64 项时也包含与原算法相同的补位。
func checkBytePrefixes(t *testing.T, tree *rankTree, removed []uint64) {
	t.Helper()
	if !tree.cached {
		return
	}
	prefix := tree.lost[len(tree.lost) : len(tree.lost)+len(removed)]
	for i, p := range prefix {
		var want uint64
		for j := range 8 {
			mask := uint64(1)<<(8*j+8) - 1
			n := bits.OnesCount64(^removed[i] & mask)
			want |= uint64(n) << (8 * j)
		}
		if uint64(p) != want {
			t.Fatalf("第 %d 块，掩码 %016x，前缀 %016x，期望 %016x", i, removed[i], p, want)
		}
	}
}

// Test块内前缀复用 在同一工作区来回切换直接计算和缓存。新建索引及复用索引都应清空旧数据。
func Test块内前缀复用(t *testing.T) {
	var pooled, large rankTree
	for _, blocks := range []int{2, 5, 64, 127, 128, 129, 370, 380, 381, 382, 383, 384, 385, 511, 512, 513, 1024, 4097, 19, 512, 70, 513, 3} {
		tree := &pooled
		if blocks > maxRemovalBlocks {
			tree = &large
		}
		for _, draws := range []int{blocks*64 - 17, blocks*16 - 1, blocks * 16, 65} {
			n := blocks*64 - 17
			rng := rand.New(rand.NewSource(int64(blocks + draws)))
			tree.build(blocks, draws)
			cached := bits.UintSize == 64 && draws >= 16*blocks && (blocks > maxRemovalBlocks || blocks+len(tree.lost) < maxRemovalBlocks)
			if tree.cached != cached || cached && cap(tree.lost) < len(tree.lost)+blocks {
				t.Fatalf("%d 块、%d 次，预期缓存 %t，实际 %t", blocks, draws, cached, tree.cached)
			}
			if blocks <= maxRemovalBlocks && cap(tree.lost) >= maxRemovalBlocks {
				t.Fatalf("%d 块的可复用索引容量过大 %d", blocks, cap(tree.lost))
			}
			ref := rankTree{}
			ref.reset(blocks, 0, false)
			a, b := make([]uint64, blocks), make([]uint64, blocks)
			checkBytePrefixes(t, tree, a)
			var ranks, other, got, want [64]int
			for i := 0; i < min(draws, 1024); {
				step := min(draws-i, 1+rng.Intn(len(ranks)))
				for j := range step {
					ranks[j] = rng.Intn(n - i)
					if i < 64 {
						ranks[j] = 0
					} else if i < 128 {
						ranks[j] = n - i - 1
					}
					i++
				}
				other = ranks
				tree.take(a, ranks[:step], got[:step])
				ref.take(b, other[:step], want[:step])
				if !slices.Equal(got[:step], want[:step]) || !slices.Equal(a, b) {
					t.Fatalf("%d 块、抽取 %d 项后与二分对照不符", blocks, i)
				}
				checkBytePrefixes(t, tree, a)
			}
		}
	}
}

// Test排名批次边界 逐个检查 1 到 64 项的批次，包含奇数长度和完整批次。
// 将两端各留一格，检查就地更新的排名和输出位置均未越过切片边界。
func Test排名批次边界(t *testing.T) {
	rng := rand.New(rand.NewSource(801779))
	for _, n := range []int{65, 513, 4097, 8193, 32769, 65536, 100003, 131072, 131073, 262144} {
		blocks := (n + 63) / 64
		var work removalState
		var ref rankTree
		masks := make([]uint64, blocks)
		remaining := 0
		for k := 1; k <= 64; k++ {
			if remaining < k {
				work.reset(blocks, n)
				ref.reset(blocks, 0, false)
				clear(masks)
				remaining = n
			}
			var ranks, positions [66]int
			ranks[0], ranks[k+1] = -1, -1
			positions[0], positions[k+1] = -1, -1
			for i := range k {
				ranks[1+i] = rng.Intn(remaining - i)
			}
			var want [64]int
			other := ranks
			ref.take(masks, other[1:k+1], want[:k])
			work.tree.take(work.removed, ranks[1:k+1:k+1], positions[1:k+1:k+1])
			if ranks[0] != -1 || ranks[k+1] != -1 || positions[0] != -1 || positions[k+1] != -1 {
				t.Fatalf("总数 %d、批量 %d，写入了切片外的位置", n, k)
			}
			if !slices.Equal(want[:k], positions[1:k+1]) || !slices.Equal(masks, work.removed) {
				t.Fatalf("总数 %d、批量 %d，位置或掩码与二分索引不符", n, k)
			}
			remaining -= k
		}
	}
}
