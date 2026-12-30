package snowflake_test

import (
	"math"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/snowflake"
)

// Test雪花编码兼容 核对历史 ID 的文本，避免编解码同时改变字母表而往返测试仍通过。
func Test雪花编码兼容(t *testing.T) {
	for _, tc := range []struct {
		kind snowflake.EID编码格式
		id   int64
		text string
	}{
		{snowflake.Base32, 0, "y"},
		{snowflake.Base32, 123456789, "dizuei"},
		{snowflake.Base32, math.MaxInt64, "8999999999999"},
		{snowflake.Base58, 0, "1"},
		{snowflake.Base58, 123456789, "bUKpk"},
		{snowflake.Base58, math.MaxInt64, "npL6MjP8Qfc"},
		{snowflake.Base64, 123456789, "MTIzNDU2Nzg5"},
		{snowflake.Base64, math.MinInt64, "LTkyMjMzNzIwMzY4NTQ3NzU4MDg="},
		{snowflake.Base36, -100, "-2s"},
		{snowflake.Base2, -100, "-1100100"},
		{99, math.MinInt64, "-9223372036854775808"},
	} {
		if text := snowflake.EID到文本(tc.id, tc.kind); text != tc.text {
			t.Errorf("格式 %d 编码 %d 得到 %q，期望 %q", tc.kind, tc.id, text, tc.text)
		}
		if got, err := snowflake.E文本到ID(tc.text, tc.kind); err != nil || got != tc.id {
			t.Errorf("格式 %d 解析 %q 得到 %d，错误 %v", tc.kind, tc.text, got, err)
		}
	}
}

// Test雪花解析边界 验证旧格式中的零位、溢出回绕和报错时的零返回值。
func Test雪花解析边界(t *testing.T) {
	for _, tc := range []struct {
		kind snowflake.EID编码格式
		text string
		want int64
		fail bool
	}{
		{snowflake.Base32, "", 0, false},
		{snowflake.Base32, "b ", 32, false},
		{snowflake.Base32, "b\n", 0, true},
		{snowflake.Base32, "9999999999999", -1, false},
		{snowflake.Base58, "2I", 58, false},
		{snowflake.Base58, "20", 0, true},
		{snowflake.Base58, "2中", 58 * 58 * 58, false},
		{snowflake.Base64, "MTA=\n", 10, false},
		{snowflake.Base64, "MTA=!", 0, true},
		{snowflake.Base64, "Ky0=", 0, true},
		{snowflake.E文本, "9223372036854775808", 0, true},
	} {
		if got, err := snowflake.E文本到ID(tc.text, tc.kind); got != tc.want || (err != nil) != tc.fail {
			t.Errorf("格式 %d 解析 %q 得到 %d，错误 %v", tc.kind, tc.text, got, err)
		}
	}
}

// Test雪花负数编码 检查仅接受非负数的两种格式延续原有的 panic 行为。
func Test雪花负数编码(t *testing.T) {
	for _, kind := range []snowflake.EID编码格式{snowflake.Base32, snowflake.Base58} {
		for _, v := range []int64{math.MinInt64, -58, -32, -1} {
			func() {
				defer func() {
					if recover() == nil {
						t.Errorf("格式 %d 未拒绝 %d", kind, v)
					}
				}()
				snowflake.EID到文本(v, kind)
			}()
		}
	}
}

// Test雪花节点副本 验证复制和并发使用节点时共用同一毫秒序号，并核对时间与节点位。
func Test雪花节点副本(t *testing.T) {
	const number = 341
	start := time.Now().UnixMilli()
	node, err := snowflake.E创建(number)
	testcheck.NoError(t, err)
	ids := make([]int64, 4*4096)
	var wg sync.WaitGroup
	for i := 0; i < len(ids); i += 4096 {
		wg.Add(1)
		go func(gen snowflake.E雪花算法类, batch []int64) {
			defer wg.Done()
			for j := range batch {
				batch[j] = gen.E取ID()
				if j > 0 && batch[j] <= batch[j-1] {
					t.Errorf("序号未递增 %d、%d", batch[j-1], batch[j])
					return
				}
			}
		}(*node, ids[i:i+4096])
	}
	wg.Wait()
	end := time.Now().UnixMilli()
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for i, id := range ids {
		ms := (id >> 22) + 1288834974657
		if ms < start-1 || ms > end+1 || id>>12&1023 != number {
			t.Fatalf("ID %d 的时间或节点编号有误", id)
		}
		if i == 0 || id>>22 != ids[i-1]>>22 {
			if id&4095 != 0 {
				t.Fatalf("本毫秒首个 ID %d 未从零计数", id)
			}
		} else if id != ids[i-1]+1 {
			t.Fatalf("同毫秒序号不连续 %d、%d", ids[i-1], id)
		}
	}
}
