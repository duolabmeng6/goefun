package jwt_test

import (
	"math"
	"math/rand"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/ginhelper/jwt"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test声明往返属性 同一进程生成再解析，保留完整整数编号和独立的有效期。
func Test声明往返属性(t *testing.T) {
	r := rand.New(rand.NewSource(401))
	ids := []int64{0, 1, -1, 1<<53 - 1, 1 << 53, 1<<53 + 1, math.MinInt64, math.MaxInt64}
	for i := 0; i < 128; i++ {
		ids = append(ids, int64(r.Uint64()))
	}
	for _, id := range ids {
		start := time.Now().Add(jwt.TokenExpireDuration).Unix()
		raw := jwt.GenerateToken(id)
		stop := time.Now().Add(jwt.TokenExpireDuration).Unix()
		claim, valid := jwt.ParseToken(raw)
		if !valid || claim.Uid != id || claim.ExpiresAt == nil || claim.ExpiresAt.Unix() < start || claim.ExpiresAt.Unix() > stop {
			t.Fatalf("编号 %d 未能保留身份或实际到期声明", id)
		}
	}
}

// Test格式错误属性 不完整的输入返回无效标志，不泄漏部分声明。
func Test格式错误属性(t *testing.T) {
	for _, s := range []string{"", " ", ".", "..", "test", "not.a.token", "中文", "\x00"} {
		claim, ok := jwt.ParseToken(s)
		testcheck.Requiref(t, !ok && claim.Uid == 0 && claim.ExpiresAt == nil, "错误输入返回了部分声明")
	}
}
