package ginhelper

import (
	"encoding/json"
	"errors"
	"hash/maphash"
	"regexp"
	"strings"
	"sync/atomic"
)

// fieldRule 只保存单条规则的名称和参数。自定义表达式在同一批元素之间复用。
type fieldRule struct {
	name, pattern string
	expression    *regexp.Regexp
}

// trimChars 保留旧版对空字符和无效 UTF-8 的处理，枚举项还会单独去掉 Unicode 空白。
const trimChars = "\t\v\n\r\f \x00\ufffd"

// compiled 保存短规则的原文和只读解析结果。
type compiled[T any] struct {
	source string
	result T
}

var (
	ruleSeed  = maphash.MakeSeed()
	patterns  [64]atomic.Pointer[compiled[*regexp.Regexp]]
	ruleCache [64]atomic.Pointer[compiled[[]fieldRule]]
)

// compile 只保存成功结果。原文先复制，避免短规则指向很长的输入。
func compile[T any](slots *[64]atomic.Pointer[compiled[T]], s string, parse func(string) (T, error)) (T, error) {
	if len(s) > 1024 {
		return parse(s)
	}
	slot := &slots[maphash.String(ruleSeed, s)%uint64(len(slots))]
	if hit := slot.Load(); hit != nil && hit.source == s {
		return hit.result, nil
	}
	s = strings.Clone(s)
	value, err := parse(s)
	if err == nil {
		slot.Store(&compiled[T]{s, value})
	}
	return value, err
}

// parseRules 多条规则可能共用正则，因此单独缓存表达式。
func parseRules(spec string) ([]fieldRule, error) {
	if len(spec) > 1024 || strings.Contains(spec, "regex") {
		return decodeRules(spec)
	}
	return compile(&ruleCache, spec, decodeRules)
}

// decodeRules 先校验全部名称。正则中的竖线只有紧接已知规则名时才是分隔符。
func decodeRules(spec string) ([]fieldRule, error) {
	items := strings.Split(strings.TrimSpace(spec), "|")
	rules := make([]fieldRule, 0, len(items))
	for i := 0; i < len(items); i++ {
		name, pattern, _ := strings.Cut(items[i], ":")
		if _, ok := ruleMessages[name]; !ok {
			return nil, errors.New(strings.Trim("InvalidRules: "+items[i], trimChars))
		}
		r := fieldRule{name: name}
		isRegex := name == "regex" || name == "not-regex"
		if isRegex {
			start := i
			for i+1 < len(items) {
				next, _, _ := strings.Cut(items[i+1], ":")
				if _, known := ruleMessages[next]; known {
					break
				}
				i++
			}
			if start < i {
				pattern += "|" + strings.Join(items[start+1:i+1], "|")
			}
		}
		pattern, _, _ = strings.Cut(pattern, "\n")
		r.pattern = strings.Trim(pattern, trimChars)
		if isRegex {
			r.expression, _ = compile(&patterns, r.pattern, regexp.Compile)
		}
		rules = append(rules, r)
	}
	return rules, nil
}

// validateText 对单个值应用校验规则。foreach 只影响下一条规则，ci 和 bail 持续到末尾。
func validateText(text, spec, messages string) error {
	if spec == "" {
		return nil
	}
	rules, err := parseRules(spec)
	if err != nil {
		return &validationError{"__InternalError__", []string{"InvalidRules"}, map[string]error{"InvalidRules": err}}
	}
	var bail, each, fold bool
	var failures map[string]error
	custom := make(map[string]string)
	input := []any{text}
	var hints []string
	if messages != "" {
		hints = strings.Split(messages, "|")
	}
	for i, rule := range rules {
		switch rule.name {
		case "bail":
			bail = true
			continue
		case "ci":
			fold = true
			continue
		case "foreach":
			each = true
			continue
		}
		if i < len(hints) {
			custom[rule.name] = strings.TrimSpace(hints[i])
		}
		template := custom[rule.name]
		if template == "" {
			template = ruleMessages[rule.name]
		}
		values := input
		if each {
			each = false
			var items []any
			d := json.NewDecoder(strings.NewReader(text))
			d.UseNumber()
			if json.Valid([]byte(text)) && d.Decode(&items) == nil {
				values = items
			}
		}
		for _, item := range values {
			if err := rule.check(item, template, fold); err != nil {
				if failures == nil {
					failures = make(map[string]error)
				}
				failures[rule.name] = err
				if bail {
					return fieldErrors(rules, failures)
				}
			}
		}
	}
	if len(failures) == 0 {
		return nil
	}
	return fieldErrors(rules, failures)
}

// validationError 保留可通过标准 Go 接口读取的错误顺序和字段信息。
type validationError struct {
	field  string
	order  []string
	byRule map[string]error
}

// fieldErrors 同名规则共享最后一次失败的消息，仍按每次声明的位置输出。
func fieldErrors(rules []fieldRule, failures map[string]error) error {
	e := &validationError{byRule: failures}
	for _, r := range rules {
		if failures[r.name] != nil {
			e.order = append(e.order, r.name)
		}
	}
	return e
}

// Error 按声明顺序连接校验提示。
func (e *validationError) Error() string { return strings.Join(e.Strings(), "; ") }

// String 返回与 Error 一致的提示。
func (e *validationError) String() string { return e.Error() }

// Strings 返回每条失败规则的提示。
func (e *validationError) Strings() []string {
	out := make([]string, len(e.order))
	for i, key := range e.order {
		out[i] = e.byRule[key].Error()
	}
	return out
}

// FirstRule 返回最先失败的规则名和错误。
func (e *validationError) FirstRule() (string, error) {
	key := e.order[0]
	return key, e.byRule[key]
}

// FirstError 返回首条错误。
func (e *validationError) FirstError() error { return e.byRule[e.order[0]] }

// Current 返回当前单字段的首条错误。
func (e *validationError) Current() error { return e.FirstError() }

// FirstItem 返回字段名和对应的规则错误。
func (e *validationError) FirstItem() (string, map[string]error) { return e.field, e.byRule }

// Map 按规则名称索引错误。
func (e *validationError) Map() map[string]error { return e.byRule }

// Maps 按字段和规则名称索引错误。
func (e *validationError) Maps() map[string]map[string]error {
	return map[string]map[string]error{e.field: e.byRule}
}

// Items 返回唯一字段的错误集合。
func (e *validationError) Items() []map[string]map[string]error {
	return []map[string]map[string]error{e.Maps()}
}
