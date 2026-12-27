//go:build amd64 && !purego && !asan && !msan

package array

import (
	"math/bits"
	"testing"
)

// Test排名层宽 按块号位数检查每个层数切换点，不为最大长度实际分配数组。
func Test排名层宽(t *testing.T) {
	for n := 1; n <= 24; n++ {
		for _, blocks := range []int{1<<(n-1) + 1, 1 << n} {
			narrow := narrowLevels(blocks)
			if !(0 <= narrow && narrow <= 2) {
				t.Fatalf("%d 块使用 %d 层十六路节点", blocks, narrow)
			}
			size, count, levels := 64, blocks, 0
			for count > 1 {
				ways := 8
				if levels < narrow {
					ways = 16
				}
				count = (count + ways - 1) / ways
				size *= ways
				if ways == 16 && (count == 1 || size > 16384) {
					t.Fatalf("%d 块，第 %d 层不适合十六路节点", blocks, levels)
				}
				levels++
			}
			maxLevels := (bits.Len(uint(blocks-1)) + 2) / 3
			if size < blocks*64 || size > 1<<30 || levels > 8 || levels != maxLevels && levels != maxLevels-1 || (narrow > 0) != (levels < maxLevels) {
				t.Fatalf("%d 块，覆盖 %d 项，共 %d 层，其中 %d 层十六路", blocks, size, levels, narrow)
			}
			// 枚举根层仍为八路的所有可选层数，确认没有漏掉能降低树高的布局。
			for k := 0; k <= 2; k++ {
				if k <= levels-2 && 1<<(3*(levels-1)+k) >= blocks {
					t.Fatalf("%d 块仍可再减一层", blocks)
				}
			}
		}
	}
}

// Test十六路并列起点 只留下指定的一个子区间，检查全部十六种位置、两侧空区间和重复访问同一节点。
func Test十六路并列起点(t *testing.T) {
	if !useVectorRanks {
		t.Skip("当前平台使用纯 Go 排名索引")
	}
	for _, width := range []int{64, 1024} {
		for child := 0; child < 16; child++ {
			for _, node := range []int{0, 1, 2, 7} {
				var nodes [8]rankStarts
				for i := child + 1; i < 16; i++ {
					nodes[node][i/2] |= int32(width) << ((i % 2) * 16)
				}
				var ranks, position [64]int
				for i := range ranks {
					ranks[i] = width - i - 1
					position[i] = node
				}
				chooseNarrow(nodes[:], ranks[:], position[:])
				for i, r := range ranks {
					if r != width-i-1 || position[i] != 16*node+child {
						t.Fatalf("宽 %d 节点 %d 第 %d 段，第 %d 项得到位置 %d 排名 %d", width, node, child, i, position[i], r)
					}
				}
				var want [8]rankStarts
				for i := child + 1; i < 16; i++ {
					want[node][i/2] |= int32(width-len(ranks)) << ((i % 2) * 16)
				}
				if nodes != want {
					t.Fatalf("宽 %d 节点 %d 第 %d 段，更新后的起点不符", width, node, child)
				}
			}
		}
	}
}
