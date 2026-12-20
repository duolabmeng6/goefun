package cosyvoice

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/duolabmeng6/goefun/v3/internal/voiceapi"
	"github.com/duolabmeng6/goefun/v3/voice"
)

const (
	CloneModel      = "cosyvoice-v3.5-flash"
	EnrollmentModel = "voice-enrollment"
	customization   = "/services/audio/tts/customization"
)

// Cloner 在一个百炼地域管理复刻音色，创建和合成必须使用同一目标模型。
type Cloner struct {
	api   *voiceapi.Client
	model string
}

// CloneOptions 控制音色创建。Prefix 为空时按模型及样本生成。预处理开关为 nil 时使用服务默认值。
type CloneOptions struct {
	Prefix               string
	LanguageHints        []string
	MaxPromptAudioLength float64
	EnablePreprocess     *bool
}

// VoiceInfo 包含音色标识、当前部署状态和可选的来源地址。来源地址可能含临时签名。
type VoiceInfo struct {
	VoiceID      string `json:"voice_id"`
	Status       string `json:"status"`
	TargetModel  string `json:"target_model"`
	ResourceLink string `json:"resource_link"`
	RequestID    string `json:"request_id"`
	Created      string `json:"gmt_create"`
	Modified     string `json:"gmt_modified"`
}

// CloneResult 描述本次创建或复用的音色，音频地址和请求编号可能含敏感信息。
type CloneResult struct {
	VoiceID, RequestID, TargetModel, Prefix, AudioURL, Status string
	Reused                                                    bool
}

type reply struct {
	RequestID string `json:"request_id"`
	Output    struct {
		VoiceInfo
		List []VoiceInfo `json:"voice_list"`
	}
}

// NewCloner 创建百炼复刻客户端，默认取 DASHSCOPE_API_KEY，单次请求默认超时 120 秒。
// 目标模型默认为 [CloneModel]，可通过 cfg.Options 的 model 修改。音色编号由复刻结果决定。
func NewCloner(cfg voice.Config) (*Cloner, error) {
	if cfg.Timeout == 0 {
		cfg.Timeout = 2 * time.Minute
	}
	api, err := voiceapi.New(cfg, voiceapi.Service{URL: BaseURL, Path: customization, Env: "DASHSCOPE_API_KEY"})
	if err != nil {
		return nil, err
	}
	p := params{Model: CloneModel}
	if err = api.Apply(&p); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.Model) == "" || p.Voice != "" {
		return nil, fmt.Errorf("%w，请指定复刻目标模型并移除预设音色", voice.ErrConfig)
	}
	return &Cloner{api: api, model: p.Model}, nil
}

// validPrefix 限制前缀为一到十个小写英文字母或数字。
func validPrefix(prefix string) bool {
	if prefix == "" || len(prefix) > 10 {
		return false
	}
	for _, r := range prefix {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// validURL 检查将交给百炼读取的样本地址，避免传入带账号密码或片段的地址。
func validURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Hostname() != "" && u.User == nil && u.Fragment == "" && (u.Scheme == "https" || u.Scheme == "http")
}

// validateClone 在查找或上传前检查复刻选项，避免为无效参数上传用户录音。
func validateClone(opts CloneOptions) error {
	if !validPrefix(opts.Prefix) || opts.MaxPromptAudioLength < 0 || math.IsNaN(opts.MaxPromptAudioLength) || math.IsInf(opts.MaxPromptAudioLength, 0) {
		return fmt.Errorf("%w，前缀应为 1 至 10 个小写字母或数字，样本时长不能为负数", voice.ErrConfig)
	}
	for _, s := range opts.LanguageHints {
		if strings.TrimSpace(s) == "" {
			return fmt.Errorf("%w，语言提示不能为空", voice.ErrConfig)
		}
	}

	return nil
}

// BuildPayload 按音频地址生成创建请求，不访问网络。默认前缀与 voice_hub 相同，仅用于查找已有音色。
func (c *Cloner) BuildPayload(audioURL string, opts CloneOptions) (map[string]any, error) {
	if !validURL(audioURL) {
		return nil, fmt.Errorf("%w，样本需要有效的 HTTP 或 HTTPS 地址", voice.ErrConfig)
	}
	if opts.Prefix == "" {
		// 这个短标识只用于匹配旧记录，不能用于身份或内容校验。
		sum := md5.Sum([]byte(c.model + ":" + audioURL))
		opts.Prefix = fmt.Sprintf("vh%x", sum[:4])
	}
	if err := validateClone(opts); err != nil {
		return nil, err
	}
	in := map[string]any{"action": "create_voice", "target_model": c.model, "prefix": opts.Prefix, "url": audioURL}
	if opts.LanguageHints != nil {
		in["language_hints"] = append([]string{}, opts.LanguageHints...)
	}
	if opts.MaxPromptAudioLength > 0 {
		in["max_prompt_audio_length"] = opts.MaxPromptAudioLength
	}
	if opts.EnablePreprocess != nil {
		in["enable_preprocess"] = *opts.EnablePreprocess
	}
	return map[string]any{"model": EnrollmentModel, "input": in}, nil
}

// request 解析管理服务响应，不在错误中携带响应正文、语音网址或样本信息。
func (c *Cloner) request(ctx context.Context, path string, body any, headers http.Header, dst any) error {
	resp, err := c.api.Request(ctx, path, body, headers)
	if err != nil {
		return err
	}
	b, err := voiceapi.Read(resp)
	if err != nil {
		return err
	}
	var status struct{ Code string }
	if json.Unmarshal(b, &status) != nil || status.Code != "" || json.Unmarshal(b, dst) != nil {
		return fmt.Errorf("%w，百炼音色管理失败，错误码 %.80q", voice.ErrProvider, status.Code)
	}
	return nil
}

// enroll 将音色管理操作发送至百炼。不会自动重试可能消耗配额的请求。
func (c *Cloner) enroll(ctx context.Context, input map[string]any) (reply, error) {
	var r reply
	err := c.request(ctx, customization, map[string]any{"model": EnrollmentModel, "input": input}, nil, &r)
	return r, err
}

// Create 从已获授权且百炼可访问的音频地址创建远程音色。每次调用都会请求创建，可能消耗配额。
// 创建后的音色需要等待部署完成。请妥善保存返回的编号，避免重复创建。
func (c *Cloner) Create(ctx context.Context, audioURL string, opts CloneOptions) (*CloneResult, error) {
	p, err := c.BuildPayload(audioURL, opts)
	if err != nil {
		return nil, err
	}
	in := p["input"].(map[string]any)
	r, err := c.enroll(ctx, in)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(r.Output.VoiceID) == "" {
		return nil, fmt.Errorf("%w，创建响应缺少音色编号", voice.ErrProvider)
	}
	return &CloneResult{VoiceID: r.Output.VoiceID, RequestID: r.RequestID, TargetModel: c.model, Prefix: in["prefix"].(string), AudioURL: audioURL, Status: r.Output.Status}, nil
}

// Query 查询指定音色的部署状态。状态 OK 表示已可合成，DEPLOYING 表示仍在部署。
func (c *Cloner) Query(ctx context.Context, id string) (*VoiceInfo, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w，音色编号不能为空", voice.ErrConfig)
	}
	r, err := c.enroll(ctx, map[string]any{"action": "query_voice", "voice_id": id})
	if err != nil {
		return nil, err
	}
	info := r.Output.VoiceInfo
	if info.Status == "" || info.VoiceID != "" && info.VoiceID != id {
		return nil, fmt.Errorf("%w，音色状态或编号无效", voice.ErrProvider)
	}
	info.VoiceID = id
	if r.RequestID != "" {
		info.RequestID = r.RequestID
	}
	return &info, nil
}

// List 按前缀分页查询音色。前缀为空时查询全部，页码从 0 开始，每页 1 到 1000 条，传 0 时使用 10 条。
func (c *Cloner) List(ctx context.Context, prefix string, pageIndex, pageSize int) ([]VoiceInfo, error) {
	if pageIndex < 0 || pageSize < 0 || pageSize > 1000 || prefix != "" && !validPrefix(prefix) {
		return nil, fmt.Errorf("%w，分页参数或前缀无效", voice.ErrConfig)
	}
	if pageSize == 0 {
		pageSize = 10
	}
	in := map[string]any{"action": "list_voice", "page_index": pageIndex, "page_size": pageSize}
	if prefix != "" {
		in["prefix"] = prefix
	}
	r, err := c.enroll(ctx, in)
	if err != nil {
		return nil, err
	}
	if r.Output.List == nil {
		return nil, fmt.Errorf("%w，响应缺少音色列表", voice.ErrProvider)
	}
	return r.Output.List, nil
}

// Delete 请求永久删除指定的远程音色，返回服务请求编号。请先确认不再有角色使用它。
func (c *Cloner) Delete(ctx context.Context, id string) (string, error) {
	if strings.TrimSpace(id) == "" {
		return "", fmt.Errorf("%w，音色编号不能为空", voice.ErrConfig)
	}
	r, err := c.enroll(ctx, map[string]any{"action": "delete_voice", "voice_id": id})
	if err != nil {
		return "", err
	}
	if r.RequestID == "" {
		return "", fmt.Errorf("%w，删除响应缺少请求编号，请查询音色状态", voice.ErrProvider)
	}
	return r.RequestID, nil
}

// Wait 立即查询音色，再按间隔轮询。零值使用 30 次、间隔 10 秒。可用 ctx 提前结束等待。
// 部署失败或次数耗尽时返回最近的音色状态和错误。超出次数后不再休眠。
func (c *Cloner) Wait(ctx context.Context, id string, attempts int, interval time.Duration) (*VoiceInfo, error) {
	if attempts < 0 || interval < 0 {
		return nil, fmt.Errorf("%w，轮询次数和间隔不能为负", voice.ErrConfig)
	}
	if attempts == 0 {
		attempts = 30
	}
	if interval == 0 {
		interval = 10 * time.Second
	}
	for {
		info, err := c.Query(ctx, id)
		if err != nil {
			return nil, err
		}
		switch info.Status {
		case "OK":
			return info, nil
		case "UNDEPLOYED", "FAILED":
			return info, fmt.Errorf("%w，音色部署失败", voice.ErrProvider)
		}
		attempts--
		if attempts == 0 {
			return info, fmt.Errorf("%w，已达到查询次数上限", voice.ErrProvider)
		}
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return info, ctx.Err()
		case <-timer.C:
		}
	}
}
