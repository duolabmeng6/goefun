//go:build linux && amd64 && !purego && !asan && !msan

package utf8scan

import "unicode/utf8"

var 计数宽度 = vectorWidth()

// init 仅在系统和 CPU 同时支持所需指令时选择加速路径。
func init() {
	switch 计数宽度 {
	case 32:
		续字节数 = bulkCount256
		起点及续字节数 = bulk256
	case 64:
		if shortCPU() {
			短块掩码, 选取起点 = shortMasks, shortCut
		}
		续字节数 = bulkCount
		起点及续字节数 = bulkPair
	default:
		return
	}
	跳过整块 = skipBlocks
	三字扫描 = tripleBytes256
}

// tripleBytes256 返回已确认的连续合法三字节码点的总字节数。只检查完整组。
//
//go:noescape
func tripleBytes256(s string) int

// vectorWidth 返回系统和 CPU 共同支持的计数向量宽度（32 或 64 字节），不支持时返回 0。
// 非零返回值保证可用 AVX2 执行 skipBlocks。
func vectorWidth() uint8

// bulkCount 计算以 s 前 n 个字节为起点的合法 UTF-8 所包含的续字节总数。
// n 是正的 64 倍数，不超过 1 MiB，后面至少保留三个字节。详见性质 P31 至 P33。
//
//go:noescape
func bulkCount(s string, n int) uint64

// bulkPair 与 bulkCount 的输入约束相同。低 32 位为续字节数，高 32 位为合法起点数。
//
//go:noescape
func bulkPair(s string, n int) uint64

// bulkCount256 使用 AVX2 统计续字节，输入限制和返回值与 bulkCount 相同。
//
//go:noescape
func bulkCount256(s string, n int) uint64

// bulk256 使用 AVX2 计数，输入限制和返回值与 bulkPair 相同。
//
//go:noescape
func bulk256(s string, n int) uint64

// bulkPairBytes 使用 AVX-512 统计字节集，输入限制和返回值与 bulkPair 相同。
//
//go:noescape
func bulkPairBytes(data []byte, n int) uint64

// bulk256Bytes 使用 AVX2 统计字节集，输入限制和返回值与 bulkPair 相同。
//
//go:noescape
func bulk256Bytes(data []byte, n int) uint64

// Valid 判断 data 是否为合法的 UTF-8。只在调用期间读取 data，不保留引用。
func Valid(data []byte) bool {
	n, ok := 校验整块(data)
	return ok && utf8.Valid(data[n:])
}

// ValidString 判断 s 是否为合法的 UTF-8。
func ValidString(s string) bool {
	n, ok := 校验整块(s)
	return ok && utf8.ValidString(s[n:])
}

// 校验整块 返回已验证的前缀长度和校验结果。遇到损坏时立即返回 false，尾部交给标准库。
func 校验整块[T string | []byte](data T) (int, bool) {
	pos, limit := 0, 256
	for len(data)-pos >= 256 && Available() {
		n := 整块长度(len(data) - pos)
		if n > limit {
			n = limit
			limit *= 16
		}
		var pair uint64
		switch block := any(data[pos:]).(type) {
		case []byte:
			if 计数宽度 == 64 {
				pair = bulkPairBytes(block, n)
			} else {
				pair = bulk256Bytes(block, n)
			}
		case string:
			if 计数宽度 == 64 {
				pair = bulkPair(block, n)
			} else {
				pair = bulk256(block, n)
			}
		}
		covered := int(pair>>32) + int(uint32(pair))
		pos += covered
		覆盖至码点边界 := covered >= n && (pos == len(data) || utf8.RuneStart(data[pos]))
		if !覆盖至码点边界 {
			return 0, false
		}
	}
	return pos, true
}

// 首字节 C0 至 FF 按低六位索引，每行对应 16 个首字节。第二字节通常不小于 80，E0 和 F0 例外。
var secondMin = [64]byte{
	0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80,
	0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80,
	0xa0, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80,
	0x90, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80,
}

// 高六位为第二字节允许的最大差值（清低两位后比较），低两位为需要扣除的续字节数。
// 比如首字节 ED 只能后接 80 至 9F，差值上限 1F 清低两位得 1C，再加两个续字节得 1E。
var secondSpan = [64]byte{
	0x3c, 0x3c, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d,
	0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d, 0x3d,
	0x1e, 0x3e, 0x3e, 0x3e, 0x3e, 0x3e, 0x3e, 0x3e, 0x3e, 0x3e, 0x3e, 0x3e, 0x3e, 0x1e, 0x3e, 0x3e,
	0x2f, 0x3f, 0x3f, 0x3f, 0x0f, 0x3c, 0x3c, 0x3c, 0x3c, 0x3c, 0x3c, 0x3c, 0x3c, 0x3c, 0x3c, 0x3c,
}

// skipBlocks 返回可确认不含标记的前缀长度，要求输入至少 320 字节。
//
//go:noescape
func skipBlocks(s string, mark byte) int
