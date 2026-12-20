package voiceapi

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/duolabmeng6/goefun/v2/voice"
)

// Stream 按 SSE 事件解码并立即写出音频，遇到 [DONE] 或写入错误后停止，始终关闭响应体。
// 接受用空行分隔的多行事件，也接受厂商连续发送的完整单行 JSON。单个事件最多 16 MiB。
func Stream(resp *http.Response, dst io.Writer, decode func([]byte) ([]byte, error)) error {
	defer resp.Body.Close()
	if dst == nil {
		return fmt.Errorf("%w，缺少流式输出", voice.ErrConfig)
	}
	const limit = 16 << 20
	scan := bufio.NewScanner(resp.Body)
	scan.Buffer(make([]byte, 32<<10), limit)
	var data []byte
	wrote := false
	flush := func() error {
		if len(bytes.TrimSpace(data)) == 0 {
			data = data[:0]
			return nil
		}
		if bytes.TrimSpace(data)[0] != '{' {
			return fmt.Errorf("%w，流式事件需要 JSON 对象", voice.ErrProvider)
		}
		audio, err := decode(data)
		data = data[:0]
		if err != nil {
			return err
		}
		if len(audio) == 0 {
			return nil
		}
		n, err := dst.Write(audio)
		if err != nil {
			return err
		}
		if n != len(audio) {
			return io.ErrShortWrite
		}
		wrote = true
		return nil
	}
	for scan.Scan() {
		line := bytes.TrimSpace(scan.Bytes())
		if len(line) == 0 {
			if err := flush(); err != nil {
				return err
			}
			continue
		}
		if !bytes.HasPrefix(line, []byte("data:")) {
			continue
		}
		part := bytes.TrimSpace(line[len("data:"):])
		if bytes.Equal(part, []byte("[DONE]")) {
			break
		}
		if len(data)+len(part)+1 > limit {
			return fmt.Errorf("%w，流式事件超过 16 MiB", voice.ErrProvider)
		}
		data = append(data, part...)
		data = append(data, '\n')
		if len(part) > 0 && part[len(part)-1] == '}' && json.Valid(data) {
			if err := flush(); err != nil {
				return err
			}
		}
	}
	if err := scan.Err(); err != nil {
		return fmt.Errorf("%w，读取流式事件失败 %w", voice.ErrProvider, err)
	}
	if err := flush(); err != nil {
		return err
	}
	if !wrote {
		return fmt.Errorf("%w，流中没有音频", voice.ErrProvider)
	}
	return nil
}
