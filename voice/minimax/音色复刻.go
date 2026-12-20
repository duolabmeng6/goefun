package minimax

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/duolabmeng6/goefun/v3/internal/voiceapi"
	"github.com/duolabmeng6/goefun/v3/voice"
)

const (
	// CloneAudio 是 MiniMax 复刻录音的上传用途。
	CloneAudio = "voice_clone"
	// PromptAudio 是提示录音的上传用途。
	PromptAudio = "prompt_audio"
)

// Cloner 提供快速复刻和试听。请仅使用本人录音或有明确授权的样本。
type Cloner struct {
	api  *voiceapi.Client
	path string
}

// CloneResult 保存已创建的音色、文件 ID 和可选的临时试听地址，RawResponse 可能包含签名信息。
type CloneResult struct {
	Model        string
	VoiceID      string
	FileID       any
	DemoAudioURL string
	RawResponse  map[string]any
}

// NewCloner 创建独立的快速复刻客户端，默认密钥来自 MINIMAX_KEY2，单次请求默认超时 120 秒。
// 用于 [Cloner.Upload]、[Cloner.Clone] 和 [Cloner.CloneFromFile]。需要直接合成试听时用 [NewCloned]。
func NewCloner(cfg voice.Config) (*Cloner, error) {
	if cfg.Timeout == 0 {
		cfg.Timeout = 2 * time.Minute
	}
	api, err := voiceapi.New(cfg, voiceapi.Service{URL: BaseURL, Env: "MINIMAX_KEY2", Path: "/voice_clone"})
	if err != nil {
		return nil, err
	}
	c := &Cloner{api: api}
	if _, err = c.params(nil); err != nil {
		return nil, err
	}
	return c, nil
}

// NewCloned 绑定授权样本的本地路径，返回可注册为角色的试听引擎。实际读取和上传发生在每次 Speak 调用时。
// 仅使用 sample.Path，格式按扩展名判断。音色已存在时请改用 [New] 指定 voice，避免重复创建。
func NewCloned(cfg voice.Config, sample voice.Sample) (*Cloner, error) {
	c, err := NewCloner(cfg)
	if err != nil {
		return nil, err
	}
	if err = checkPath(sample.Path); err != nil {
		return nil, err
	}
	c.path = sample.Path
	return c, nil
}

// checkPath 只允许 MiniMax 支持的录音扩展名。
func checkPath(path string) error {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3", ".wav", ".m4a":
		return nil
	default:
		return fmt.Errorf("%w，复刻音频须为 MP3、M4A 或 WAV", voice.ErrConfig)
	}
}

type upload struct {
	data    *bytes.Buffer
	headers http.Header
}

// prepare 读取待上传文件且暂不联网。两份音频都检查成功后才能开始上传。
func prepare(path, purpose string) (upload, error) {
	if err := checkPath(path); err != nil {
		return upload{}, err
	}
	if purpose != CloneAudio && purpose != PromptAudio {
		return upload{}, fmt.Errorf("%w，未知上传用途", voice.ErrConfig)
	}
	buf, h, err := voiceapi.Form(path, purpose, 20<<20)
	return upload{buf, h}, err
}

// post 请求复刻相关的 JSON 接口，保留大整数文件编号并检查厂商状态码。
func (c *Cloner) post(ctx context.Context, path string, body any, headers http.Header) (map[string]any, error) {
	resp, err := c.api.Request(ctx, path, body, headers)
	if err != nil {
		return nil, err
	}
	b, err := voiceapi.Read(resp)
	if err != nil {
		return nil, err
	}
	var s status
	if json.Unmarshal(b, &s) != nil || bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		return nil, fmt.Errorf("%w，复刻响应格式错误", voice.ErrProvider)
	}
	if err := s.check(); err != nil {
		return nil, err
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var r map[string]any
	if err = d.Decode(&r); err != nil {
		return nil, fmt.Errorf("%w，复刻响应解码失败", voice.ErrProvider)
	}
	return r, nil
}

// upload 发送已检查的样本，返回厂商文件编号。
func (c *Cloner) upload(ctx context.Context, form upload) (any, error) {
	r, err := c.post(ctx, "/files/upload", form.data, form.headers)
	if err != nil {
		return nil, err
	}
	file, _ := r["file"].(map[string]any)
	id := file["file_id"]
	if !validFileID(id) {
		return nil, fmt.Errorf("%w，上传结果缺少文件 ID", voice.ErrProvider)
	}
	return id, nil
}

// Upload 上传一份不超过 20 MiB 的录音。purpose 选择 [CloneAudio] 或 [PromptAudio]，返回字符串或 json.Number 类型的文件 ID。
func (c *Cloner) Upload(ctx context.Context, path, purpose string) (any, error) {
	form, err := prepare(path, purpose)
	if err != nil {
		return nil, err
	}
	return c.upload(ctx, form)
}

// BuildPayload 根据已上传文件的 ID 在本地构造复刻请求。未指定 voice_id 时每次生成新 ID。
// 试听文本最多 1000 个 Unicode 码点。已上传的提示录音通过 clone_prompt 传入 [ClonePrompt]。
func (c *Cloner) BuildPayload(fileID any, text string, opts ...voice.Options) (map[string]any, error) {
	p, err := c.params(opts)
	if err != nil {
		return nil, err
	}
	if !validFileID(fileID) || p.PromptPath != "" {
		return nil, fmt.Errorf("%w，请提供已上传的文件 ID，提示录音使用 clone_prompt", voice.ErrConfig)
	}
	return p.payload(fileID, text)
}

// createVoice 提交一次快速复刻请求，兼容顶层和 data 下的试听链接。
func (c *Cloner) createVoice(ctx context.Context, p map[string]any) (*CloneResult, error) {
	start := time.Now()
	r, err := c.post(ctx, "/voice_clone", p, nil)
	if err != nil {
		return nil, err
	}
	r["elapsed_ms"] = float64(time.Since(start).Microseconds()) / 1000
	result := &CloneResult{Model: p["model"].(string), VoiceID: p["voice_id"].(string), FileID: p["file_id"], RawResponse: r}
	data, _ := r["data"].(map[string]any)
	for _, src := range []map[string]any{r, data} {
		for _, key := range []string{"demo_audio", "demo_audio_url", "preview_audio", "audio_file"} {
			if link, ok := src[key].(string); ok && link != "" {
				result.DemoAudioURL = link
				return result, nil
			}
		}
	}
	return result, nil
}

// Clone 使用已上传的文件 ID 创建远程音色并返回试听地址，不自动下载或重试。
func (c *Cloner) Clone(ctx context.Context, fileID any, text string, opts ...voice.Options) (*CloneResult, error) {
	p, err := c.BuildPayload(fileID, text, opts...)
	if err != nil {
		return nil, err
	}
	return c.createVoice(ctx, p)
}

// CloneFromFile 上传本地样本并创建远程音色，返回试听地址。需要提示录音时同时提供 prompt_sample 文件路径和 prompt_text 原文。
// 调用失败前已完成的上传不会自动撤回。复刻可能计费，请妥善保存音色 ID。
func (c *Cloner) CloneFromFile(ctx context.Context, path, text string, opts ...voice.Options) (*CloneResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	params, err := c.params(opts)
	if err != nil {
		return nil, err
	}
	p, err := params.payload(nil, text)
	if err != nil {
		return nil, err
	}
	main, err := prepare(path, CloneAudio)
	if err != nil {
		return nil, err
	}
	var prompt upload
	if params.PromptPath != "" {
		prompt, err = prepare(params.PromptPath, PromptAudio)
		if err != nil {
			return nil, err
		}
	}
	p["file_id"], err = c.upload(ctx, main)
	if err != nil {
		return nil, err
	}
	if params.PromptPath != "" {
		id, err := c.upload(ctx, prompt)
		if err != nil {
			return nil, err
		}
		p["clone_prompt"] = ClonePrompt{Audio: id, Text: params.PromptText}
	}
	return c.createVoice(ctx, p)
}

// Speak 上传绑定的样本，创建一个远程音色并下载试听音频。每次都会发起复刻，不经过 T2A。
// 如需在下载失败时保留创建结果，请用 [Cloner.CloneFromFile] 分步处理。
func (c *Cloner) Speak(ctx context.Context, text string, opts ...voice.Options) (*voice.Speech, error) {
	if c.path == "" {
		return nil, fmt.Errorf("%w，请使用 NewCloned 指定录音", voice.ErrConfig)
	}
	start := time.Now()
	r, err := c.CloneFromFile(ctx, c.path, text, opts...)
	if err != nil {
		return nil, err
	}
	if r.DemoAudioURL == "" {
		return nil, fmt.Errorf("%w，复刻音色 %s 未返回试听链接", voice.ErrProvider, r.VoiceID)
	}
	audio, err := c.api.Download(ctx, r.DemoAudioURL)
	if err != nil {
		return nil, fmt.Errorf("下载音色 %s 试听失败，%w", r.VoiceID, err)
	}
	return c.api.Result("MinimaxVoiceClone", text, audio, start, map[string]any{"model": r.Model, "voice_id": r.VoiceID}, map[string]any{
		"endpoint": "voice_clone", "voice_id": r.VoiceID, "file_id": r.FileID, "demo_audio_url": r.DemoAudioURL, "raw_response": r.RawResponse,
	}), nil
}
