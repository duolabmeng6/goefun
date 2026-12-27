//go:build linux && amd64 && !purego && !asan && !msan

#include "textflag.h"

// shortCPU 的调用方已确认支持 CPUID 叶 7。
TEXT ·shortCPU(SB), NOSPLIT, $0-1
	MOVL $1, AX
	CPUID
	TESTL $0x800000, CX
	JE missing
	MOVL $7, AX
	XORL CX, CX
	CPUID
	TESTL $0x100, BX
	JE missing
	MOVB $1, ret+0(FP)
	RET
missing:
	MOVB $0, ret+0(FP)
	RET

// shortMasks 按实际长度遮蔽载入，窗口之外补零，不触碰相邻的内存页。
TEXT ·shortMasks(SB), NOSPLIT, $0-32
	MOVQ s_base+0(FP), SI
	MOVQ s_len+8(FP), CX
	MOVQ $-1, AX
	BZHIQ CX, AX, BX
	KMOVQ BX, K7
	VPXORD Z0, Z0, Z0
	VMOVDQU8 (SI), K7, Z0
	VMOVDQU64 ·secondMin(SB), Z8
	VMOVDQU64 ·secondSpan(SB), Z9
	VMOVDQU64 ·下一个字节(SB), Z7
	MOVL $0xc0, AX
	VPBROADCASTB AX, Z11
	MOVL $0xe0, AX
	VPBROADCASTB AX, Z12
	MOVL $0xf0, AX
	VPBROADCASTB AX, Z13
	MOVL $3, AX
	VPBROADCASTB AX, Z10
	// K2 是实际的续字节。右移 1、2、3 位分别得到每个候选起点的后继条件。
	VPCMPB $6, Z0, Z11, K2
	VPERMB Z8, Z0, Z2
	VPERMB Z9, Z0, Z3
	VPERMB Z0, Z7, Z1
	KSHIFTRQ $1, K2, K1
	KSHIFTRQ $2, K2, K3
	KSHIFTRQ $3, K2, K4
	// 复用完整块的第二字节界限。span 低两位为零，表示 C0、C1 或 F5 及以上。
	VPSUBB Z2, Z1, Z1
	VPANDND Z1, Z10, Z1
	VPCMPUB $5, Z11, Z0, K1, K1
	VPTESTMB Z10, Z3, K1, K1
	VPCMPUB $2, Z3, Z1, K1, K1
	// 三、四字节序列还需逐个检查后继。K1 最终只包含合法多字节起点。
	VPCMPUB $1, Z12, Z0, K5
	VPCMPUB $1, Z13, Z0, K6
	KORQ K3, K5, K3
	KORQ K4, K6, K4
	KANDQ K3, K4, K4
	KANDQ K1, K4, K1
	// 按长度展开实际被占用的续字节。剩余字节都是起点，包括逐字节解码的损坏序列。
	KANDNQ K1, K5, K5
	KANDNQ K1, K6, K6
	KSHIFTLQ $1, K1, K3
	KSHIFTLQ $2, K5, K5
	KSHIFTLQ $3, K6, K6
	KORQ K5, K3, K3
	KORQ K6, K3, K3
	// 非 ASCII 且不属于合法多字节序列的位置是损坏字节。
	VPMOVB2M Z0, K2
	KANDNQ K7, K3, K7
	KANDNQ K2, K1, K2
	KANDQ K7, K2, K2
	KMOVQ K7, AX
	KMOVQ K2, BX
	MOVQ AX, starts+16(FP)
	MOVQ BX, bad+24(FP)
	VZEROUPPER
	RET

// shortCut 用 PDEP 选出第 first、last 个起点，两个前缀异或得到区间。
TEXT ·shortCut(SB), NOSPLIT, $0-56
	MOVQ starts+0(FP), BX
	MOVQ bad+8(FP), SI
	MOVQ first+16(FP), CX
	MOVQ last+24(FP), DX
	MOVQ $1, AX
	SHLXQ CX, AX, R9
	SHLXQ DX, AX, R10
	PDEPQ BX, R9, R9
	PDEPQ BX, R10, R10
	MOVQ $64, AX
	BSFQ R9, R9
	CMOVQEQ AX, R9
	BSFQ R10, R10
	CMOVQEQ AX, R10
	BZHIQ R9, SI, R11
	BZHIQ R10, SI, R12
	XORQ R11, R12
	POPCNTQ R12, R12
	MOVQ R9, start+32(FP)
	MOVQ R10, end+40(FP)
	MOVQ R12, errors+48(FP)
	RET
