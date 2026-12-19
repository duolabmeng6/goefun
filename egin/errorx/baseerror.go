// Package errorx 提供可转为 JSON 响应的业务错误。
package errorx

const defaultCode = 1000

// CodeError 将业务码与面向调用者的消息组合为错误。
type CodeError struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

// CodeErrorResponse 是包含 code 和 msg 的响应数据。
type CodeErrorResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

// NewCodeError 创建包含指定业务码和消息的 [CodeError]。
func NewCodeError(code int, msg string) error {
	return &CodeError{Code: code, Msg: msg}
}

// NewDefaultError 使用默认业务码 1000 和给定消息创建错误。
func NewDefaultError(msg string) error {
	return NewCodeError(defaultCode, msg)
}

// Error 返回错误的消息文本。需要同时取得业务码时请用 [CodeError.Data]。
func (e *CodeError) Error() string {
	return e.Msg
}

// Data 复制业务码和消息到独立的响应结构，可用于 JSON 编码。
func (e *CodeError) Data() *CodeErrorResponse {
	return &CodeErrorResponse{
		Code: e.Code,
		Msg:  e.Msg,
	}
}
