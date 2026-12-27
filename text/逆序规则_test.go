package text

import "testing"

// Test逆序掩码互斥 遍历逆序表，核对 P107 和 P145 使用的前提。每一位至多参与一次交换。
func Test逆序掩码互斥(t *testing.T) {
	for mask, rule := range 逆序表 {
		var used uint64
		for i, low := range rule.swap {
			shift := 8 * (i + 1)
			high := low << shift
			if high>>shift != low || low&high != 0 || used&(low|high) != 0 {
				t.Fatalf("续字节掩码 %08b，间隔 %d，交换位置丢失或重叠，规则 %x", mask, i+1, rule.swap)
			}
			used |= low | high
		}
	}
}
