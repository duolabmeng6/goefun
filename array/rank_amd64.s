//go:build amd64 && !purego && !asan && !msan

#include "textflag.h"

// CPUID.1: POPCNT、OSXSAVE、AVX。XCR0 必须同时保存 XMM 和 YMM。
TEXT ·vectorRanksAvailable(SB), NOSPLIT, $0-1
	MOVB $0, ret+0(FP)
	XORL AX, AX
	CPUID
	CMPL AX, $7
	JB done
	MOVL $1, AX
	CPUID
	ANDL $0x18800000, CX
	CMPL CX, $0x18800000
	JNE done
	XORL CX, CX
	XGETBV
	ANDL $6, AX
	CMPL AX, $6
	JNE done
	// CPUID.(7,0) EBX[5,8]: AVX2 和 BMI2。
	MOVL $7, AX
	XORL CX, CX
	CPUID
	ANDL $0x120, BX
	CMPL BX, $0x120
	SETEQ ret+0(FP)
done:
	RET

// 比排名大的起点构成一个后缀。后缀中每条通道值为 -1，相加即移除一项。
// 选中的孩子序号等于 7 减去后缀长度。排名减去该孩子的起点后交给下一层。
TEXT ·chooseRanks(SB), NOSPLIT, $0-72
	MOVQ nodes_base+0(FP), DI
	MOVQ ranks_base+24(FP), SI
	MOVQ ranks_len+32(FP), CX
	MOVQ positions_base+48(FP), DX
	XORL BX, BX
	CMPQ nodes_len+8(FP), $1
	JNE level
	// 只有根层恰有一个节点，一整批可在寄存器内连续更新它。
	VMOVDQU (DI), Y1
root:
	VPBROADCASTD (SI)(BX*8), Y0
	VPCMPGTD Y0, Y1, Y2
	VMOVMSKPS Y2, R10
	POPCNTL R10, R10
	XORL $7, R10
	VPSUBD Y1, Y0, Y3
	VPADDD Y2, Y1, Y1
	// 保持 VEX 编码，避免在 YMM 运算间切换到旧式 SSE 指令。
	VMOVD R10, X4
	VPERMD Y3, Y4, Y3
	VMOVD X3, AX
	MOVQ AX, (SI)(BX*8)
	MOVQ R10, (DX)(BX*8)
	INCQ BX
	CMPQ BX, CX
	JB root
	VMOVDQU Y1, (DI)
	VZEROUPPER
	RET

level:
	MOVQ (DX)(BX*8), R8
	MOVL (SI)(BX*8), AX
	VPBROADCASTD (SI)(BX*8), Y0
	MOVQ R8, R9
	SHLQ $5, R9
	ADDQ DI, R9
	VMOVDQU (R9), Y1
	VPCMPGTD Y0, Y1, Y2
	VMOVMSKPS Y2, R10
	POPCNTL R10, R10
	XORL $7, R10
	SUBL (R9)(R10*4), AX
	VPADDD Y2, Y1, Y1
	VMOVDQU Y1, (R9)
	LEAQ (R10)(R8*8), R11
	MOVQ AX, (SI)(BX*8)
	MOVQ R11, (DX)(BX*8)
	INCQ BX
	CMPQ BX, CX
	JB level
	VZEROUPPER
	RET

// 把 1 << rank 放到未删除位上，所得单个置位就是块内的目标。
TEXT ·depositRanks(SB), NOSPLIT, $0-72
	MOVQ removed_base+0(FP), DI
	MOVQ ranks_base+24(FP), SI
	MOVQ ranks_len+32(FP), CX
	MOVQ positions_base+48(FP), DX
	MOVQ $1, R12
	XORL BX, BX
loop:
	MOVQ (DX)(BX*8), R8
	MOVQ (DI)(R8*8), R9
	NOTQ R9
	MOVQ (SI)(BX*8), R10
	SHLXQ R10, R12, R11
	PDEPQ R9, R11, R10
	ORQ R10, (DI)(R8*8)
	BSFQ R10, R10
	SHLQ $6, R8
	ADDQ R8, R10
	MOVQ R10, (DX)(BX*8)
	INCQ BX
	CMPQ BX, CX
	JB loop
	RET

// 每个大于排名的起点贡献两个置位。首个起点恒为零，置位数是 0 至 30 的偶数。
// 与 30 异或等于用 30 减去置位数，得到最后一个不大于排名的起点的字节偏移。
TEXT ·chooseNarrow(SB), NOSPLIT, $0-72
	MOVQ nodes_base+0(FP), DI
	MOVQ ranks_base+24(FP), SI
	MOVQ ranks_len+32(FP), CX
	MOVQ positions_base+48(FP), DX
	XORL BX, BX
narrowLoop:
	MOVQ (DX)(BX*8), R8
	MOVL (SI)(BX*8), AX
	VPBROADCASTW (SI)(BX*8), Y0
	SHLQ $5, R8
	LEAQ (DI)(R8*1), R9
	VMOVDQU (R9), Y1
	VPCMPGTW Y0, Y1, Y2
	VPMOVMSKB Y2, R10
	POPCNTL R10, R10
	XORL $30, R10
	MOVWLZX (R9)(R10*1), R11
	SUBL R11, AX
	VPADDW Y2, Y1, Y1
	VMOVDQU Y1, (R9)
	// 节点的字节偏移加上节点内的偏移，除以二即得下一层的节点编号。
	ADDQ R10, R8
	SHRQ $1, R8
	MOVQ AX, (SI)(BX*8)
	MOVQ R8, (DX)(BX*8)
	INCQ BX
	CMPQ BX, CX
	JB narrowLoop
	VZEROUPPER
	RET
