package jwt_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v2/ginhelper/jwt"
)

// 在本地生成演示用令牌，避免输出令牌内容。
func ExampleGenerateToken() {
	value := jwt.GenerateToken(42)
	fmt.Println(value != "")
	// Output:
	// true
}

// 先检查本地演示令牌的有效标志，再读取用户编号。
func ExampleParseToken() {
	raw := jwt.GenerateToken(23)
	claim, ok := jwt.ParseToken(raw)
	if ok {
		fmt.Println(claim.Uid)
	}
	// Output:
	// 23
}
