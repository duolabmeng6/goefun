package cookiejar

import (
	"encoding/json"
	"errors"
)

// Entry 是内部 entry 类型的导出别名，便于外部直接访问 Cookie 条目。
type Entry = entry

// Get 遍历内部记录，返回遇到的第一个同名值，找不到时返回空串。
//
// 此方法不按域、路径或过期时间筛选，同名值顺序不定。为具体请求选择 Cookie 请用 [Jar.Cookies]。
func (j *Jar) Get(key string) string {
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, v := range j.entries {
		for _, vv := range v {
			if key == vv.Name {
				return vv.Value
			}
		}
	}
	return ""
}

// Entries 返回按站点和条目标识组织的内部映射，修改映射会影响原容器。读取和修改时应排除并发访问。
func (j *Jar) Entries() map[string]map[string]Entry {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.entries
}

// SetEntries 用调用方提供的映射替换记录，nil 清空容器。此后不应并发修改传入的映射。
func (j *Jar) SetEntries(entries map[string]map[string]Entry) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if entries == nil {
		entries = make(map[string]map[string]Entry)
	}
	j.entries = entries
}

// JsonSerialize 将内部记录序列化为 JSON，编码失败返回错误。输出含会话明文，须安全保存。
func (j *Jar) JsonSerialize() ([]byte, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	return json.Marshal(j.entries)
}

// JsonDeserialize 从可信 JSON 对象恢复内部记录，解析失败时返回错误并保留原数据。JSON null 不是对象，会被拒绝。
func (j *Jar) JsonDeserialize(data []byte) error {
	entries := make(map[string]map[string]Entry, 0)
	err := json.Unmarshal(data, &entries)
	if err != nil {
		return err
	}
	if entries == nil {
		return errors.New("会话记录必须是 JSON 对象")
	}
	j.SetEntries(entries)
	return nil
}
