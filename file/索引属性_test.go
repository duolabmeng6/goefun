package file_test

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/duolabmeng6/goefun/v2/file"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test文件号隔离属性 同时打开远多于快捷槽数的文件，交错读写和关闭。每个编号只能读到自己写入的内容。
func Test文件号隔离属性(t *testing.T) {
	const count = 257
	var handles [count]int
	defer func() {
		for _, h := range handles {
			file.E关闭文件(h)
		}
	}()
	for i := range handles {
		handles[i] = file.E打开内存文件()
		if handles[i] <= 0 || !file.E写出文本(handles[i], fmt.Sprint(i)) {
			t.Fatalf("初始化第 %d 个文件失败", i)
		}
	}
	check := func(i int) {
		h := handles[i]
		if !file.E移到文件首(h) || file.E读入文本(h) != fmt.Sprint(i) {
			t.Errorf("文件 %d 标识 %d 读取错误", i, h)
		}
	}
	// 先后关闭具有相同槽号的旧、新文件，其他仍打开的实例不受影响。
	for _, i := range []int{0, 256, 129, 194} {
		file.E关闭文件(handles[i])
		if file.E取文件长度(handles[i]) != -1 || file.E写出文本(handles[i], "x") {
			t.Fatalf("失效编号 %d 被重用", handles[i])
		}
		handles[i] = file.E打开内存文件()
		testcheck.Requiref(t, file.E写出文本(handles[i], fmt.Sprint(i)), "重开失败")
	}
	var wg sync.WaitGroup
	for k := 0; k < 8; k++ {
		wg.Add(1)
		go func(start int) {
			defer wg.Done()
			for i := start; i < count; i += 8 {
				check(i)
				temp := file.E打开内存文件()
				testcheck.Checkf(t, file.E写出文本(temp, "temp") && file.E取文件长度(temp) == 4, "临时文件异常")
				file.E关闭文件(temp)
				check(i)
			}
		}(k)
	}
	wg.Wait()
	for i := range handles {
		check(i)
	}
}

// Benchmark分散读取 通过不同数量的同时打开文件核对查询开销，可配合 -cpu=1,4 观察并发访问。
func Benchmark分散读取(b *testing.B) {
	for _, count := range []int{1, 8, 64, 128, 1024} {
		b.Run(fmt.Sprintf("文件%d", count), func(b *testing.B) {
			files := make([]int, count)
			for i := range files {
				files[i] = file.E打开内存文件()
				if !file.E写出文本(files[i], "abcd") {
					b.Fatal("初始化")
				}
			}
			defer func() {
				for _, id := range files {
					file.E关闭文件(id)
				}
			}()
			var seed atomic.Int64
			b.SetParallelism(1)
			b.ReportAllocs()
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				off := int(seed.Add(1))
				for pb.Next() {
					if file.E取文件长度(files[off&(count-1)]) != 4 {
						b.Error("长度")
						return
					}
					off += 31
				}
			})
			b.StopTimer()

		})
	}
}
