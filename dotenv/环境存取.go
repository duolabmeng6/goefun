package dotenv

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode"
)

// E加载环境变量_从文件 从 dotenv 文件加载当前进程未设置的环境变量。读取或解析失败时返回 false，且不修改环境。
//
// 变量引用仅从文件内已经解析的项取值。加载时保留已有的空值，忽略系统拒绝写入的项。
func E加载环境变量_从文件(filepath string) bool {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return false
	}
	values, err := E加载环境变量_从内容到map(string(data))
	if err != nil {
		return false
	}
	existing := make(map[string]bool)
	for _, pair := range os.Environ() {
		name, _, _ := strings.Cut(pair, "=")
		existing[name] = true
	}
	for name, value := range values {
		if !existing[name] {
			_ = os.Setenv(name, value)
		}
	}
	return true
}

// E加载环境变量_从内容到map 解析 dotenv 文本，不读写进程环境。遇到错误返回已解析的键值和错误。
//
// 支持 export 前缀、等号或冒号赋值。单引号保留原文，双引号和无引号的值可用 $NAME 或 ${NAME} 引用前面的变量。
func E加载环境变量_从内容到map(s string) (map[string]string, error) {
	values := make(map[string]string)
	s = strings.ReplaceAll(s, "\r\n", "\n")
	for {
		s = strings.TrimLeftFunc(s, unicode.IsSpace)
		if s == "" {
			return values, nil
		}
		if s[0] == '#' {
			_, s, _ = strings.Cut(s, "\n")
			continue
		}
		name, tail, err := splitKey(s)
		if err != nil {
			return values, err
		}
		value, rest, err := splitValue(tail, values)
		if err != nil {
			return values, err
		}
		values[strings.Clone(name)] = value
		s = rest
	}
}

// padding 是赋值两侧允许的空白，不含换行符。
const padding = " \t\v\f\r\u0085\u00a0"

// splitKey 按旧格式逐字节检查键名，分隔符后的换行表示空值。
func splitKey(s string) (string, string, error) {
	if tail, ok := strings.CutPrefix(s, "export"); ok {
		if rest := strings.TrimLeft(tail, padding); rest != tail {
			s = rest
		}
	}
	if s == "" {
		return "", "", errors.New("zero length string")
	}
	for i := 0; i < len(s); i++ {
		c := rune(s[i])
		if c == '=' || c == ':' {
			return strings.TrimRightFunc(s[:i], unicode.IsSpace), strings.TrimLeft(s[i+1:], padding), nil
		}
		if !strings.ContainsRune(padding+"_.", c) && !unicode.IsLetter(c) && !unicode.IsNumber(c) {
			return "", "", fmt.Errorf("unexpected character %q in variable name near %q", string(c), s)
		}
	}
	// 末行只有合法键名且无分隔符时，旧格式将该行作为空键的值。
	return "", s, nil
}

// splitValue 读取跨行的引号值或一行普通值，保留后续赋值供下一次解析。
func splitValue(s string, values map[string]string) (string, string, error) {
	if len(s) > 0 && (s[0] == '"' || s[0] == '\'') {
		for i := 1; i < len(s); i++ {
			if s[i] != s[0] || s[i-1] == '\\' {
				continue
			}
			v := strings.Clone(strings.TrimRight(s[1:i], s[:1]))
			if s[0] == '"' {
				v = expand(unescape.ReplaceAllString(newlines.Replace(v), "$1"), values)
			}
			return v, s[i+1:], nil
		}
		line, _, _ := strings.Cut(s, "\n")
		return "", "", fmt.Errorf("unterminated quoted value %s", line)
	}
	end := strings.IndexAny(s, "\r\n")
	if end < 0 {
		end = len(s)
	}
	line := []rune(s[:end])
	// 无引号时从最后一个前置空白的 # 开始忽略行尾注释。
	for i := len(line) - 1; i > 0; i-- {
		if line[i] == '#' && strings.ContainsRune(padding, line[i-1]) {
			line = line[:i]
			break
		}
	}
	return expand(strings.Trim(string(line), padding), values), s[end:], nil
}

// 双引号先处理换行，再去掉普通转义。反斜杠保护的美元符留到变量展开时处理。
var (
	newlines  = strings.NewReplacer(`\\`, `\\`, `\n`, "\n", `\r`, "\r")
	unescape  = regexp.MustCompile(`\\([^$])`)
	reference = regexp.MustCompile(`\\?\$\(?\{?[A-Z0-9_]*\}?`)
)

// expand 只替换当前行的引用，不再次展开已经读入的值。
func expand(s string, values map[string]string) string {
	return reference.ReplaceAllStringFunc(s, func(ref string) string {
		if ref[0] == '\\' {
			return ref[1:]
		}
		if name := strings.Trim(ref, "$({}"); name != "" {
			return values[name]
		}
		return ref
	})
}
