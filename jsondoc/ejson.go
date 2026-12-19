// Package jsondoc 按路径读写 JSON 对象，并提供 dotenv、INI、YAML 和 TOML 配置读取方法。
package jsondoc

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/BurntSushi/toml"
	"gopkg.in/ini.v1"
	"gopkg.in/yaml.v2"
	"reflect"
	"regexp"
	"strconv"
	"strings"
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

// EJson 持有可按路径访问的对象。请通过 [NewEJson] 初始化。
type EJson struct {
	EJsonI
	data map[string]interface{}
}

// NewEJson 创建内容为空的 JSON 对象，可直接用 [EJson.E置值] 添加字段。
func NewEJson() *EJson {
	return &EJson{
		data: make(map[string]interface{}),
	}
}

// E加载 将 JSON 对象解码到当前映射中，语法或类型不符时返回错误。
//
// 已有且未被覆盖的键会保留。输入 null 会把内部映射置为 nil，之后应重新加载对象再写入。
func (e *EJson) E加载(字符串 string) error {
	return json.Unmarshal([]byte(字符串), &e.data)
}

// E导出为JSON 将内部数据编码为紧凑的 JSON 文本。不能编码的值会导致返回错误。
func (e *EJson) E导出为JSON() (string, error) {
	bytes, err := json.Marshal(e.data)
	return string(bytes), err
}

// E置值 沿点分隔的对象路径设置值，空路径返回错误。
//
// 中间键缺失或不是字符串键映射时，会新建映射。写入时不解析数组下标，应先初始化对象。
func (e *EJson) E置值(pathKey string, value any) error {
	if pathKey == "" {
		return errors.New("pathKey cannot be empty")
	}

	keys := strings.Split(pathKey, ".")
	lastIndex := len(keys) - 1
	currentMap := e.data

	for i, key := range keys {
		if i == lastIndex {
			currentMap[key] = value
			return nil
		}

		if nextMap, ok := currentMap[key].(map[string]interface{}); ok {
			currentMap = nextMap
		} else {
			// Create a new map if the key does not exist
			newMap := make(map[string]interface{})
			currentMap[key] = newMap
			currentMap = newMap
		}
	}

	return nil
}

// E取值 沿点分隔的路径读取对象或数组成员。下标从 0 开始，可写作 items.0 或 items[0]。
//
// 路径缺失、下标越界或中间值类型不支持继续访问时返回错误。
func (e *EJson) E取值(pathKey string) (any, error) {
	// 将 [0] 转换为 .0
	re := regexp.MustCompile(`\[(\d+)\]`)
	pathKey = re.ReplaceAllString(pathKey, ".$1")

	keys := strings.Split(pathKey, ".")
	var current interface{} = e.data

	for _, key := range keys {
		currentVal := reflect.ValueOf(current)

		switch currentVal.Kind() {
		case reflect.Slice, reflect.Array:
			idx, err := strconv.Atoi(key)
			if err != nil {
				return nil, fmt.Errorf("invalid array index '%s'", key)
			}
			if idx < 0 || idx >= currentVal.Len() {
				return nil, fmt.Errorf("array index '%d' out of range", idx)
			}
			current = currentVal.Index(idx).Interface()

		case reflect.Map:
			currentMap, ok := current.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("not a map at '%s'", key)
			}
			current, ok = currentMap[key]
			if !ok {
				return nil, fmt.Errorf("key '%s' not found", key)
			}

		default:
			return nil, fmt.Errorf("invalid type at '%s', expected map or array", key)
		}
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

	scanner := bufio.NewScanner(strings.NewReader(env内容))
	result := make(map[string]interface{})

	for scanner.Scan() {
		line := scanner.Text()

		// 跳过空行和注释
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			return errors.New("env格式错误: " + line)
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// 简单处理值的引号
		if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
			value = strings.Trim(value, "\"")
		} else if strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'") {
			value = strings.Trim(value, "'")
		}

		result[key] = value
	}

	if err := scanner.Err(); err != nil {
		return err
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

	result := make(map[string]interface{})

	for _, section := range cfg.Sections() {
		sectionName := section.Name()
		if sectionName == ini.DefaultSection {
			continue
		}

		sectionMap := make(map[string]interface{})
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
// 只转换顶层键类型，嵌套映射可能无法按点路径读取或直接导出为 JSON。
func (e *EJson) E加载从yaml配置内容(yaml内容 string) error {
	var result interface{}
	err := yaml.Unmarshal([]byte(yaml内容), &result)
	if err != nil {
		return err
	}

	// 将YAML解析的结果转换为map[string]interface{}以匹配EJson的数据结构
	asMap, ok := result.(map[interface{}]interface{})
	if !ok {
		return fmt.Errorf("YAML内容不是有效的顶层映射")
	}

	convertedMap := make(map[string]interface{})
	for key, value := range asMap {
		strKey, ok := key.(string)
		if !ok {
			return fmt.Errorf("无效的键类型: %T", key)
		}
		convertedMap[strKey] = value
	}

	e.data = convertedMap
	return nil
}

// E加载从toml配置内容 将 TOML 配置解码为字符串键映射，解析失败时返回错误。
func (e *EJson) E加载从toml配置内容(toml内容 string) error {
	var result interface{}
	err := toml.Unmarshal([]byte(toml内容), &result)
	if err != nil {
		return err
	}

	// 转换为 map[string]interface{} 类型
	asMap, ok := result.(map[string]interface{})
	if !ok {
		return fmt.Errorf("TOML内容不是有效的顶层映射")
	}

	e.data = asMap
	return nil
}
