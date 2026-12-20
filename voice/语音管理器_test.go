package voice_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"github.com/duolabmeng6/goefun/v2/voice"
)

// marked 用可识别的字节标记角色，测试路由时不依赖真实语音账号。
func marked(prefix string) voice.EngineFunc {
	return func(ctx context.Context, text string, opts ...voice.Options) (*voice.Speech, error) {
		suffix := ""
		for _, m := range opts {
			if s, ok := m["suffix"].(string); ok {
				suffix = s
			}
		}
		return &voice.Speech{Text: text, Audio: []byte(prefix + ":" + text + suffix), Metadata: map[string]any{"role": prefix}}, nil
	}
}

// TestNew语音管理器 验证默认选择、名字快照、绑定和同名替换。
func TestNew语音管理器(t *testing.T) {
	c, ctx := voice.New语音管理器(), context.Background()
	if _, err := c.Speak(ctx, "空"); !errors.Is(err, voice.ErrNoDefaultSpeaker) || c.DefaultName() != "" {
		t.Fatal(err)
	}
	if err := c.E添加角色("  旁白  ", marked("甲")); err != nil {
		t.Fatal(err)
	}
	if err := c.AddSpeaker("主角", marked("乙")); err != nil {
		t.Fatal(err)
	}
	if c.E取默认角色() != "旁白" {
		t.Fatal(c.DefaultName())
	}
	got, err := c.E合成(ctx, "你好", voice.Options{"suffix": "！"})
	if err != nil || got.Text != "你好" || string(got.Audio) != "甲:你好！" || got.Metadata["role"] != "甲" {
		t.Fatal(got, err)
	}
	old := c.E取角色(" 主角 ")
	if err := c.AddSpeaker("主角", marked("丙"), true); err != nil {
		t.Fatal(err)
	}
	b, err := old.Bytes(ctx, "话")
	if err != nil || string(b) != "乙:话" {
		t.Fatal(string(b), err)
	}
	b, err = c.E合成到字节集(ctx, "话")
	if err != nil || string(b) != "丙:话" {
		t.Fatal(string(b), err)
	}
	list := c.E取角色列表()
	list[0] = "改名"
	if !reflect.DeepEqual(c.Speakers(), []string{"旁白", "主角"}) {
		t.Fatal(c.Speakers())
	}
	if err := c.SetDefault("不存在"); !errors.Is(err, voice.ErrSpeakerNotFound) || c.DefaultName() != "主角" {
		t.Fatal(err)
	}
	if err := c.E设置默认角色(" 旁白 "); err != nil || c.DefaultName() != "旁白" {
		t.Fatal(err, c.DefaultName())
	}
	if _, err := c.Speaker("").Speak(ctx, "空"); !errors.Is(err, voice.ErrSpeakerNotFound) {
		t.Fatal(err)
	}
	if _, err := c.Speaker("无").Bytes(ctx, "空"); !errors.Is(err, voice.ErrSpeakerNotFound) {
		t.Fatal(err)
	}
}

// TestClient_AddSpeaker 覆盖非法注册、独立实例和已取消的调用。
func TestClient_AddSpeaker(t *testing.T) {
	c := voice.New语音管理器()
	var nilFunc voice.EngineFunc
	var nilPtr *chunks
	for _, err := range []error{c.AddSpeaker("循环", c), c.AddSpeaker("空绑定", c.Speaker("空")), c.AddSpeaker(" ", marked("")), c.AddSpeaker("a", nilFunc), c.AddSpeaker("a", nilPtr), c.AddSpeaker("a", nil), c.AddSpeaker("a", marked(""), true, false)} {
		if !errors.Is(err, voice.ErrConfig) {
			t.Errorf("注册无效参数 %v", err)
		}
	}
	if len(c.Speakers()) != 0 {
		t.Fatal(c.Speakers())
	}
	var empty voice.Client
	if len(empty.Speakers()) != 0 || empty.DefaultName() != "" || empty.AddSpeaker("a", marked("")) == nil {
		t.Fatal("未初始化时应拒绝添加")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := c.AddSpeaker("角色", marked("a")); err != nil {
		t.Fatal(err)
	}
	if err := c.AddSpeaker("复用", c.Speaker("角色")); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Bytes(ctx, "取消"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if voice.New语音管理器().DefaultName() != "" {
		t.Fatal("不同管理器不应共享角色")
	}
}

type chunks struct{ voice.EngineFunc }

// Stream 只发送分片，便于确认管理器未调用一次性合成。
func (s chunks) Stream(ctx context.Context, text string, dst io.Writer, opts ...voice.Options) error {
	for _, part := range []string{"流:", text} {
		if _, err := io.WriteString(dst, part); err != nil {
			return err
		}
	}
	return nil
}

type shortWriter struct{}

// Write 模拟只消费部分音频的输出端。
func (shortWriter) Write(b []byte) (int, error) { return len(b) - 1, nil }

// TestClient_Stream 检查流式优先、普通引擎回退、输出和合成错误。
func TestClient_Stream(t *testing.T) {
	ctx, c := context.Background(), voice.New语音管理器()
	var out bytes.Buffer
	if err := c.Stream(ctx, "", &out); !errors.Is(err, voice.ErrNoDefaultSpeaker) {
		t.Fatal(err)
	}
	if err := c.AddSpeaker("普通", marked("整")); err != nil {
		t.Fatal(err)
	}
	if err := c.AddSpeaker("分段", chunks{marked("不应调用")}); err != nil {
		t.Fatal(err)
	}
	if err := c.E流式合成(ctx, "一", &out); err != nil {
		t.Fatal(err)
	}
	if err := c.Speaker("分段").Stream(ctx, "二", &out); err != nil || out.String() != "整:一流:二" {
		t.Fatal(out.String(), err)
	}
	if err := c.Stream(ctx, "x", shortWriter{}); !errors.Is(err, io.ErrShortWrite) {
		t.Fatal(err)
	}
	if err := c.Stream(ctx, "x", nil); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	if err := c.AddSpeaker("异常", voice.EngineFunc(func(context.Context, string, ...voice.Options) (*voice.Speech, error) {
		return nil, io.ErrUnexpectedEOF
	}), true); err != nil {
		t.Fatal(err)
	}
	if err := c.Stream(ctx, "x", &out); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(err)
	}
}

// TestSpeech_Save 确认覆盖前完成合成，失败保留原数据且不遗留临时文件。
func TestSpeech_Save(t *testing.T) {
	ctx, c := context.Background(), voice.New语音管理器()
	dir := t.TempDir()
	path := filepath.Join(dir, "音频", "结果.wav")
	if err := c.AddSpeaker("新", marked("新")); err != nil {
		t.Fatal(err)
	}
	if err := c.ToFile(ctx, "一", path); err != nil {
		t.Fatal(err)
	}
	if err := c.E合成到文件(ctx, "二", path); err != nil {
		t.Fatal(err)
	}
	if err := c.AddSpeaker("空", voice.EngineFunc(func(context.Context, string, ...voice.Options) (*voice.Speech, error) { return nil, nil }), true); err != nil {
		t.Fatal(err)
	}
	if err := c.ToFile(ctx, "出错", path); !errors.Is(err, voice.ErrProvider) {
		t.Fatal(err)
	}
	if err := (&voice.Speech{}).Save(path); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != "新:二" {
		t.Fatal(string(b), err)
	}
	s := &voice.Speech{Audio: []byte{0, 1, 255}}
	if err := s.E保存(path); err != nil {
		t.Fatal(err)
	}
	if b, err = os.ReadFile(path); err != nil || !bytes.Equal(b, s.Audio) {
		t.Fatal(b, err)
	}
	for _, bad := range []string{"", dir, filepath.Join(path, "子文件")} {
		if err := s.Save(bad); err == nil {
			t.Fatal(bad)
		}
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Fatal(entries, err)
	}
}

// TestClient_并发角色 在持续替换的同时检查合成、角色列表和默认选择。
func TestClient_并发角色(t *testing.T) {
	c := voice.New语音管理器()
	if err := c.AddSpeaker("a", marked("a")); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			name := []string{"a", "b"}[i%2]
			for j := 0; j < 120; j++ {
				if err := c.AddSpeaker(name, marked(name)); err != nil {
					t.Error(err)
					return
				}
				if err := c.SetDefault(name); err != nil {
					t.Error(err)
					return
				}
				b, err := c.Speaker(name).Bytes(context.Background(), "好")
				if err != nil || string(b) != name+":好" || len(c.Speakers()) > 2 {
					t.Error(string(b), err)
					return
				}
				b, err = c.Bytes(context.Background(), "好")
				if err != nil || string(b) != "a:好" && string(b) != "b:好" {
					t.Error(string(b), err)
					return
				}
			}
		}(i)
	}
	wg.Wait()
}
