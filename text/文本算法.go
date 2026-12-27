package text

import (
	"encoding/binary"
	"math/bits"
	"strings"

	"github.com/duolabmeng6/goefun/v2/internal/prng"
)

// 随机文本 从内置的 ASCII 字符表中有放回地抽样，空表或非正长度返回空串。
func 随机文本(字符表 string, 长度 int) string {
	if 字符表 == "" || 长度 <= 0 {
		return ""
	}
	if 长度 == 1 {
		i := prng.Int(0, len(字符表)-1)
		return 字符表[i : i+1]
	}
	var out strings.Builder
	out.Grow(长度)
	// 每次只在取这一批下标时持有序列锁，拼接结果时不占用锁。
	var buf [64]byte
	for 长度 > 0 {
		b := buf[:min(len(buf), 长度)]
		prng.Fill(b, 字符表)
		out.Write(b)
		长度 -= len(b)
	}
	return out.String()
}

// 最长公共片段 返回最长连续匹配在两串中的字节起点和长度。
// 同长时优先第一串起点较早的匹配，再优先第二串起点较早的匹配。
// prefix 是已知的公共前缀长度，(0,0) 的同长匹配不可能再提前。
func 最长公共片段(a, b string, prefix int) (left, right, size int) {
	swapped := len(a) > len(b)
	if swapped {
		a, b = b, a
	}
	size = prefix
	// 短串被完整包含时，首次出现即为最早的最长匹配。
	if len(a) == 1 || (len(a) >= 32 && len(a) < len(b)) {
		if idx := strings.Index(b, a); idx >= 0 {
			if swapped {
				return idx, 0, len(a)
			}
			return 0, idx, len(a)
		} else if len(a) == 1 {
			return 0, 0, 0
		}
	}
	// 长串已反复尝试较短的锚点时，记录相邻两字节。第二个字节只取低六位，
	// 碰撞仅使候选需要额外核对，缺失时才能跳过整组。
	var pairs *[256]uint64
	// 在循环外为长串预留固定大小的表，避免临时表逃逸到堆上。
	if len(a) >= 96 && len(b)/16 <= len(a) && prefix <= 5 {
		pairs = &[256]uint64{}
	}
	ready := false
	for groupStart, need := 0, prefix+1; groupStart <= len(a)-need; {
		anchor, anchorEnd := groupStart+(need-1)/2, groupStart+need
		if pairs != nil && !ready && groupStart >= 4 && need <= 6 {
			ready = true
			for i := 1; i < len(b); i++ {
				pairs[b[i-1]] |= uint64(1) << (b[i] & 63)
			}
		}
		if ready && anchorEnd-anchor > 1 && (pairs[a[anchor]]>>(a[anchor+1]&63))&1 == 0 {
			groupStart = anchor + 1
			continue
		}
		for hit := 0; ; hit++ {
			var offset int
			if anchorEnd == anchor+1 {
				offset = strings.IndexByte(b[hit:], a[anchor])
			} else {
				offset = strings.Index(b[hit:], a[anchor:anchorEnd])
			}
			if offset < 0 {
				break
			}
			hit += offset
			x, y := anchor, hit
			for x > groupStart && y > 0 && a[x-1] == b[y-1] {
				x--
				y--
			}
			length := anchorEnd - x
			if length < len(a)-x && length < len(b)-y && a[x+length] == b[y+length] {
				length += 1 + 匹配前缀(a[x+length+1:], b[y+length+1:])
			}
			atGroupStart := x == groupStart
			if swapped {
				x, y = y, x
			}
			if length > size || length == size && (x < left || x == left && y < right) {
				left, right, size = x, y, length
				anchorEnd = groupStart + length
				if atGroupStart {
					if anchorEnd == len(a) {
						return
					}
					anchorEnd++
				}
			}
		}
		groupStart = anchor + 1
		need = size + 1
		canImproveTie := swapped && left > 0
		if canImproveTie {
			need = size
		}
	}
	return
}

// 相同字节数 取最长公共连续片段，再分别匹配它左侧和右侧的剩余内容。
// 只递归处理较短分段，该段的最短串每次至少减半。另一段用循环处理。
func 相同字节数(a, b string) int {
	total := 0
	for len(a) > 0 && len(b) > 0 {
		if a == b {
			return total + len(a)
		}
		if len(a) <= 16 && len(b) <= 16 && a[0] != b[0] && !可能有共同字节(a, b) {
			return total
		}
		prefix := 0
		if len(a) == len(b) && len(a) >= 32 {
			// 等长且不相等的两串最多匹配 n-1 字节。若有这么长的连续片段就已达到上界。
			if a[0] != b[0] && (a[1:] == b[:len(b)-1] || b[1:] == a[:len(a)-1] || a[1:] == b[1:]) {
				return total + len(a) - 1
			}
			prefix = 匹配前缀(a, b)
			if prefix == len(a)-1 {
				return total + prefix
			}
			if n, ok := 对齐命中(a, b, prefix); ok {
				return total + n
			}
		}
		left, right, size := 最长公共片段(a, b, prefix)
		if size == 0 {
			return total
		}
		total += size
		ax, bx := a[:left], b[:right]
		a, b = a[left+size:], b[right+size:]
		if min(len(ax), len(bx)) > min(len(a), len(b)) {
			ax, bx, a, b = a, b, ax, bx
		}
		if len(ax) > 0 && len(bx) > 0 {
			total += 相同字节数(ax, bx)
		}
	}
	return total
}

// 匹配前缀 按八字节比较共同前缀，按小端序异或时最低差异位所在的字节最早不同。
func 匹配前缀(a, b string) int {
	n := min(len(a), len(b))
	i := 0
	for ; i <= n-8; i += 8 {
		x := binary.LittleEndian.Uint64([]byte(a[i:i+8])) ^ binary.LittleEndian.Uint64([]byte(b[i:i+8]))
		if x != 0 {
			return i + bits.TrailingZeros64(x)/8
		}
	}
	for i < n && a[i] == b[i] {
		i++
	}
	return i
}

// 对齐命中 在等长字符串中检查两侧的不同字节是否都不出现在另一串。
// 若成立，任意连续匹配都不能穿过差异位置。各个相同区间的长度和位置在两串中完全一致，
// 每次最长匹配必然选中两边最早的同一区间。对左右部分重复此结论即可直接计数。
func 对齐命中(a, b string, start int) (int, bool) {
	// 某一字节一旦证明只在一侧出现，后续无需再查找。
	var excluded [256]bool
	count := start
	for i := start; i < len(a); i++ {
		x, y := a[i], b[i]
		if x == y {
			count++
			continue
		}
		if (!excluded[x] && strings.IndexByte(b, x) >= 0) || (!excluded[y] && strings.IndexByte(a, y) >= 0) {
			return 0, false
		}
		excluded[x], excluded[y] = true, true
	}
	return count, true
}

// 可能有共同字节 用低六位筛查短串，只有掩码完全不相交时才断定没有匹配。
func 可能有共同字节(a, b string) bool {
	var mask uint64
	for i := 0; i < len(a); i++ {
		mask |= 1 << (a[i] & 63)
	}
	for i := 0; i < len(b); i++ {
		if mask>>(b[i]&63)&1 != 0 {
			return true
		}
	}
	return false
}
