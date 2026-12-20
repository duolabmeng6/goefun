package errorx_test

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/duolabmeng6/goefun/v2/ginhelper/errorx"
)

// 给业务错误附上指定的错误码。
func ExampleNewCodeError() {
	err := errorx.NewCodeError(403, "无权限")
	var e *errorx.CodeError
	if errors.As(err, &e) {
		fmt.Println(e.Code, e.Msg)
	}
	// Output:
	// 403 无权限
}

// 用默认错误码表示业务失败。
func ExampleNewDefaultError() {
	err := errorx.NewDefaultError("无权限")
	var e *errorx.CodeError
	if errors.As(err, &e) {
		fmt.Println(e.Code, e.Msg)
	}
	// Output:
	// 1000 无权限
}

// 只输出业务消息。
func ExampleCodeError_Error() {
	e := &errorx.CodeError{Code: 404, Msg: "找不到记录"}
	fmt.Println(e.Error())
	// Output:
	// 找不到记录
}

// 把业务码和消息编码为 JSON。
func ExampleCodeError_Data() {
	e := &errorx.CodeError{Code: 404, Msg: "缺失"}
	b, err := json.Marshal(e.Data())
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))
	// Output:
	// {"code":404,"msg":"缺失"}
}
