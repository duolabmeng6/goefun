package jsondoc

import (
	"encoding/json"
	"github.com/tidwall/gjson"
)

//https://github.com/tidwall/gjson

// Json解析文本 用 GJSON 路径选取字段并返回文本。未找到时返回空串，需区分空值时用 [Json解析]。
func Json解析文本(data string, path string) string {
	return gjson.Get(data, path).String()
}

// Json解析 用 GJSON 路径查询 JSON，返回保留类型信息的结果，可通过结果的 Exists 方法判断字段是否存在。
func Json解析(data string, path string) gjson.Result {
	return gjson.Get(data, path)
}

// E到Json 将值序列化为紧凑的 JSON 文本。编码失败时返回空串。
func E到Json(v interface{}) string {
	ujs, _ := json.Marshal(v)
	return string(ujs)
}

// Json美化 将值编码为四个空格缩进的 JSON 文本。编码失败时返回空串。
func Json美化(v interface{}) string {
	ujs, err := json.MarshalIndent(v, "", "    ")
	if err != nil {
		return ""
	}
	return string(ujs)
}
