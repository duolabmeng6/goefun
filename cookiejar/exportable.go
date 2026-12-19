package cookiejar

import (
	"encoding/json"
)

// Entry 是内部 entry 类型的导出别名，便于外部直接访问 Cookie 条目。
type Entry = entry

// Get 遍历内部记录，返回遇到的第一个同名值，找不到时返回空串。
//
// 此方法不按域、路径或过期时间筛选，同名值顺序不定。应在没有并发写入时调用。为具体请求选择 Cookie 请用 [Jar.Cookies]。
func (j *Jar) Get(key string) string {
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
	return j.entries
}

// SetEntries 直接以调用方提供的非 nil 映射替换所有记录，不复制也不加锁。请在没有其他访问时使用。
func (j *Jar) SetEntries(entries map[string]map[string]Entry) {
	j.entries = entries
}

// JsonSerialize 将内部记录序列化为 JSON，编码失败返回错误。输出含会话明文，须安全保存并避免与其他操作并发执行。
func (j *Jar) JsonSerialize() ([]byte, error) {
	return json.Marshal(j.Entries())
}

// JsonDeserialize 从可信 JSON 对象恢复内部记录，解析失败时返回错误并保留原数据。请避免并发使用或传入 JSON null。
func (j *Jar) JsonDeserialize(data []byte) error {
	entries := make(map[string]map[string]Entry, 0)
	err := json.Unmarshal(data, &entries)
	if err != nil {
		return err
	}
	j.SetEntries(entries)
	return nil
}
