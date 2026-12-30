// Package jsondoc 按路径读写 JSON 对象，并提供 dotenv、INI、YAML 和 TOML 配置读取方法。
package jsondoc

import (
	"bufio"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"iter"
	"maps"
	"reflect"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	"gopkg.in/ini.v1"
	"gopkg.in/yaml.v2"
)

// EJsonI 约定配置加载、JSON 导出与字段访问操作。
type EJsonI interface {

	// E加载 解析 JSON 对象。
	E加载(字符串 string) error

	// E加载从env配置内容 读取 dotenv 内容。
	E加载从env配置内容(字符串 string) error

	// E加载从ini配置内容 读取 INI 节和键。
	E加载从ini配置内容(字符串 string) error

	// E加载从yaml配置内容 读取 YAML 映射。
	E加载从yaml配置内容(字符串 string) error

	// E加载从toml配置内容 读取 TOML 配置。
	E加载从toml配置内容(字符串 string) error

	// E导出为JSON 将数据序列化为 JSON。
	E导出为JSON() (string, error)

	// E置值 设置指定路径的值。
	E置值(pathKey string, value any) error

	// E取值 查询指定路径的值。
	E取值(pathKey string) (any, error)
}

// EJson 持有可按路径访问的对象。零值可直接用 [EJson.E置值] 添加字段。
type EJson struct {
	EJsonI
	data map[string]any
}

// NewEJson 创建内容为空的 JSON 对象，可直接用 [EJson.E置值] 添加字段。
func NewEJson() *EJson {
	return &EJson{data: make(map[string]any)}
}

// E加载 将 JSON 对象解码到当前映射中，语法或类型不符时返回错误。
//
// 已有且未被覆盖的键会保留。输入 null 会清空对象。解码失败时原有数据不变。
func (e *EJson) E加载(字符串 string) error {
	var fields map[string]any
	if err := json.Unmarshal([]byte(字符串), &fields); err != nil {
		return err
	}
	if fields == nil || e.data == nil {
		e.data = fields
	} else {
		maps.Copy(e.data, fields)
	}
	return nil
}

// E导出为JSON 将内部数据编码为紧凑的 JSON 文本。不能编码或存在编码后同名的键时返回错误。
func (e *EJson) E导出为JSON() (string, error) {
	bytes, err := jsonv2.Marshal(e.data, json.DefaultOptionsV1(), jsontext.AllowDuplicateNames(false))
	return string(bytes), err
}

// E置值 沿点分隔的对象路径设置值，空路径返回错误。
//
// 中间键缺失或不是字符串键映射时，会新建映射。写入时不解析数组下标。
func (e *EJson) E置值(pathKey string, value any) error {
	if pathKey == "" {
		return errors.New("pathKey cannot be empty")
	}

	if e.data == nil {
		e.data = make(map[string]any)
	}
	current := e.data
	for {
		key, rest, more := strings.Cut(pathKey, ".")
		if !more {
			current[key] = value
			return nil
		}
		next, _ := current[key].(map[string]any)
		if next == nil {
			next = make(map[string]any)
			current[key] = next
		}
		current, pathKey = next, rest
	}
}

// pathKeys 把方括号里的十进制下标视作点分隔的键，保留其余括号。
// 只有 a[0]b 这样的拼接键需要合并字符串。常用路径直接引用原文本。
func pathKeys(path string) iter.Seq[string] {
	return func(yield func(string) bool) {
		if !strings.Contains(path, "[") {
			strings.SplitSeq(path, ".")(yield)
			return
		}
		start, index := 0, ""
		for i := 0; i <= len(path); i++ {
			if i == len(path) || path[i] == '.' {
				if !yield(index + path[start:i]) {
					return
				}
				start, index = i+1, ""
			} else if path[i] == '[' {
				j := i + 1
				for j < len(path) && path[j] >= '0' && path[j] <= '9' {
					j++
				}
				if j > i+1 && j < len(path) && path[j] == ']' {
					if !yield(index + path[start:i]) {
						return
					}
					start, index, i = j+1, path[i+1:j], j
				}
			}
		}
	}
}

// E取值 沿点分隔的路径读取对象或数组成员。下标从 0 开始，可写作 items.0 或 items[0]。
//
// 路径缺失、下标越界或中间值类型不支持继续访问时返回错误。
func (e *EJson) E取值(pathKey string) (any, error) {
	var current any = e.data
	for key := range pathKeys(pathKey) {
		if fields, ok := current.(map[string]any); ok {
			current, ok = fields[key]
			if !ok {
				return nil, fmt.Errorf("key '%s' not found", key)
			}
			continue
		}
		arr := reflect.ValueOf(current)
		if arr.Kind() != reflect.Slice && arr.Kind() != reflect.Array {
			return nil, fmt.Errorf("invalid type at '%s', expected map or array", key)
		}
		index, err := strconv.Atoi(key)
		if err != nil {
			return nil, fmt.Errorf("invalid array index '%s'", key)
		}
		if index < 0 || index >= arr.Len() {
			return nil, fmt.Errorf("array index '%d' out of range", index)
		}
		current = arr.Index(index).Interface()
	}
	return current, nil
}

// E加载从env配置内容 解析逐行的键值对并替换当前数据。
//
// 按第一个等号拆分，跳过空行和以井号开头的注释。空输入或缺少等号会返回错误，不修改进程环境。
func (e *EJson) E加载从env配置内容(env内容 string) error {
	if env内容 == "" {
		return errors.New("env内容不能为空")
	}

	result := make(map[string]any)
	for line := range strings.Lines(env内容) {
		line = strings.TrimSuffix(line, "\n")
		if len(line) >= bufio.MaxScanTokenSize {
			return bufio.ErrTooLong
		}
		line = strings.TrimSuffix(line, "\r")
		if line == "" || line[0] == '#' {
			continue
		}
		// 只保留有效行，避免一个短键引用整份配置。
		key, value, ok := strings.Cut(strings.Clone(line), "=")
		if !ok {
			return errors.New("env格式错误: " + line)
		}
		value = strings.TrimSpace(value)
		if len(value) > 0 && (value[0] == '"' || value[0] == '\'') && value[0] == value[len(value)-1] {
			value = strings.Trim(value, value[:1])
		}
		result[strings.TrimSpace(key)] = value
	}
	e.data = result
	return nil
}

// E加载从ini配置内容 将命名节加载为嵌套映射，略过默认节，值保留为字符串。解析失败时返回错误。
func (e *EJson) E加载从ini配置内容(INI字符串 string) error {
	cfg, err := ini.Load([]byte(INI字符串))
	if err != nil {
		return fmt.Errorf("读取INI字符串失败: %w", err)
	}

	result := make(map[string]any)

	for _, section := range cfg.Sections() {
		sectionName := section.Name()
		if sectionName == ini.DefaultSection {
			continue
		}

		sectionMap := make(map[string]any)
		for _, key := range section.Keys() {
			sectionMap[key.Name()] = key.Value()
		}

		result[sectionName] = sectionMap
	}

	e.data = result
	return nil
}

// E加载从yaml配置内容 加载顶层键为字符串的 YAML 映射。语法或顶层类型不符合要求时返回错误。
//
// 嵌套的字符串键映射和列表可按路径读取并导出 JSON。包含非字符串键的子映射
// 保留 YAML 原值。导出时数字键若与同名文本键冲突会返回错误。
func (e *EJson) E加载从yaml配置内容(yaml内容 string) error {
	var result any
	if err := yaml.Unmarshal([]byte(yaml内容), &result); err != nil {
		return err
	}
	raw, ok := result.(map[any]any)
	if !ok {
		return errors.New("YAML内容不是有效的顶层映射")
	}
	fields, err := yamlMap(raw)
	if err == nil {
		e.data = fields
	}
	return err
}

// yamlMap 只接受字符串键，保留标量的原始 Go 类型。
func yamlMap(raw map[any]any) (map[string]any, error) {
	for key := range raw {
		if _, ok := key.(string); !ok {
			return nil, fmt.Errorf("无效的键类型: %T", key)
		}
	}
	obj := make(map[string]any, len(raw))
	for key, v := range raw {
		obj[key.(string)] = yamlValue(v)
	}
	return obj, nil
}

// yamlValue 在新解码的列表和子映射内逐层处理，混合键映射保留原样。
func yamlValue(v any) any {
	switch value := v.(type) {
	case []any:
		for i, x := range value {
			value[i] = yamlValue(x)
		}
	case map[any]any:
		if fields, err := yamlMap(value); err == nil {
			return fields
		}
	}
	return v
}

// E加载从toml配置内容 将 TOML 配置解码为字符串键映射，解析失败时返回错误。
func (e *EJson) E加载从toml配置内容(toml内容 string) error {
	var result any
	if _, err := toml.Decode(toml内容, &result); err != nil {
		return err
	}
	fields, ok := result.(map[string]any)
	if !ok {
		return errors.New("TOML内容不是有效的顶层映射")
	}
	e.data = fields
	return nil
}
