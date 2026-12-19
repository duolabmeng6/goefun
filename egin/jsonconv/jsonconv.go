// Package jsonconv 提供 JSON 键名和 Go 字段名的大小写转换。
package jsonconv

import (
	"bytes"
	"encoding/json"
	"log"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// JsonSnakeCase 包装需要下划线字段名的值。
type JsonSnakeCase struct {
	Value interface{}
}

// MarshalJSON 将 Value 编码为 JSON，把匹配的 ASCII 字段名转成小写下划线形式。返回底层 JSON 编码错误。
func (c JsonSnakeCase) MarshalJSON() ([]byte, error) {
	// Regexp definitions
	var keyMatchRegex = regexp.MustCompile(`\"(\w+)\":`)
	var wordBarrierRegex = regexp.MustCompile(`(\w)([A-Z])`)
	marshalled, err := json.Marshal(c.Value)
	converted := keyMatchRegex.ReplaceAllFunc(
		marshalled,
		func(match []byte) []byte {
			return bytes.ToLower(wordBarrierRegex.ReplaceAll(
				match,
				[]byte(`${1}_${2}`),
			))
		},
	)
	return converted, err
}

// JsonCamelCase 包装需要小驼峰字段名的值。
type JsonCamelCase struct {
	Value interface{}
}

// MarshalJSON 将 Value 编码为 JSON，把匹配的 ASCII 字段名转成小驼峰形式。返回底层 JSON 编码错误。
func (c JsonCamelCase) MarshalJSON() ([]byte, error) {
	var keyMatchRegex = regexp.MustCompile(`\"(\w+)\":`)
	marshalled, err := json.Marshal(c.Value)
	converted := keyMatchRegex.ReplaceAllFunc(
		marshalled,
		func(match []byte) []byte {
			matchStr := string(match)
			key := matchStr[1 : len(matchStr)-2]
			resKey := Lcfirst(Case2Camel(key))
			return []byte(`"` + resKey + `":`)
		},
	)
	return converted, err
}

// Camel2Case 在非首位大写字母前插入下划线，并将大写字母转为小写。连续大写字母逐个处理。
func Camel2Case(name string) string {
	buffer := NewBuffer()
	for i, r := range name {
		if unicode.IsUpper(r) {
			if i != 0 {
				buffer.Append('_')
			}
			buffer.Append(unicode.ToLower(r))
		} else {
			buffer.Append(r)
		}
	}
	return buffer.String()
}

// Case2Camel 按下划线或空格分词并组合为大驼峰名称。连续分隔符会被移除。
func Case2Camel(name string) string {
	name = strings.Replace(name, "_", " ", -1)
	name = strings.Title(name)
	return strings.Replace(name, " ", "", -1)
}

// Ucfirst 将首个英文字母大写，空串原样返回。要求首字符为单字节，非 ASCII 首字符可能产生无效 UTF-8。
func Ucfirst(str string) string {
	for i, v := range str {
		return string(unicode.ToUpper(v)) + str[i+1:]
	}
	return ""
}

// Lcfirst 将首个英文字母小写，空串原样返回。要求首字符为单字节，非 ASCII 首字符可能产生无效 UTF-8。
func Lcfirst(str string) string {
	for i, v := range str {
		return string(unicode.ToLower(v)) + str[i+1:]
	}
	return ""
}

// Buffer 在 [bytes.Buffer] 上提供链式追加操作。
type Buffer struct {
	*bytes.Buffer
}

// NewBuffer 创建一个可通过 [Buffer.Append] 连续写入的空缓冲区。
func NewBuffer() *Buffer {
	return &Buffer{Buffer: new(bytes.Buffer)}
}

// Append 将 int、int64、uint、uint64、字符串、字节切片或 rune 追加到缓冲区并返回自身。其他类型忽略。
func (b *Buffer) Append(i interface{}) *Buffer {
	switch val := i.(type) {
	case int:
		b.append(strconv.Itoa(val))
	case int64:
		b.append(strconv.FormatInt(val, 10))
	case uint:
		b.append(strconv.FormatUint(uint64(val), 10))
	case uint64:
		b.append(strconv.FormatUint(val, 10))
	case string:
		b.append(val)
	case []byte:
		b.Write(val)
	case rune:
		b.WriteRune(val)
	}
	return b
}

// append 追加字符串。底层写入发生 panic 时记录日志并返回零值。
func (b *Buffer) append(s string) *Buffer {
	defer func() {
		if err := recover(); err != nil {
			log.Println("*****内存不够了！******")
		}
	}()
	b.WriteString(s)
	return b
}
