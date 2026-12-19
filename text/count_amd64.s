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
#include "count_amd64.h"

// bulkValid 统计以 s 前 n 个字节为起点的合法 UTF-8 序列所占的总字节数。
TEXT ·bulkValid(SB), NOSPLIT, $0-32
#define VALIDATE
#include "count_amd64.h"
#undef VALIDATE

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
