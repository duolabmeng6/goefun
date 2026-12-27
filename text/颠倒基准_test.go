package text_test

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/text"
)

// Benchmark非重复颠倒 用固定种子生成无固定周期的长文本，对照逐码点逆序并单独记录内存开销。
func Benchmark非重复颠倒(b *testing.B) {
	for _, kind := range []string{"英文", "中文", "混排", "损坏"} {
		rng := rand.New(rand.NewSource(261227))
		var src strings.Builder
		for src.Len() < 192<<10 {
			r := rng.Intn(100)
			switch {
			case kind == "英文":
				src.WriteByte(byte(32 + rng.Intn(95)))
			case kind == "中文":
				src.WriteRune('一' + rune(rng.Intn(20800)))
			case kind == "损坏" && r < 15:
				src.WriteByte(byte(128 + rng.Intn(128)))
			case r < 55:
				src.WriteByte(byte(32 + rng.Intn(95)))
			case r < 85:
				src.WriteRune('一' + rune(rng.Intn(20800)))
			case r < 95:
				src.WriteRune('α' + rune(rng.Intn(24)))
			default:
				src.WriteRune('🌱' + rune(rng.Intn(96)))
			}
		}
		s := src.String()
		runes := []rune(s)
		for l, r := 0, len(runes)-1; l < r; l, r = l+1, r-1 {
			runes[l], runes[r] = runes[r], runes[l]
		}
		want := string(runes)
		b.Run(kind, func(b *testing.B) {
			b.SetBytes(int64(len(s)))
			b.ReportAllocs()
			var got string
			for i := 0; i < b.N; i++ {
				got = text.E文本颠倒(s)
			}
			b.StopTimer()
			if got != want {
				b.Fatalf("输入 %d 字节，结果与逐码点逆序不一致", len(s))
			}
		})
	}
}

// Benchmark损坏颠倒 覆盖无周期的局部和连续损坏。随机字节序列包含有效及无效的组合。
func Benchmark损坏颠倒(b *testing.B) {
	const size = 128 << 10
	for _, tc := range []struct {
		name string
		span int
	}{{"单处", size}, {"稀疏", 4096}, {"分散", 128}, {"频繁", 8}, {"任意字节", 0}, {"全部损坏", 1}} {
		r := rand.New(rand.NewSource(688))
		var buf strings.Builder
		for buf.Len() < size {
			fmt.Fprintf(&buf, "编号 %08d 出库 %d📦 Δ\n", r.Intn(100000000), r.Intn(10000))
		}
		data := []byte(buf.String())
		if tc.span == 0 {
			r.Read(data)
		} else {
			for i := 0; i < size; i += tc.span {
				data[i+r.Intn(tc.span)] = byte(0xf5 + r.Intn(11))
			}
			if tc.span == 1 {
				data = data[:size]
			}
		}
		s := string(data)
		runes := []rune(s)
		slices.Reverse(runes)
		want := string(runes)
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			var got string
			for b.Loop() {
				got = text.E文本颠倒(s)
			}
			if got != want {
				b.Fatalf("颠倒结果错误，得到 %d 字节，期望 %d 字节", len(got), len(want))
			}
		})
	}
}

// Benchmark短串损坏颠倒 检查不同长度的混合文本，确保单个坏字节也被反转并替换。
func Benchmark短串损坏颠倒(b *testing.B) {
	for _, n := range []int{7, 16, 32, 64, 67, 128, 256, 512, 1024, 2048} {
		s := strings.Repeat("98-甲a🌱中", n/8+1)
		s = s[:n/2] + "\xff" + s[n/2+1:n]
		r := []rune(s)
		slices.Reverse(r)
		want := string(r)
		b.Run(fmt.Sprintf("%d", n), func(b *testing.B) {
			var got string
			for b.Loop() {
				got = text.E文本颠倒(s)
			}
			if got != want {
				b.Fatal("短串逆序结果错误")
			}
		})
	}
}

// Benchmark分行颠倒 每行都是不同的三字节汉字，检查换行、标点和数字落在连续汉字两侧的效果。
func Benchmark分行颠倒(b *testing.B) {
	for _, n := range []int{5, 24, 160, 65536} {
		var src strings.Builder
		rng := rand.New(rand.NewSource(986))
		for i := range 65536 {
			src.WriteRune('一' + rune(rng.Intn(19000)))
			if (i+1)%n == 0 {
				src.WriteString("。\r\n")
			}
		}
		src.WriteString("读完 42\n")
		s := src.String()
		r := []rune(s)
		slices.Reverse(r)
		want := string(r)
		b.Run(fmt.Sprintf("每行%d字", n), func(b *testing.B) {
			b.ReportAllocs()
			var got string
			for b.Loop() {
				got = text.E文本颠倒(s)
			}
			if got != want {
				b.Fatal("逆序错误")
			}
		})
	}
}
