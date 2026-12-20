package voice

import (
	"fmt"
	"os"
	"path/filepath"
)

// Speech 保存一次合成的原文、完整音频和厂商元数据。元数据可能包含原文和请求参数，按敏感内容处理。
type Speech struct {
	Text     string
	Audio    []byte
	Metadata map[string]any
}

// Save 将原始音频保存到 path，自动创建父目录。写完临时文件后替换目标，已有文件会被覆盖。
// 不按扩展名转码。新文件使用权限 0600，重命名的原子性取决于操作系统。
func (s *Speech) Save(path string) error {
	if s == nil || len(s.Audio) == 0 || path == "" {
		return fmt.Errorf("%w，路径和音频均不能为空", ErrConfig)
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".voice-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	_, writeErr := f.Write(s.Audio)
	if err = f.Close(); writeErr != nil {
		return writeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// E保存 保存原始音频，写完后替换已有文件，参见 [Speech.Save]。
func (s *Speech) E保存(路径 string) error { return s.Save(路径) }
