//go:build linux && amd64 && !purego && !asan && !msan

#include "textflag.h"

// simdOK 先检查 CPUID 叶号、AVX 和 OSXSAVE，确认 XMM、YMM、ZMM 和掩码状态由系统保存。
TEXT ·simdOK(SB), NOSPLIT, $0-1
	MOVB $0, ret+0(FP)
	XORL AX, AX
	CPUID
	CMPL AX, $7
	JB unsupported
	MOVL $1, AX
	CPUID
	ANDL $0x18000000, CX
	CMPL CX, $0x18000000
	JNE unsupported
	XORL CX, CX
	XGETBV
	ANDL $0xe6, AX
	CMPL AX, $0xe6
	JNE unsupported
	// CPUID.(7,0) 中 EBX[5,16,30] 为 AVX2、AVX512F、AVX512BW，ECX[1] 为 AVX512VBMI。
	MOVL $7, AX
	XORL CX, CX
	CPUID
	ANDL $0x40010020, BX
	CMPL BX, $0x40010020
	JNE unsupported
	TESTL $2, CX
	JE unsupported
	MOVB $1, ret+0(FP)
unsupported:
	RET

// bulkCount 按合法首字节扣除对应的续字节，同时检查跨块序列。未配对的非法字节各计一个码点。
TEXT ·bulkCount(SB), NOSPLIT, $0-32
	MOVQ s_base+0(FP), SI
	MOVQ n+16(FP), CX
	ADDQ SI, CX
	// DX 指向 256 字节整块的末尾。每轮将四个向量按位或，最高位全零时跳过。
	MOVQ n+16(FP), DX
	ANDQ $-256, DX
	ADDQ SI, DX
ascii:
	CMPQ SI, DX
	JE narrow
	VMOVDQU64 (SI), Z0
	VMOVDQU64 64(SI), Z1
	VPORQ 128(SI), Z0, Z0
	VPTERNLOGQ $0xfe, 192(SI), Z1, Z0
	VPMOVB2M Z0, K1
	KORTESTQ K1, K1
	JNE narrow
	ADDQ $256, SI
	JMP ascii
narrow:
	CMPQ SI, CX
	JNE general
	MOVQ $0, ret+24(FP)
	VZEROUPPER
	RET
general:
	VMOVDQU64 ·secondMin(SB), Z8
	VMOVDQU64 ·secondSpan(SB), Z9
	MOVL $3, AX
	VPBROADCASTB AX, Z10
	MOVL $0xf5, AX
	VPBROADCASTB AX, Z16
	MOVL $0xc0, AX
	VPBROADCASTB AX, Z11
	MOVL $0xe0, AX
	VPBROADCASTB AX, Z12
	MOVL $0xf0, AX
	VPBROADCASTB AX, Z13
	VPXORD Z14, Z14, Z14
	VPXORD Z15, Z15, Z15
outer:
	MOVL $80, AX
	VPXORD Z5, Z5, Z5
inner:
	VMOVDQU64 (SI), Z0
	// 有符号值小于 C0 表示 80..BF。K2 为第三字节合法，K3 为第三与第四字节均合法。
	VPCMPB $6, 2(SI), Z11, K2
	VPCMPB $6, 3(SI), Z11, K2, K3
	VMOVDQU64 1(SI), Z1
	// 以首字节低六位查表，第二字节减去下界后无符号比较。向下越界会回绕到允许范围之外。
	VPERMB Z8, Z0, Z2
	VPERMB Z9, Z0, Z3
	VPSUBB Z2, Z1, Z1
	VPANDND Z1, Z10, Z1
	VPANDD Z3, Z10, Z4
	VPCMPUB $5, Z11, Z0, K1
	VPCMPUB $2, Z3, Z1, K1, K1
	// 按 K2、K3 选择首字节上界（不含） E0、F0 或 F5。仅在完整多字节序列的起点累加。
	VPBLENDMB Z13, Z12, K2, Z6
	VMOVDQU8 Z16, K3, Z6
	VPCMPUB $1, Z6, Z0, K1, K1
	VPADDB Z4, Z5, K1, Z5
	ADDQ $64, SI
	CMPQ SI, CX
	JE flush
	DECL AX
	JNE inner
flush:
	// 每通道最多 80×3=240，累加到此先按八字节分组扩宽，最后将八个 64 位和归并。
	VPSADBW Z14, Z5, Z5
	VPADDQ Z5, Z15, Z15
	CMPQ SI, CX
	JNE outer
	VEXTRACTI64X4 $1, Z15, Y0
	VPADDQ Y0, Y15, Y15
	VEXTRACTI128 $1, Y15, X0
	VPADDQ X0, X15, X15
	VPSRLDQ $8, X15, X0
	VPADDQ X0, X15, X15
	VMOVQ X15, ret+24(FP)
	VPXOR X15, X15, X15
	VZEROUPPER
	RET

// skipBlocks 排除不含末字节标记的前缀。调用方保证至少 320 字节。
TEXT ·skipBlocks(SB), NOSPLIT, $0-32
	MOVQ s_base+0(FP), DI
	MOVQ s_len+8(FP), CX
	MOVBLZX mark+16(FP), DX
	VPBROADCASTB DX, Z0
	XORQ SI, SI
	VPCMPEQB (DI), Z0, K1
	KORTESTQ K1, K1
	JNE stop
	// 前 64 字节没有标记。转至下一个 64 字节边界，允许重叠，不留空隙。
	MOVQ DI, SI
	ANDQ $-64, SI
	ADDQ $64, SI
	SUBQ DI, SI
	SUBQ $255, CX
scan:
	// 任一字节与目标相等，对应异或为零。四组逐字节取无符号最小值，一次判断 256 字节。
	VPXORQ (DI)(SI*1), Z0, Z1
	VPXORQ 64(DI)(SI*1), Z0, Z2
	VPXORQ 128(DI)(SI*1), Z0, Z3
	VPXORQ 192(DI)(SI*1), Z0, Z4
	VPMINUB Z1, Z2, Z1
	VPMINUB Z3, Z4, Z3
	VPMINUB Z1, Z3, Z1
	VPTESTNMB Z1, Z1, K1
	KORTESTQ K1, K1
	JNE stop
	ADDQ $256, SI
	CMPQ SI, CX
	JB scan
stop:
	MOVQ SI, ret+24(FP)
	VZEROUPPER
	RET
