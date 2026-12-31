package translatehttp

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Text 检查请求错误及 HTTP 状态，按字段名和数组首项 "0" 查找译文。无路径时返回原始正文。
// 字段缺失、为 null 或响应不完整时返回错误。保留明确返回的空字符串、整数原文和数组或对象的 JSON。
func Text(c Client, body string, err error, path ...string) (string, error) {
	if err != nil {
		return "", err
	}
	if status := c.E取状态码(); status < 200 || status >= 300 {
		return "", fmt.Errorf("翻译服务返回 HTTP %d", status)
	}
	if len(path) == 0 {
		return body, nil
	}
	rawBody := bytes.NewBufferString(body)
	d := jsontext.NewDecoder(rawBody, jsontext.AllowDuplicateNames(true))
	if !seek(d, path) || d.PeekKind() == 'n' {
		return "", errors.New("翻译响应缺少译文")
	}
	var result string
	switch d.PeekKind() {
	case '[', '{':
		value, fail := d.ReadValue()
		result, err = string(value), fail
	default:
		token, fail := d.ReadToken()
		result, err = token.String(), fail
		if token.Kind() == '0' && strings.ContainsAny(result, ".eE") {
			x, _ := strconv.ParseFloat(result, 64)
			result = strconv.FormatFloat(x, 'f', -1, 64)
		}
	}
	// 译文之后仍可能断流，也不能接受同一响应中拼接另一份文档。
	for err == nil {
		switch d.PeekKind() {
		case ']', '}', 0:
			_, err = d.ReadToken()
		default:
			if d.StackDepth() == 0 {
				return "", errors.New("翻译响应包含多份数据")
			}
			err = d.SkipValue()
		}
	}
	if err != io.EOF {
		return "", errors.New("翻译响应不是完整的 JSON")
	}
	return result, nil
}

// seek 在文档中定位首个完整匹配的值。未找到时跳过当前子树，允许同层重名字段继续匹配。
// 数组只查首项，递归深度由服务预设的路径限制。
func seek(d *jsontext.Decoder, path []string) bool {
	if len(path) == 0 {
		return true
	}
	open, _ := d.ReadToken()
	if open.Kind() != '[' && open.Kind() != '{' {
		return false
	}
	for first := true; ; first = false {
		switch d.PeekKind() {
		case '}', ']', 0:
			d.ReadToken()
			return false
		}
		match := first && path[0] == "0"
		if open.Kind() == '{' {
			key, _ := d.ReadToken()
			match = key.String() == path[0]
		}
		if match {
			if seek(d, path[1:]) {
				return true
			}
		} else if d.SkipValue() != nil {
			return false
		}
	}
}
