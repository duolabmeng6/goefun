// Package prng 为随机数命令和数组抽样提供同一条伪随机序列。
package prng

import (
	"math/rand"
	"sync"
	"time"
)

var sequence = struct {
	sync.Mutex
	rng *rand.Rand
}{rng: rand.New(rand.NewSource(time.Now().UnixNano()))}

// Seed 重置序列，传入 0 时以当前纳秒时间戳为种子。
func Seed(seed int64) {
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	sequence.Lock()
	defer sequence.Unlock()
	sequence.rng.Seed(seed)
}

// Int 返回闭区间内的整数。下界不小于上界时返回下界，不消耗随机数。
func Int(lo, hi int) int {
	if lo >= hi {
		return lo
	}
	sequence.Lock()
	defer sequence.Unlock()
	// 无符号跨度为零表示区间覆盖整个 int 范围。
	span := uint(hi) - uint(lo) + 1
	if span == 0 {
		return int(sequence.rng.Uint64())
	}
	return lo + draw(span)
}

// draw 在持锁时从 [0, span) 取数，拒绝会导致取模偏差的开头一段。
func draw(span uint) int {
	if span == 1 {
		return 0
	}
	lower := -span % span
	for {
		x := uint(sequence.rng.Uint64())
		if x >= lower {
			return int(x % span)
		}
	}
}

// Ranks 缓存一次抽样的排名，批量取数后释放锁，再由调用方处理数组。
type Ranks [64]int

// Next 返回剩余 total-i 项中的随机排名。抽取 count 项时，i 从 0 开始逐次加一。
func (r *Ranks) Next(i, total, count int) int {
	if i%len(r) == 0 {
		r.fill(total-i, count-i)
	}
	return r[i%len(r)]
}

// fill 只生成本批需要的排名，避免末批多消耗随机数。
func (r *Ranks) fill(total, count int) {
	if count > len(r) {
		count = len(r)
	}
	sequence.Lock()
	defer sequence.Unlock()
	for i := range r[:count] {
		r[i] = draw(uint(total - i))
	}
}
