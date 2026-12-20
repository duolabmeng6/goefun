package translatehttp

import (
	"encoding/json"
	"strconv"
	"strings"
)

// Text 按字段名或数组首项 "0" 读取固定路径的译文。缺失、null 或无法读取时返回空串。
// 字符串解除转义，数组和对象保留原始 JSON，整数保留原文。
func Text(body string, path ...string) string {
	d := json.NewDecoder(strings.NewReader(body))
	d.UseNumber()
	raw := field(d, path)
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	switch raw[0] {
	case '"':
		var s string
		if json.Unmarshal(raw, &s) != nil {
			return ""
		}
		return s
	case '[', '{', 't', 'f':
		return string(raw)
	}
	if strings.ContainsAny(string(raw), ".eE") {
		n, _ := strconv.ParseFloat(string(raw), 64)
		return strconv.FormatFloat(n, 'f', -1, 64)
	}
	return string(raw)
}

// field 取第一条匹配完整路径的原始值。上层重名且前一项缺少子字段时继续查找。
// 递归层数由服务预设的路径长度决定。
func field(d *json.Decoder, path []string) json.RawMessage {
	var raw json.RawMessage
	if len(path) == 0 {
		if d.Decode(&raw) != nil {
			return nil
		}
		return raw
	}
	open, err := d.Token()
	if err != nil || open != json.Delim('[') && open != json.Delim('{') {
		return nil
	}
	for first := true; d.More(); first = false {
		match := first && path[0] == "0"
		if open == json.Delim('{') {
			key, err := d.Token()
			if err != nil {
				return nil
			}
			match = key == path[0]
		}
		if match {
			if v := field(d, path[1:]); v != nil {
				return v
			}
		} else if d.Decode(&raw) != nil {
			return nil
		}
	}
	// 取走当前对象或数组的闭合符，调用方才可继续查找同层的下一个字段。
	_, _ = d.Token()
	return nil
}
