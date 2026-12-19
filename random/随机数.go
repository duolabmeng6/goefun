// Package random 提供适用于模拟、抽样及测试的伪随机整数和地址文本。请勿用于生成密钥。
package random

import (
	"math/rand"
	"sync"
	"time"
)

var sequence = struct {
	sync.Mutex
	rng *rand.Rand
}{rng: rand.New(rand.NewSource(time.Now().UnixNano()))}

// E置随机数种子 重置本包的伪随机序列，传入 0 时以当前纳秒时间戳为种子。
// 固定非零种子可复现顺序调用的结果，不修改 math/rand 的全局状态。
func E置随机数种子(欲置入的种子数值 int64) {
	if 欲置入的种子数值 == 0 {
		欲置入的种子数值 = time.Now().UnixNano()
	}
	sequence.Lock()
	defer sequence.Unlock()
	sequence.rng.Seed(欲置入的种子数值)
}

// E取随机数 返回给定闭区间内的伪随机整数。最小值大于或等于最大值时直接返回最小值。
// 可用 [E置随机数种子] 重放结果。不可用于令牌、密钥或密码。
func E取随机数(欲取随机数的最小值, 欲取随机数的最大值 int) int {
	if 欲取随机数的最小值 >= 欲取随机数的最大值 {
		return 欲取随机数的最小值
	}
	sequence.Lock()
	defer sequence.Unlock()
	// 用无符号跨度覆盖跨零区间和整个 int 范围，拒绝取模后会导致偏差的开头一段。
	span := uint(欲取随机数的最大值) - uint(欲取随机数的最小值) + 1
	if span == 0 {
		return int(sequence.rng.Uint64())
	}
	lower := -span % span
	for {
		x := uint(sequence.rng.Uint64())
		if x >= lower {
			return 欲取随机数的最小值 + int(x%span)
		}
	}
}
