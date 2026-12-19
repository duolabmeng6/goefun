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
#ifdef PAIR
	MOVQ SI, DX
	SUBQ s_base+0(FP), DX
	SHLQ $32, DX
#endif
	CMPQ SI, CX
	JNE general
#ifdef PAIR
	MOVQ DX, ret+24(FP)
#else
	MOVQ $0, ret+24(FP)
#endif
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
#ifdef PAIR
	VMOVQ DX, X15
	MOVL $1, AX
	VPBROADCASTB AX, Z17
	// C0 和 C1 的续字节计数为零，验证时还须排除首字节本身。
	MOVL $0xc2, AX
	VPBROADCASTB AX, Z18
#else
	VPXORD Z15, Z15, Z15
#endif
outer:
	MOVL $80, AX // 每通道最多累加 80×3=240。
	VPXORD Z5, Z5, Z5
#ifdef PAIR
	VPXORD Z7, Z7, Z7
#endif
inner:
	VMOVDQU64 (SI), Z0
#ifdef PAIR
	VPMOVB2M Z0, K4
	KNOTQ K4, K4
#endif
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
#ifdef PAIR
	VPCMPUB $5, Z18, Z0, K1
#else
	VPCMPUB $5, Z11, Z0, K1
#endif
	VPCMPUB $2, Z3, Z1, K1, K1
	// 按 K2、K3 选择首字节上界（不含） E0、F0 或 F5。仅在完整多字节序列的起点累加。
	VPBLENDMB Z13, Z12, K2, Z6
	VMOVDQU8 Z16, K3, Z6
	VPCMPUB $1, Z6, Z0, K1, K1
	VPADDB Z4, Z5, K1, Z5
#ifdef PAIR
	KORQ K4, K1, K4
	VPADDB Z17, Z7, K4, Z7
#endif
	ADDQ $64, SI
	CMPQ SI, CX
	JE flush
	DECL AX
	JNE inner
flush:
	// 先按八字节分组扩宽，最后将八个 64 位和归并。
	VPSADBW Z14, Z5, Z5
#ifdef PAIR
	// 每批至多 1 MiB，低 32 位的续字节数不会进位到高 32 位的合法起点数。
	VPSADBW Z14, Z7, Z7
	VPSLLQ $32, Z7, Z7
	VPORQ Z7, Z5, Z5
#endif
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
