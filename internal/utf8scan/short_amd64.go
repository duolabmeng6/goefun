//go:build linux && amd64 && !purego && !asan && !msan

package utf8scan

// 第 63 位没有后继，查表时用原首字节占位，随后由右移的续字节掩码清除。
var 下一个字节 = [64]byte{
	1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16,
	17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32,
	33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48,
	49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 0,
}

// shortCPU 检查 POPCNT 和 BMI2。仅在 vectorWidth 已确认 64 字节向量可用时调用。
func shortCPU() bool

// shortMasks 逐位标出码点起点和损坏字节，输入至多 64 字节。
//
//go:noescape
func shortMasks(s string) (starts, bad uint64)

// shortCut 选择两个码点起点，统计半开区间内的损坏字节。序号为 0 至 63，缺失的起点返回 64。
func shortCut(starts, bad uint64, first, last int) (start, end, errors int)
