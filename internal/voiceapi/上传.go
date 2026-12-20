package voiceapi

import (
	"bytes"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"

	"github.com/duolabmeng6/goefun/v2/voice"
)

// Form 在本地准备含 purpose 和 file 的音频表单。仅读取指定上限内的非空普通文件，避免在参数错误时上传。
// 可选的收集器同时接收录音原始字节，便于按所上传的同一份内容计算标识。
func Form(path, purpose string, limit int64, collectors ...io.Writer) (*bytes.Buffer, http.Header, error) {
	name := filepath.Base(path)
	if strings.ContainsAny(name, "\r\n") || limit <= 0 {
		return nil, nil, fmt.Errorf("%w，录音文件名或大小限制无效", voice.ErrConfig)
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, nil, err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > limit {
		return nil, nil, fmt.Errorf("%w，录音须是非空普通文件且不超过 %d 字节", voice.ErrConfig, limit)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if err = mw.WriteField("purpose", purpose); err != nil {
		return nil, nil, err
	}
	mt := mime.TypeByExtension(strings.ToLower(filepath.Ext(name)))
	if mt == "" {
		mt = "application/octet-stream"
	}
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", mime.FormatMediaType("form-data", map[string]string{"name": "file", "filename": name}))
	h.Set("Content-Type", mt)
	part, err := mw.CreatePart(h)
	if err != nil {
		return nil, nil, err
	}
	if len(collectors) > 0 {
		for _, w := range collectors {
			if w == nil {
				return nil, nil, fmt.Errorf("%w，无效的音频收集器", voice.ErrConfig)
			}
		}
		part = io.MultiWriter(append([]io.Writer{part}, collectors...)...)
	}
	n, err := io.Copy(part, io.LimitReader(f, info.Size()+1))
	if err != nil {
		return nil, nil, err
	}
	if n != info.Size() {
		return nil, nil, fmt.Errorf("%w，读取时录音大小发生变化", voice.ErrConfig)
	}
	if err = mw.Close(); err != nil {
		return nil, nil, err
	}
	return &buf, http.Header{"Content-Type": {mw.FormDataContentType()}}, nil
}
