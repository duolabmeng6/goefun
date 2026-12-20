// Package random 提供适用于模拟、抽样及测试的伪随机整数和地址文本。请勿用于生成密钥。
package random

import "github.com/duolabmeng6/goefun/v2/internal/prng"

// E置随机数种子 重置本包的伪随机序列，传入 0 时以当前纳秒时间戳为种子。
// 固定非零种子可复现顺序调用的结果，不修改 math/rand 的全局状态。
func E置随机数种子(欲置入的种子数值 int64) {
	prng.Seed(欲置入的种子数值)
}

// E取随机数 返回给定闭区间内的伪随机整数。最小值大于或等于最大值时直接返回最小值。
// 可用 [E置随机数种子] 重放结果。不可用于令牌、密钥或密码。
func E取随机数(欲取随机数的最小值, 欲取随机数的最大值 int) int {
	return prng.Int(欲取随机数的最小值, 欲取随机数的最大值)
}
