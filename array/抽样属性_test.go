package array_test

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/duolabmeng6/goefun/v2/array"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/random"
)

// Test数组抽样属性 独立地逐次交换和删除，检查抽样顺序、剩余成员、共享存储及下一次取随机数的位置。
func Test数组抽样属性(t *testing.T) {
	defer random.E置随机数种子(0)
	for _, safe := range []bool{false, true} {
		for _, n := range []int{0, 1, 2, 8, 31, 32, 33, 63, 64, 65, 127, 128, 129, 191, 192, 193, 255, 256, 257, 511, 512, 513, 700, 1023, 1024, 1025, 1087, 1088, 1089, 4097} {
			input := make([]string, n)
			for i := range input {
				input[i] = fmt.Sprint(i)
				if i%19 == 0 {
					input[i] = ""
				}
			}
			for _, k := range []int{-1, 0, 1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17, 31, 32, 33, 63, 64, 65, n / 32, n / 16, n / 8, n / 2, n - 1, n, n + 1} {
				for _, seed := range []int64{1, 91, 65537} {
					for _, remove := range []bool{false, true} {
						checkSample(t, input, k, seed, safe, remove)
					}
				}
			}
		}
	}
}

// Test分批移除属性 跨过完整批次并改变树高后，结果、剩余数组和下一次抽取仍与逐项删除一致。
func Test分批移除属性(t *testing.T) {
	defer random.E置随机数种子(0)
	for _, n := range []int{8191, 8192, 8193, 32767, 32768, 32769} {
		input := make([]string, n)
		for i := range input {
			input[i] = strconv.Itoa(i)
		}
		for _, count := range []int{127, 128, 129, 191, 192, 193} {
			checkSample(t, input, count, int64(n+count), true, true)
		}
	}
}

// checkSample 将一次抽样前后的所有可见状态与按位置逐次修改的模型对照。
func checkSample(t *testing.T, input []string, k int, seed int64, safe, remove bool) {
	t.Helper()
	n := len(input)
	wantBacking := append([]string{}, input...)
	rest := wantBacking
	want := []string{}
	random.E置随机数种子(seed)
	for i := 0; i < k && i < n; i++ {
		if remove {
			pos := random.E取随机数(0, len(rest)-1)
			want = append(want, rest[pos])
			copy(rest[pos:], rest[pos+1:])
			rest = rest[:len(rest)-1]
		} else {
			pos := random.E取随机数(i, n-1)
			want = append(want, rest[pos])
			rest[i], rest[pos] = rest[pos], rest[i]
		}
	}
	if !remove {
		rest, wantBacking = input, input
	}
	next := random.E取随机数(0, 1<<30)
	random.E置随机数种子(seed)
	backing := append([]string{}, input...)
	a := array.NewStrArrayFrom(backing, safe)
	var got []string
	if remove {
		got = a.PopRands(k)
	} else {
		got = a.Rands(k)
	}
	if !reflect.DeepEqual(got, want) || cap(got) != len(got) ||
		!reflect.DeepEqual(a.Array, rest) || !reflect.DeepEqual(backing, wantBacking) ||
		random.E取随机数(0, 1<<30) != next {
		t.Fatalf("锁 %t，n=%d，k=%d，种子 %d，移除 %t，抽样与逐次操作不等价", safe, n, k, seed, remove)
	}
	if len(got) > 0 {
		got[0] = "changed"
		testcheck.Requiref(t, reflect.DeepEqual(backing, wantBacking), "修改输出会影响输入")
	}
	if k < 0 {
		return
	}
	random.E置随机数种子(seed)
	copy(backing, input)
	a.SetArray(backing)
	dst := make([]string, k+2)
	for i := range dst {
		dst[i] = "保留"
	}
	var count int
	if remove {
		count = a.PopRandsInto(dst[1 : 1+k])
	} else {
		count = a.RandsInto(dst[1 : 1+k])
	}
	if count != len(want) || !slices.Equal(dst[1:1+count], want) || dst[0] != "保留" ||
		!reflect.DeepEqual(a.Array, rest) || !reflect.DeepEqual(backing, wantBacking) ||
		random.E取随机数(0, 1<<30) != next {
		t.Fatalf("锁 %t，n=%d，k=%d，种子 %d，移除 %t，复用抽样与逐次操作不等价", safe, n, k, seed, remove)
	}
	for _, v := range dst[1+count:] {
		testcheck.Equal(t, v, "保留")
	}
}

// Test头插隔离属性 插入一个切片时不能覆盖它的其他成员，锁保护的数组不能继续引用参数的可写空间。
func Test头插隔离属性(t *testing.T) {
	for _, safe := range []bool{true, false} {
		for n := 1; n <= 32; n++ {
			for i := 0; i < n; i++ {
				storage := make([]string, n+4)
				for k := range storage {
					storage[k] = fmt.Sprint(k)
				}
				before := append([]string{}, storage...)
				a := array.NewStrArrayFrom([]string{"甲", "乙"}, safe)
				a.PushLeft(storage[i:n]...)
				if !reflect.DeepEqual(before, storage) {
					t.Fatalf("从 %d 插入至 %d 覆盖了参数后的成员", i, n)
				}
				storage[i] = "改变"
				testcheck.Requiref(t, a.Get(0) == before[i], "调用后的参数修改影响数组")
				a.Set(0, "更新")
				testcheck.Requiref(t, storage[i] == "改变", "修改数组影响参数")
			}
		}
	}
}

// Fuzz数组抽样 探索下标记录和分块索引的切换边界。长度限制在 2049 以内以控制逐项删除模型的开销。
func Fuzz数组抽样(f *testing.F) {
	for _, n := range []int{0, 1, 1023, 1024, 1025, 1088, 2049} {
		for _, k := range []int{1, 3, 4, 8, 64, 65, n, n + 1} {
			f.Add(uint16(n), uint16(k), int64(17), true, true)
		}
	}
	f.Add(uint16(1632), uint16(9), int64(-1), false, false)
	f.Fuzz(func(t *testing.T, length, count uint16, seed int64, safe, remove bool) {
		n := int(length) % 2050
		k := int(count) % (n + 2)
		if seed == 0 {
			seed = 1
		}
		input := make([]string, n)
		for i := range input {
			input[i] = string(rune(i + 1))
		}
		checkSample(t, input, k, seed, safe, remove)
	})
}

// Test并发抽样属性 重置种子与不同长度的抽样交错执行。每次抽样只返回有效位置且没有重复。
func Test并发抽样属性(t *testing.T) {
	defer random.E置随机数种子(0)
	input := make([]string, 1089)
	for i := range input {
		input[i] = fmt.Sprint(i)
	}
	src := array.NewStrArrayFrom(input, true)
	var wg sync.WaitGroup
	for worker := 0; worker < 6; worker++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 128; i++ {
				if id == 0 {
					random.E置随机数种子(int64(i + 1))
					continue
				}
				n := []int{63, 64, 65, 127, 128, 129, 1088, 1089}[i%8]
				var got []string
				if id%2 == 0 {
					got = src.Rands(n)
				} else {
					got = array.NewStrArrayFromCopy(input, true).PopRands(n)
				}
				if len(got) != n {
					t.Errorf("需要 %d 项，得到 %d 项", n, len(got))
					return
				}
				seen := make([]bool, len(input))
				for _, item := range got {
					k, err := strconv.Atoi(item)
					if err != nil || k < 0 || k >= len(input) || seen[k] || input[k] != item {
						t.Errorf("无效或重复的成员 %q", item)
						return
					}
					seen[k] = true
				}
			}
		}(worker)
	}
	wg.Wait()
}

// Test读取下标复用属性 对照逐项交换，覆盖跨阈值复用、重复字符串和超过一兆字节的临时下标。
func Test读取下标复用属性(t *testing.T) {
	defer random.E置随机数种子(0)
	for _, n := range []int{255, 256, 4097, 2048, 65536, 257, 1<<18 + 1} {
		input := make([]string, n)
		for i := range input {
			input[i] = strconv.Itoa(i)
			if i%23 == 0 {
				input[i] = "重复"
			}
		}
		for _, k := range []int{8, 9, n / 32, n/32 + 1, n} {
			checkSample(t, input, k, int64(n*31+k), true, false)
		}
	}
}

// Test稀疏读取属性 在稀疏、密集和超出复用容量的下标表之间核对每个元素和后续序列。
func Test稀疏读取属性(t *testing.T) {
	defer random.E置随机数种子(0)
	for _, n := range []int{65*128 - 1, 65 * 128, 65*512 - 1, 65 * 512, 65536, 1 << 18, 1<<18 + 1} {
		input := make([]string, n)
		for i := range input {
			input[i] = strconv.Itoa(i)
		}
		for _, k := range []int{64, 65, n / 512, n/512 + 1, n / 128, n/128 + 1, n / 32, n/32 + 1} {
			checkSample(t, input, k, -int64(n+k), k%2 == 0, false)
		}
	}
}

// Test小样本反查属性 在一批中重复抽到同一位置或位图中相隔 512 的位置，均须按完整下标反查。
func Test小样本反查属性(t *testing.T) {
	defer random.E置随机数种子(0)
	input := make([]string, 1025)
	for i := range input {
		input[i] = strconv.Itoa(i)
	}
	repeated, collision := false, false
	for seed := int64(1); seed <= 64; seed++ {
		var seen [512]int
		random.E置随机数种子(seed)
		for i := 0; i < 64; i++ {
			j := random.E取随机数(i, len(input)-1)
			if prev := seen[j%512]; prev != 0 {
				repeated = repeated || prev == j+1
				collision = collision || prev != j+1
			}
			seen[j%512] = j + 1
		}
		checkSample(t, input, 64, seed, seed%2 == 0, false)
	}
	testcheck.Requiref(t, repeated && collision, "未覆盖重复位置和不同位置的位图碰撞")
}

// Test原地打乱序列 核对有锁和无锁数组的共享底层、原对象、尾部保护位及后续随机值。
func Test原地打乱序列(t *testing.T) {
	defer random.E置随机数种子(0)
	for _, safe := range []bool{false, true} {
		for _, n := range []int{0, 1, 2, 3, 4, 63, 64, 65, 66, 127, 128, 129, 130, 4096} {
			data := make([]string, n+2)
			for k := range data {
				data[k] = strconv.Itoa(k)
			}
			want := slices.Clone(data)
			seed := int64(n + 17)
			random.E置随机数种子(seed)
			for i := n; i > 1; i-- {
				j := 1 + random.E取随机数(0, i-1)
				want[i], want[j] = want[j], want[i]
			}
			next := random.E取随机数(math.MinInt, math.MaxInt)
			random.E置随机数种子(seed)
			a := array.NewStrArrayFrom(data[1:n+1], safe)
			if a.Shuffle() != a || !slices.Equal(data, want) || !slices.Equal(a.Array, want[1:n+1]) || cap(a.Array) != n+1 || n > 0 && &data[1] != &a.Array[0] || random.E取随机数(math.MinInt, math.MaxInt) != next {
				t.Fatalf("长度 %d 启用锁 %v，排列、共享存储或后续序列改变", n, safe)
			}
		}
	}
}

// Test单批移除边界 在取样数量、数组长度和比例改变算法的相邻位置核对原始下标和可见尾值。
func Test单批移除边界(t *testing.T) {
	defer random.E置随机数种子(0)
	for _, n := range []int{7, 8, 9, 15, 16, 17, 47, 48, 49, 111, 112, 113, 127, 128, 129, 143, 144, 145, 239, 240, 241, 255, 256, 257, 511, 512, 513, 1023, 1024} {
		input := make([]string, n)
		for i := range input {
			input[i] = strconv.Itoa(i)
		}
		for _, k := range []int{3, 4, 5, 7, 8, 9, n / 16, n/16 + 1, 63, 64, 65, n} {
			for _, seed := range []int64{3, -473, 6675} {
				checkSample(t, input, k, seed, seed > 0, true)
			}
		}
	}
}

// Test并发复用下标 在相同的只读数组上交替做密集和稀疏读取。每个调用独立使用完整的下标表。
func Test并发复用下标(t *testing.T) {
	defer random.E置随机数种子(0)
	const n = 32768
	input := make([]string, n)
	for i := range input {
		input[i] = strconv.Itoa(i)
	}
	a := array.NewStrArrayFrom(input, true)
	var wg sync.WaitGroup
	for worker := 0; worker < 4; worker++ {
		wg.Go(func() {
			var seen [n]byte
			counts := [...]int{257, 65, 513, 256, 128}
			for step := 1; step <= 64; step++ {
				count := counts[(step+worker)%len(counts)]
				samples := a.Rands(count)
				if len(samples) != count || cap(samples) != count {
					t.Errorf("期望取出 %d 项，长度 %d，容量 %d", count, len(samples), cap(samples))
					return
				}
				for _, item := range samples {
					k, err := strconv.Atoi(item)
					if err != nil || k < 0 || k >= n || seen[k] == byte(step) || input[k] != item {
						t.Errorf("第 %d 次取 %d 项，重复或无效成员 %q", step, count, item)
						return
					}
					seen[k] = byte(step)
				}
			}
		})
	}
	wg.Wait()
	for i, item := range input {
		if item != strconv.Itoa(i) {
			t.Fatalf("原数组第 %d 项发生变化", i)
		}
	}
}

// Fuzz稀疏抽样 在稀疏表的启用区间及两侧对照逐次交换，同时核对原数组和后续随机值。
func Fuzz稀疏抽样(f *testing.F) {
	defer random.E置随机数种子(0)
	input := make([]string, 32768)
	for i := range input {
		input[i] = strconv.Itoa(i)
	}
	for _, n := range []int{65*128 - 1, 65 * 128, len(input)} {
		for _, k := range []int{64, 65, n / 128, n/128 + 1} {
			f.Add(uint16(n), uint16(k), int64(-271))
		}
	}
	f.Fuzz(func(t *testing.T, length, count uint16, seed int64) {
		n := int(length)
		if n < 8192 || n > len(input) {
			n = 8192 + n%(len(input)-8192+1)
		}
		k := int(count) % (n/128 + 2)
		if seed == 0 {
			seed = 1
		}
		checkSample(t, input[:n], k, seed, true, false)
	})
}
