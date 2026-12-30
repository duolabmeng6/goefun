package snowflake_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/snowflake"
)

// Benchmark窗口取号 轮流向每个节点申请下一个编号，核对编号递增且属于目标节点。
func Benchmark窗口取号(b *testing.B) {
	for _, n := range []int{1, 8} {
		b.Run(fmt.Sprintf("%d节点", n), func(b *testing.B) {
			nodes := make([]*snowflake.E雪花算法类, n)
			last := make([]int64, n)
			for i := range nodes {
				g, err := snowflake.E创建(int64(i))
				if err != nil {
					b.Fatal(err)
				}
				nodes[i] = g
			}
			i := 0
			for b.Loop() {
				id := nodes[i].E取ID()
				if id <= last[i] || id>>12&1023 != int64(i) {
					b.Fatalf("节点 %d 取得 %d，上一张 %d", i, id, last[i])
				}
				last[i] = id
				i = (i + 1) & (n - 1)
			}
		})
	}
}
