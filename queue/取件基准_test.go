package queue_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/queue"
)

// Benchmark取件队列 核对顺序件、加急件和每批新建队列的编号。首次模式用 -benchtime=1x 可单测进程内第一批。
func Benchmark取件队列(b *testing.B) {
	for _, n := range []int{1, 8, 64, 127, 1024, 8192} {
		tickets := make([]any, n)
		for i := range tickets {
			tickets[i] = fmt.Sprintf("取件 %06d", i)
		}
		for _, mode := range []string{"顺序", "两端", "首次"} {
			b.Run(fmt.Sprintf("%s/%d", mode, n), func(b *testing.B) {
				q := queue.New存取队列()
				for b.Loop() {
					if mode == "首次" {
						q = queue.New存取队列()
					}
					for i, ticket := range tickets {
						if mode == "两端" && i%2 == 1 {
							q.E压入顶部(ticket)
						} else {
							q.E压入队列(ticket)
						}
					}
					for i := range tickets {
						var got any
						index := i
						if mode == "两端" {
							index = n - i - 1
							if index%2 == 0 {
								got = q.E弹出尾部()
							} else {
								got = q.E弹出队列()
							}
						} else {
							got = q.E弹出队列()
						}
						if got != tickets[index] {
							b.Fatal("任务编号不符", got, tickets[index])
						}
					}
				}
				if q.E取数量() != 0 {
					b.Fatal("队列未排空")
				}
			})
		}
	}
}
