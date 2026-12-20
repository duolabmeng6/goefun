package cosyvoice

import (
	"bytes"
	"context"
	"crypto/md5"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/duolabmeng6/goefun/v3/internal/voiceapi"
	"github.com/duolabmeng6/goefun/v3/voice"
)

// CloneRequest 指定一份授权录音和查找条件。FilePath 和 AudioURL 必须二选一。
// ReusableStatuses 为 nil 时复用 OK 或 DEPLOYING。等待选项只在 [NewCloned] 中生效。
type CloneRequest struct {
	FilePath, AudioURL string
	Options            CloneOptions
	Purpose            string
	ReusableStatuses   []string
	SkipWait           bool
	MaxAttempts        int
	PollInterval       time.Duration
}

// UploadedFile 保存百炼文件信息。URL 可能带临时签名，请避免记录。
type UploadedFile struct {
	FileID    string `json:"file_id"`
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	MD5       string `json:"md5"`
	URL       string `json:"url"`
	RequestID string `json:"request_id"`
}

type sampleForm struct {
	data    *bytes.Buffer
	headers http.Header
	prefix  string
}

// prepareFile 在读取文件的同一遍计算兼容前缀，避免命名和实际上传使用不同版本的文件。
func (c *Cloner) prepareFile(filePath, purpose string) (sampleForm, error) {
	if purpose == "" {
		purpose = "fine-tune"
	}
	if strings.TrimSpace(purpose) == "" || strings.ContainsAny(purpose, "\r\n") {
		return sampleForm{}, fmt.Errorf("%w，上传用途无效", voice.ErrConfig)
	}
	digest := md5.New()
	_, _ = digest.Write([]byte(c.model + ":"))
	data, h, err := voiceapi.Form(filePath, purpose, 32<<20, digest)
	if err != nil {
		return sampleForm{}, err
	}
	return sampleForm{data: data, headers: h, prefix: fmt.Sprintf("vh%x", digest.Sum(nil)[:4])}, nil
}

// upload 先提交文件，再按服务返回的文件编号获取访问地址。
func (c *Cloner) upload(ctx context.Context, form sampleForm) (*UploadedFile, error) {
	var post struct {
		RequestID string `json:"request_id"`
		Data      struct {
			Files  []UploadedFile `json:"uploaded_files"`
			Failed []any          `json:"failed_uploads"`
		}
	}
	if err := c.request(ctx, "/files", form.data, form.headers, &post); err != nil {
		return nil, err
	}
	if len(post.Data.Failed) > 0 || len(post.Data.Files) != 1 {
		return nil, fmt.Errorf("%w，录音上传未成功", voice.ErrProvider)
	}
	f := post.Data.Files[0]
	if strings.TrimSpace(f.FileID) == "" || f.FileID == "." || f.FileID == ".." || strings.ContainsAny(f.FileID, "/\\") || f.Name == "" {
		return nil, fmt.Errorf("%w，录音上传响应无效", voice.ErrProvider)
	}
	var get struct {
		Data      UploadedFile
		RequestID string `json:"request_id"`
	}
	if err := c.request(ctx, "/files/"+url.PathEscape(f.FileID), nil, nil, &get); err != nil {
		return nil, err
	}
	if get.Data.FileID != "" && get.Data.FileID != f.FileID || !validURL(get.Data.URL) {
		return nil, fmt.Errorf("%w，录音地址或编号无效", voice.ErrProvider)
	}
	result := get.Data
	result.Name, result.FileID, result.RequestID = f.Name, f.FileID, post.RequestID
	if result.RequestID == "" {
		result.RequestID = get.RequestID
	}
	return &result, nil
}

// Upload 上传单个不超过 32 MiB 的非空普通文件，返回文件编号和临时地址。purpose 留空时使用 fine-tune。
// 上传会将录音传给百炼。若希望先检查已有音色，请使用 [Cloner.GetOrCreate]。
func (c *Cloner) Upload(ctx context.Context, filePath, purpose string) (*UploadedFile, error) {
	form, err := c.prepareFile(filePath, purpose)
	if err != nil {
		return nil, err
	}
	return c.upload(ctx, form)
}

// find 从分页列表中选取模型、地址和状态匹配的音色。只有列举成功且无匹配时才允许创建。
func (c *Cloner) find(ctx context.Context, prefix, audioURL string, statuses []string) (*CloneResult, error) {
	if statuses == nil {
		statuses = []string{"OK", "DEPLOYING"}
	}
	const size = 1000
	previous := ""
	for page := 0; ; page++ {
		list, err := c.List(ctx, prefix, page, size)
		if err != nil {
			return nil, err
		}
		for _, row := range list {
			if strings.TrimSpace(row.VoiceID) == "" || row.Status == "" {
				return nil, fmt.Errorf("%w，音色列表缺少编号或状态", voice.ErrProvider)
			}
			if row.TargetModel != "" && row.TargetModel != c.model || audioURL != "" && row.ResourceLink != "" && row.ResourceLink != audioURL {
				continue
			}
			for _, status := range statuses {
				if row.Status == status {
					link := audioURL
					if link == "" {
						link = row.ResourceLink
					}
					return &CloneResult{VoiceID: row.VoiceID, RequestID: row.RequestID, TargetModel: c.model, Status: status, Prefix: prefix, AudioURL: link, Reused: true}, nil
				}
			}
		}
		if len(list) < size {
			return nil, nil
		}
		if list[0].VoiceID == previous {
			return nil, fmt.Errorf("%w，音色分页重复", voice.ErrProvider)
		}
		previous = list[0].VoiceID
	}
}

// GetOrCreate 按前缀和目标模型查找可复用的音色，未命中时才上传本地文件并请求复刻。
// 省略前缀时按模型和文件内容或 URL 生成。仅返回创建或复用结果，不等待部署。
func (c *Cloner) GetOrCreate(ctx context.Context, req CloneRequest) (*CloneResult, error) {
	if (req.FilePath == "") == (req.AudioURL == "") {
		return nil, fmt.Errorf("%w，请指定一份本地录音或一个音频地址", voice.ErrConfig)
	}
	opts := req.Options
	var form sampleForm
	if req.AudioURL != "" {
		p, err := c.BuildPayload(req.AudioURL, opts)
		if err != nil {
			return nil, err
		}
		opts.Prefix = p["input"].(map[string]any)["prefix"].(string)
	} else if opts.Prefix == "" {
		var err error
		form, err = c.prepareFile(req.FilePath, req.Purpose)
		if err != nil {
			return nil, err
		}
		opts.Prefix = form.prefix
	}
	if err := validateClone(opts); err != nil {
		return nil, err
	}
	result, err := c.find(ctx, opts.Prefix, req.AudioURL, req.ReusableStatuses)
	if err != nil || result != nil {
		return result, err
	}
	if req.FilePath != "" {
		if form.data == nil {
			form, err = c.prepareFile(req.FilePath, req.Purpose)
			if err != nil {
				return nil, err
			}
		}
		file, err := c.upload(ctx, form)
		if err != nil {
			return nil, err
		}
		req.AudioURL = file.URL
	}
	return c.Create(ctx, req.AudioURL, opts)
}

// TTS 将已创建的音色绑定为 HTTP 合成器，不会上传或等待部署。只有编号时可传 CloneResult{VoiceID: id}。
// 目标模型必须与 [NewCloner] 的设置一致。绑定的音色和模型未被单次覆盖时，结果元数据含 voice_result。
func (c *Cloner) TTS(result CloneResult) (*TTS, error) {
	if strings.TrimSpace(result.VoiceID) == "" || result.TargetModel != "" && result.TargetModel != c.model {
		return nil, fmt.Errorf("%w，音色编号或目标模型无效", voice.ErrConfig)
	}
	result.TargetModel = c.model
	t := &TTS{api: c.api, clone: &result}
	p, err := t.BuildPayload("检查")
	if err != nil {
		return nil, err
	}
	if _, err = httpBody(p); err != nil {
		return nil, err
	}
	return t, nil
}

// NewCloned 复用或创建授权音色，默认等待部署完成并返回合成器和复刻结果。
// 如果创建后等待失败，仍返回包含音色编号的结果，可稍后继续查询。不会自动删除远程资源。
func NewCloned(ctx context.Context, cfg voice.Config, req CloneRequest) (*TTS, *CloneResult, error) {
	c, err := NewCloner(cfg)
	if err != nil {
		return nil, nil, err
	}
	if req.MaxAttempts < 0 || req.PollInterval < 0 {
		return nil, nil, fmt.Errorf("%w，轮询参数无效", voice.ErrConfig)
	}
	// 在可能计费的远程操作前检查合成选项。
	if _, err = c.TTS(CloneResult{VoiceID: "check"}); err != nil {
		return nil, nil, err
	}
	result, err := c.GetOrCreate(ctx, req)
	if err != nil {
		return nil, nil, err
	}
	if !req.SkipWait {
		info, err := c.Wait(ctx, result.VoiceID, req.MaxAttempts, req.PollInterval)
		if info != nil {
			result.Status = info.Status
		}
		if err != nil {
			return nil, result, err
		}
		if info.TargetModel != "" && info.TargetModel != result.TargetModel {
			return nil, result, fmt.Errorf("%w，音色部署的目标模型不匹配", voice.ErrProvider)
		}
	}
	t, err := c.TTS(*result)
	return t, result, err
}
