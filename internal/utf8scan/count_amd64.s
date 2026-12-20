//go:build linux && amd64 && !purego && !asan && !msan

#include "textflag.h"

// vectorWidth 先检查 CPUID 叶号、AVX 和 OSXSAVE，再按系统保存的寄存器和处理器指令选择宽度。
TEXT ·vectorWidth(SB), NOSPLIT, $0-1
	MOVB $0, ret+0(FP)
	XORL AX, AX
	CPUID
	CMPL AX, $7
	JB done
	MOVL $1, AX
	CPUID
	ANDL $0x18000000, CX
	CMPL CX, $0x18000000
	JNE done
	XORL CX, CX
	XGETBV
	// XCR0[1,2] 表示系统保存 XMM 和 YMM。
	MOVL AX, SI
	ANDL $6, AX
	CMPL AX, $6
	JNE done
	// CPUID.(7,0) 中 EBX[5,16,30] 为 AVX2、AVX512F、AVX512BW，ECX[1] 为 AVX512VBMI。
	MOVL $7, AX
	XORL CX, CX
	CPUID
	TESTL $0x20, BX
	JE done
	MOVB $32, ret+0(FP)
	// AVX-512 还要求系统保存掩码和完整 ZMM 状态（XCR0[5,6,7]）。
	ANDL $0xe0, SI
	CMPL SI, $0xe0
	JNE done
	ANDL $0x40010000, BX
	CMPL BX, $0x40010000
	JNE done
	TESTL $2, CX
	JE done
	MOVB $64, ret+0(FP)
done:
	RET

// bulkCount 按合法首字节扣除对应的续字节，同时检查跨块序列。未配对的非法字节各计一个码点。
TEXT ·bulkCount(SB), NOSPLIT, $0-32
	MOVQ s_base+0(FP), SI
	MOVQ n+16(FP), CX
	LEAQ ret+24(FP), DI
#include "count_amd64.h"

// bulkPair 同时统计合法起点和续字节，各用 32 位。
TEXT ·bulkPair(SB), NOSPLIT, $0-32
	MOVQ s_base+0(FP), SI
	MOVQ n+16(FP), CX
	LEAQ ret+24(FP), DI
	JMP pair512Body<>(SB)

// bulkPairBytes 用 AVX-512 对字节集做相同的双计数。
TEXT ·bulkPairBytes(SB), NOSPLIT, $0-40
	MOVQ data_base+0(FP), SI
	MOVQ n+24(FP), CX
	LEAQ ret+32(FP), DI
	JMP pair512Body<>(SB)

// pair512Body 从 SI 开始检查 CX 个起点，结果写到 DI。BX 保留首地址以计算 ASCII 长度。
TEXT pair512Body<>(SB), NOSPLIT, $0
	MOVQ SI, BX
#define PAIR
#include "count_amd64.h"
#undef PAIR
