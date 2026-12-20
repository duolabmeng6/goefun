package voice

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Sample 指向有权使用的本地参考音频。MIMEType 为空时按 .wav 或 .mp3 扩展名判断。
type Sample struct {
	Path     string
	MIMEType string
}

// DataURI 将不超过 32 MiB 的非空 MP3 或 WAV 样本编码为 data URI。结果包含完整录音，请勿写入日志。
// 使用文件扩展名或声明的 MIME 类型，不对音频解码。
func (s Sample) DataURI() (string, error) {
	mime := strings.ToLower(s.MIMEType)
	if mime == "" {
		switch strings.ToLower(filepath.Ext(s.Path)) {
		case ".mp3":
			mime = "audio/mpeg"
		case ".wav":
			mime = "audio/wav"
		}
	}
	switch mime {
	case "audio/x-wav":
		mime = "audio/wav"
	case "audio/wav", "audio/mpeg", "audio/mp3":
	default:
		return "", fmt.Errorf("%w，音频样本须为 MP3 或 WAV", ErrConfig)
	}
	f, err := os.Open(s.Path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	const limit = 32 << 20
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return "", err
	}
	if len(data) == 0 || len(data) > limit {
		return "", fmt.Errorf("%w，样本为空或超过 32 MiB", ErrConfig)
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}
