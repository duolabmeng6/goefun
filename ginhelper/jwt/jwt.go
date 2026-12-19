// Package jwt 为本地 Gin 示例提供令牌生成与解析。
//
// 本实现使用固定示例密钥，仅适用于受控演示环境。
package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v4"
)

// TokenExpireDuration 是生成令牌时使用的有效期。
const TokenExpireDuration = 24 * time.Hour //过期时间
var hmacSampleSecret = []byte("Secret")

// AuthClaim 携带用户编号和令牌声明，详见 [ParseToken]。
type AuthClaim struct {
	Uid int64 `json:"uid"`
	jwt.RegisteredClaims
}

// GenerateToken 使用包内固定示例密钥为用户 ID 创建有效期 24 小时的令牌。此实现只适合本地演示，签名错误不会返回给调用方。
func GenerateToken(uid int64) (tokenStr string) {
	claim := AuthClaim{Uid: uid}
	claim.ExpiresAt = jwt.NewNumericDate(time.Now().Add(TokenExpireDuration))
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claim)
	signed, _ := token.SignedString(hmacSampleSecret)
	return signed
}

// ParseToken 验证本地演示令牌并返回原始用户编号和到期声明。格式错误、声明不完整或已过期时返回零值和 false。
//
// 仅供同一演示环境的 [GenerateToken] 使用。固定示例密钥不能保护实际用户会话。
func ParseToken(tokenString string) (auth AuthClaim, Valid bool) {
	// 指针区分合法的编号 0 与缺失字段，直接解析 int64 避免浮点舍入。
	var claims struct {
		Uid *int64 `json:"uid"`
		jwt.RegisteredClaims
	}
	token, err := jwt.ParseWithClaims(tokenString, &claims, func(*jwt.Token) (any, error) {
		return hmacSampleSecret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || token == nil || !token.Valid || claims.Uid == nil || claims.ExpiresAt == nil {
		return AuthClaim{}, false
	}
	return AuthClaim{Uid: *claims.Uid, RegisteredClaims: claims.RegisteredClaims}, true
}
