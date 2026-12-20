//go:build linux && amd64 && !purego && !asan && !msan

#include "textflag.h"

// 每行 16 字节。前三行分别按首字节高、低四位和次字节高四位查表，取交集。
// 位 6 表示 ASCII，位 5、4 表示 D0..DF、C2..CF，后两者要求次字节为 80..BF。
// 位 3、2 表示 E0..EF 后接 A0..BF（排除 ED）或 80..9F（排除 E0）。
// 位 1、0 表示 F0..F3 后接 90..BF 或 F1..F4 后接 80..8F。
// 第四行按首字节高四位给出续字节数。
DATA utf8lut<>+0(SB)/8, $0x4040404040404040
DATA utf8lut<>+8(SB)/8, $0x030c201000000000
DATA utf8lut<>+16(SB)/8, $0x7c7c7c7d7f7f6f6a
DATA utf8lut<>+24(SB)/8, $0x7c7c747c7c7c7c7c
DATA utf8lut<>+32(SB)/8, $0x4040404040404040
DATA utf8lut<>+40(SB)/8, $0x404040407a7a7675
DATA utf8lut<>+48(SB)/8, $0
DATA utf8lut<>+56(SB)/8, $0x0302010100000000
DATA utf8lut<>+64(SB)/4, $0x0002c00f
GLOBL utf8lut<>(SB), RODATA|NOPTR, $68

// bulkCount256 只累加续字节数。
TEXT ·bulkCount256(SB), NOSPLIT, $0-32
	MOVQ s_base+0(FP), SI
	MOVQ n+16(FP), CX
	LEAQ ret+24(FP), DI
#include "count256_amd64.h"

// bulk256 在每个 64 位通道的高 32 位累加合法起点数，低 32 位累加续字节数。
TEXT ·bulk256(SB), NOSPLIT, $0-32
	MOVQ s_base+0(FP), SI
	MOVQ n+16(FP), CX
	LEAQ ret+24(FP), DI
	JMP pair256Body<>(SB)

// bulk256Bytes 用 AVX2 对字节集做相同的双计数。
TEXT ·bulk256Bytes(SB), NOSPLIT, $0-40
	MOVQ data_base+0(FP), SI
	MOVQ n+24(FP), CX
	LEAQ ret+32(FP), DI
	JMP pair256Body<>(SB)

// pair256Body 从 SI 开始检查 CX 个起点，结果写到 DI。BX 保留首地址以计算 ASCII 长度。
TEXT pair256Body<>(SB), NOSPLIT, $0
	MOVQ SI, BX
#define PAIR
#include "count256_amd64.h"
#undef PAIR

// skipBlocks 每轮检查 256 字节。异或后逐字节取无符号最小值，有零即命中。
TEXT ·skipBlocks(SB), NOSPLIT, $0-32
	MOVQ s_base+0(FP), SI
	MOVQ s_len+8(FP), CX
	LEAQ -256(SI)(CX*1), CX
	VPBROADCASTB mark+16(FP), Y0
	VPXOR Y9, Y9, Y9
scan:
	VPXOR (SI), Y0, Y1
	VPXOR 32(SI), Y0, Y2
	VPXOR 64(SI), Y0, Y3
	VPXOR 96(SI), Y0, Y4
	VPXOR 128(SI), Y0, Y5
	VPXOR 160(SI), Y0, Y6
	VPXOR 192(SI), Y0, Y7
	VPXOR 224(SI), Y0, Y8
	VPMINUB Y1, Y2, Y1
	VPMINUB Y3, Y4, Y3
	VPMINUB Y5, Y6, Y5
	VPMINUB Y7, Y8, Y7
	VPMINUB Y1, Y3, Y1
	VPMINUB Y5, Y7, Y5
	VPMINUB Y1, Y5, Y1
	VPCMPEQB Y1, Y9, Y1
	VPMOVMSKB Y1, AX
	TESTL AX, AX
	JNE stop
	// 首块后向下对齐，最多重查 31 字节。
	ADDQ $256, SI
	ANDQ $-32, SI
	CMPQ SI, CX
	JBE scan
stop:
	SUBQ s_base+0(FP), SI
	MOVQ SI, ret+24(FP)
	VZEROUPPER
	RET
