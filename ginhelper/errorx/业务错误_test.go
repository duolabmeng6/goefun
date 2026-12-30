package errorx_test

import (
	"errors"
	"testing"

	"github.com/duolabmeng6/goefun/v2/ginhelper/errorx"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestNewCodeError 验证错误类型、错误码与消息。
func TestNewCodeError(t *testing.T) {
	err := errorx.NewCodeError(403, "无权限")
	var e *errorx.CodeError
	testcheck.Checkf(t, errors.As(err, &e) && e.Code == 403 && e.Msg == "无权限", "得到 %v", err)
}

// TestNewDefaultError 验证错误类型、错误码与消息。
func TestNewDefaultError(t *testing.T) {
	err := errorx.NewDefaultError("无权限")
	var e *errorx.CodeError
	testcheck.Checkf(t, errors.As(err, &e) && e.Code == 1000 && e.Msg == "无权限", "得到 %v", err)
}

// TestCodeError_Error 消息与业务码分离。
func TestCodeError_Error(t *testing.T) {
	testcheck.Equal(t, (&errorx.CodeError{Code: 404, Msg: "缺失"}).Error(), "缺失")
}

// TestCodeError_Data 响应是独立副本，修改后不影响原错误。
func TestCodeError_Data(t *testing.T) {
	e := &errorx.CodeError{Code: 7, Msg: "缺失"}
	data := e.Data()
	testcheck.Requiref(t, data.Code == 7 && data.Msg == "缺失", "响应 %v", data)
	data.Code = 0
	testcheck.Equal(t, e.Code, 7)
}
