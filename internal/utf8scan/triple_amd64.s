//go:build linux && amd64 && !purego && !asan && !msan

#include "textflag.h"

// 上界按 EF BF BF 重复，允许跨度按 0E 3F 3F 重复。额外两字节供错位加载使用。
// 首字节取 E1..EF 并排除 ED。E0 与 ED 需要约束次字节，由通用计数检查。
DATA tripleHi<>+0(SB)/8, $0xbfefbfbfefbfbfef
DATA tripleHi<>+8(SB)/8, $0xefbfbfefbfbfefbf
DATA tripleHi<>+16(SB)/8, $0xbfbfefbfbfefbfbf
DATA tripleHi<>+24(SB)/8, $0xbfefbfbfefbfbfef
DATA tripleHi<>+32(SB)/2, $0xefbf
GLOBL tripleHi<>(SB), RODATA|NOPTR, $34
DATA tripleSpan<>+0(SB)/8, $0x3f0e3f3f0e3f3f0e
DATA tripleSpan<>+8(SB)/8, $0x0e3f3f0e3f3f0e3f
DATA tripleSpan<>+16(SB)/8, $0x3f3f0e3f3f0e3f3f
DATA tripleSpan<>+24(SB)/8, $0x3f0e3f3f0e3f3f0e
DATA tripleSpan<>+32(SB)/2, $0x0e3f
GLOBL tripleSpan<>(SB), RODATA|NOPTR, $34
DATA tripleExcept<>+0(SB)/1, $0xed
GLOBL tripleExcept<>(SB), RODATA|NOPTR, $1

// tripleBytes256 每组 96 字节，核对三段内所有字节，整组合法才推进。
TEXT ·tripleBytes256(SB), NOSPLIT, $0-24
	MOVQ s_base+0(FP), SI
	MOVQ s_len+8(FP), CX
	XORL AX, AX
	SUBQ $96, CX
	JL done
	// 在每组的偏移 0、32、64 处，下一字节的位置模 3 分别为 0、2、1。
	VMOVDQU tripleHi<>+0(SB), Y6
	VMOVDQU tripleSpan<>+0(SB), Y9
	VMOVDQU tripleHi<>+2(SB), Y7
	VMOVDQU tripleSpan<>+2(SB), Y10
	VMOVDQU tripleHi<>+1(SB), Y8
	VMOVDQU tripleSpan<>+1(SB), Y11
	VPBROADCASTB tripleExcept<>+0(SB), Y12
loop:
	VMOVDQU 0(SI)(AX*1), Y0
	VMOVDQU 32(SI)(AX*1), Y1
	VMOVDQU 64(SI)(AX*1), Y2
	VPCMPEQB Y12, Y0, Y3
	VPCMPEQB Y12, Y1, Y4
	VPCMPEQB Y12, Y2, Y5
	// 上界减输入按字节回绕，再用无符号饱和减法扣除跨度。结果为零表示落在范围内。
	VPSUBB Y0, Y6, Y0
	VPSUBB Y1, Y7, Y1
	VPSUBB Y2, Y8, Y2
	VPSUBUSB Y9, Y0, Y0
	VPSUBUSB Y10, Y1, Y1
	VPSUBUSB Y11, Y2, Y2
	// 将所有超出范围及等于 ED 的位置合并。见 P120。
	VPOR Y3, Y0, Y0
	VPOR Y4, Y1, Y1
	VPOR Y5, Y2, Y2
	VPOR Y1, Y0, Y0
	VPOR Y2, Y0, Y0
	VPTEST Y0, Y0
	JNE done
	ADDQ $96, AX
	CMPQ AX, CX
	JLE loop
done:
	MOVQ AX, ret+16(FP)
	VZEROUPPER
	RET
