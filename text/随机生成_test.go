package text

import (
	"math"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v2/random"
)

// 逐字抽取 按原有的逐码点方式抽样，保留重复候选、空表和负长度的语义。
func 逐字抽取(table string, n int) string {
	if table == "" || n <= 0 {
		return ""
	}
	r := []rune(table)
	var out strings.Builder
	for range n {
		out.WriteRune(r[random.E取随机数(0, len(r)-1)])
	}
	return out.String()
}

// Test随机文本序列 依次调用多种生成命令，对照逐字抽取的字节和下一次随机数。
func Test随机文本序列(t *testing.T) {
	defer random.E置随机数种子(0)
	const digits = "0123456789"
	const lower = "abcdefghijklmnopqrstuvwxyz"
	const upper = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	for _, seed := range []int64{1, -37, 123456789, math.MinInt64, math.MaxInt64} {
		for _, n := range []int{-1, 0, 1, 2, 6, 31, 32, 63, 64, 65, 127, 128, 129, 4095, 4096, 4097} {
			random.E置随机数种子(seed)
			want := []string{逐字抽取(digits, n), 逐字抽取(lower, n), 逐字抽取(upper, n), 逐字抽取(lower+upper, n), 逐字抽取(digits+lower+upper, n), "", ""}
			next := random.E取随机数(math.MinInt, math.MaxInt)
			random.E置随机数种子(seed)
			got := []string{E文本取随机数字(n), E文本取随机字母(n, 0), E文本取随机字母(n, 1), E文本取随机字母(n, 2), E文本取随机字母和数字(n), E文本取随机字母(n, -1), E文本取随机字母(n, 3)}
			for i := range want {
				if got[i] != want[i] {
					t.Fatalf("种子 %d 长度 %d 第 %d 个结果不符", seed, n, i)
				}
			}
			if random.E取随机数(math.MinInt, math.MaxInt) != next {
				t.Fatalf("种子 %d 长度 %d，后续值不符", seed, n)
			}
		}
	}
}

// Test随机姓氏序列 逐项检查定宽切片前提，包括重复位置，核对一长串连续抽取与逐码点选择一致。
func Test随机姓氏序列(t *testing.T) {
	defer random.E置随机数种子(0)
	r := []rune(姓氏表)
	if len(r) != 407 || !utf8.ValidString(姓氏表) {
		t.Fatal("姓氏表改变")
	}
	for i, c := range r {
		if utf8.RuneLen(c) != 3 || 姓氏表[i*3:i*3+3] != string(c) {
			t.Fatalf("位置 %d 不是三字节汉字", i)
		}
	}
	random.E置随机数种子(613)
	want := 逐字抽取(姓氏表, 8192)
	next := random.E取随机数(math.MinInt, math.MaxInt)
	random.E置随机数种子(613)
	var got strings.Builder
	for range 8192 {
		got.WriteString(E文本取随机姓氏())
	}
	if got.String() != want || random.E取随机数(math.MinInt, math.MaxInt) != next {
		t.Fatal("姓氏或后续随机数不符")
	}
}

// Test并发随机数字 并发调用不约定顺序，只核对总共抽取的数字及接下来的随机值。
func Test并发随机数字(t *testing.T) {
	defer random.E置随机数种子(0)
	const tasks, length = 24, 513
	random.E置随机数种子(9603)
	var counts [256]int
	for _, b := range []byte(逐字抽取("0123456789", tasks*length)) {
		counts[b]++
	}
	next := random.E取随机数(math.MinInt, math.MaxInt)
	random.E置随机数种子(9603)
	results := make(chan string, tasks)
	for range tasks {
		go func() { results <- E文本取随机数字(length) }()
	}
	for range tasks {
		for _, b := range []byte(<-results) {
			counts[b]--
		}
	}
	if counts != [256]int{} || random.E取随机数(math.MinInt, math.MaxInt) != next {
		t.Fatal("并发消耗的序列与顺序抽取不符")
	}
}
