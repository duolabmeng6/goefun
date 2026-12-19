// Package jwt 为本地 Gin 示例提供令牌生成与解析。
//
// 本实现使用固定示例密钥，仅适用于受控演示环境。
package jwt

import (
	"fmt"
	"github.com/golang-jwt/jwt/v4"
	"time"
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
	var authClaim AuthClaim
	authClaim.Uid = uid
	authClaim.RegisteredClaims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(TokenExpireDuration)) // 过期时间
	//authClaim.RegisteredClaims.IssuedAt = jwt.NewNumericDate(time.Now())                           // 签发时间
	//authClaim.RegisteredClaims.NotBefore = jwt.NewNumericDate(time.Now())                          // 生效时间
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, authClaim)
	tokenString, _ := token.SignedString(hmacSampleSecret) //私钥加密
	return tokenString
}

// ParseToken 解析原始令牌文本，返回用户声明和有效标志。应先检查有效标志。
//
// 仅适合本地兼容演示。当前实现按 uid 填充返回的 ExpiresAt，不能据此判断到期时间。格式错误或字段类型不符时可能 panic。
func ParseToken(tokenString string) (auth AuthClaim, Valid bool) {
	token, _ := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return hmacSampleSecret, nil
	})
	Valid = token.Valid //token是否有效 true有效  false无效
	claims, ok := token.Claims.(jwt.MapClaims)
	if ok && token.Valid {
		auth.Uid = int64(claims["uid"].(float64))
		auth.ExpiresAt = jwt.NewNumericDate(time.Unix(int64(claims["uid"].(float64)), 0)) // 过期时间
	}
	return
}
