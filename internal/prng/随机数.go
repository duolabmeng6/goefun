// Package prng 为随机数命令、文本生成和数组抽样提供同一条伪随机序列。
package prng

import (
	"math/rand"
	"sync"
	"time"
)

// rand.NewSource 保证返回值实现 rand.Source64。这里仅调用 Seed 和 Uint64。
var sequence = struct {
	sync.Mutex
	rng rand.Source64
}{rng: rand.NewSource(time.Now().UnixNano()).(rand.Source64)}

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
	return lo + bounded(uint(sequence.rng.Uint64()), span)
}

// bounded 从已经取到的机器字按指定宽度取值，调用方持有序列锁且宽度至少为二。
func bounded(x, span uint) int {
	// 拒绝阈值为 2^字长 对 span 的余数，必定小于 span。
	if x < span {
		x = redraw(x, span)
	}
	return int(x % span)
}

// redraw 拒绝会让部分余数额外出现一次的前缀。
// 单独编译重抽循环，使 bounded 能在调用点内联。
//
//go:noinline
func redraw(x, span uint) uint {
	lower := -span % span
	for x < lower {
		x = uint(sequence.rng.Uint64())
	}
	return x
}

// Ranks 缓存一次抽样的排名，批量取数后释放锁，再由调用方处理数组。
type Ranks [64]int

// Next 返回剩余 total-i 项中的随机排名。抽取 count 项时，i 从 0 开始逐次加一。
func (r *Ranks) Next(i, total, count int) int {
	if i%len(r) == 0 {
		r.Batch(total-i, count-i)
	}
	return r[i%len(r)]
}

// Batch 从剩余 total 项中生成至多一批顺序排名。count 须在 0 与 total 之间。
// 结果与 r 共用内存，可就地修改，在下一次填充前使用。
func (r *Ranks) Batch(total, count int) []int {
	if count > len(r) {
		count = len(r)
	}
	sequence.Lock()
	defer sequence.Unlock()
	rng := sequence.rng
	// 最后只剩一个候选时，排名固定为零，不能消耗随机数。
	draws := count
	if draws > 0 && total == count {
		draws--
		r[draws] = 0
	}
	for i := range r[:draws] {
		r[i] = bounded(uint(rng.Uint64()), uint(total-i))
	}
	return r[:count:count]
}

// Fill 有放回地按字节抽样并填充 dst。空表保持 dst 不变，单项不消耗随机数。
func Fill(dst []byte, alphabet string) {
	if len(alphabet) == 0 {
		return
	}
	if len(alphabet) == 1 {
		for i := range dst {
			dst[i] = alphabet[0]
		}
		return
	}
	sequence.Lock()
	defer sequence.Unlock()
	rng := sequence.rng
	for i := range dst {
		dst[i] = alphabet[bounded(uint(rng.Uint64()), uint(len(alphabet)))]
	}
}

// Shuffle 原地按从末尾向前的次序打乱切片。每一批在释放序列锁后才交换元素。
func Shuffle[T any](values []T) {
	// 短切片至多两次取数，直接交换即可。
	if len(values) <= 3 {
		for i := len(values) - 1; i > 0; i-- {
			j := Int(0, i)
			values[i], values[j] = values[j], values[i]
		}
		return
	}
	var ranks Ranks
	for end := len(values); end > 1; {
		for _, j := range ranks.Batch(end, end-1) {
			end--
			values[end], values[j] = values[j], values[end]
		}
	}
}
