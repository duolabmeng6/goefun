package jwt_test

import (
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/ginhelper/jwt"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	jwtlib "github.com/golang-jwt/jwt/v4"
)

// TestGenerateToken 签发令牌含用户编号和约定的到期声明。
func TestGenerateToken(t *testing.T) {
	before := time.Now().Add(jwt.TokenExpireDuration).Unix()
	raw := jwt.GenerateToken(42)
	after := time.Now().Add(jwt.TokenExpireDuration).Unix()
	var claim jwt.AuthClaim
	if _, _, err := new(jwtlib.Parser).ParseUnverified(raw, &claim); err != nil {
		t.Fatal(err)
	}
	if claim.Uid != 42 || claim.ExpiresAt == nil || claim.ExpiresAt.Unix() < before || claim.ExpiresAt.Unix() > after {
		t.Errorf("用户或签发期限错误 %v", claim.ExpiresAt)
	}
	if _, valid := jwt.ParseToken(raw); !valid {
		t.Error("未能验证本地令牌")
	}
}

// TestParseToken 本地往返保留用户编号，失效的令牌返回无效标志。
func TestParseToken(t *testing.T) {
	raw := jwt.GenerateToken(27)
	claim, ok := jwt.ParseToken(raw)
	testcheck.Requiref(t, ok && claim.Uid == 27, "编号 %d，有效 %t", claim.Uid, ok)
	old := jwtlib.TimeFunc
	defer func() { jwtlib.TimeFunc = old }()
	later := time.Now().Add(jwt.TokenExpireDuration + time.Minute)
	jwtlib.TimeFunc = func() time.Time { return later }
	if _, ok = jwt.ParseToken(raw); ok {
		t.Error("已过期的令牌应无效")
	}
}
