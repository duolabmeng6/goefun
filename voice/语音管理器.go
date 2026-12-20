// Package voice 按角色名选择语音合成引擎，支持获取音频、保存文件和流式输出。
// 管理器仅依赖标准库。引擎按需导入，也可以用 [EngineFunc] 接入本地实现。
package voice

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"sync"
)

var (
	// ErrNoDefaultSpeaker 表示尚未注册默认角色。
	ErrNoDefaultSpeaker = errors.New("尚未设置默认角色")
	// ErrSpeakerNotFound 表示指定角色没有注册。
	ErrSpeakerNotFound = errors.New("未找到角色")
	// ErrConfig 表示角色、引擎配置或请求参数无效。
	ErrConfig = errors.New("语音配置无效")
	// ErrProvider 表示语音服务请求失败或响应无效。
	ErrProvider = errors.New("语音服务调用失败")
)

// Options 保存厂商参数。一次调用可以覆盖引擎默认值，具体参数见各服务包。
type Options map[string]any

// Engine 是可绑定到角色的语音合成引擎。并发合成时引擎也需要支持并发。
type Engine interface {
	// Speak 按本次参数合成完整音频，失败时返回错误。
	Speak(ctx context.Context, text string, overrides ...Options) (*Speech, error)
}

// Streamer 是引擎可选的分片输出能力。
type Streamer interface {
	// Stream 依次写入音频分片。写入或合成失败时停止，不关闭调用方的输出。
	Stream(ctx context.Context, text string, dst io.Writer, overrides ...Options) error
}

// EngineFunc 将函数适配为 [Engine]，便于接入自定义合成器。
type EngineFunc func(context.Context, string, ...Options) (*Speech, error)

// Speak 将上下文、文本和本次参数传给合成函数。
func (f EngineFunc) Speak(ctx context.Context, text string, overrides ...Options) (*Speech, error) {
	return f(ctx, text, overrides...)
}

// Client 通过 [New语音管理器] 创建。角色注册和选择可以并发执行，合成时不持有注册表锁。
type Client struct {
	roles    *registry
	selected *binding
}

type registry struct {
	sync.RWMutex
	engines map[string]Engine
	order   []string
	primary string
}

type binding struct {
	name   string
	engine Engine
}

// New语音管理器 创建空的角色表。首次添加的角色自动成为默认角色。
func New语音管理器() *Client {
	return &Client{roles: &registry{engines: make(map[string]Engine)}}
}

// AddSpeaker 注册或替换角色，名称去掉首尾空白后不能为空。可选的 true 同时将其设为默认角色。
// 复用另一角色时先用 [Client.Speaker] 取得固定绑定，避免管理器间循环调用。
func (c *Client) AddSpeaker(name string, engine Engine, primary ...bool) error {
	name = strings.TrimSpace(name)
	if c.roles == nil || name == "" || len(primary) > 1 || engine == nil {
		return fmt.Errorf("%w，请检查管理器、角色名、引擎和默认标记", ErrConfig)
	}
	if other, ok := engine.(*Client); ok {
		if other == nil || other.selected == nil || other.selected.engine == nil {
			return fmt.Errorf("%w，请选择已注册的角色", ErrConfig)
		}
		engine = other.selected.engine
	}
	// 接口中也可能有类型明确但值为 nil 的合成器。
	v := reflect.ValueOf(engine)
	switch v.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		if v.IsNil() {
			return fmt.Errorf("%w，合成器不能为空", ErrConfig)
		}
	}
	r := c.roles
	r.Lock()
	defer r.Unlock()
	if _, ok := r.engines[name]; !ok {
		r.order = append(r.order, name)
	}
	r.engines[name] = engine
	if r.primary == "" || len(primary) == 1 && primary[0] {
		r.primary = name
	}
	return nil
}

// Speakers 按首次注册的顺序返回角色名快照。
func (c *Client) Speakers() []string {
	if c.roles == nil {
		return nil
	}
	c.roles.RLock()
	defer c.roles.RUnlock()
	return append([]string(nil), c.roles.order...)
}

// DefaultName 返回默认角色名。尚未注册时返回空字符串。
func (c *Client) DefaultName() string {
	if c.roles == nil {
		return ""
	}
	c.roles.RLock()
	defer c.roles.RUnlock()
	return c.roles.primary
}

// SetDefault 切换到已注册的角色。名称不存在时返回 [ErrSpeakerNotFound] 并保留原选择。
func (c *Client) SetDefault(name string) error {
	name = strings.TrimSpace(name)
	if r := c.roles; r != nil {
		r.Lock()
		defer r.Unlock()
		if _, ok := r.engines[name]; ok {
			r.primary = name
			return nil
		}
	}
	return fmt.Errorf("%w %q", ErrSpeakerNotFound, name)
}

// Speaker 绑定该名称当前的引擎，保持默认角色不变。重新注册时已取得的绑定仍使用原引擎。
// 名称不存在时，返回的客户端在合成时报告 [ErrSpeakerNotFound]。
func (c *Client) Speaker(name string) *Client {
	b := &binding{name: strings.TrimSpace(name)}
	if r := c.roles; r != nil {
		r.RLock()
		b.engine = r.engines[b.name]
		r.RUnlock()
	}
	return &Client{roles: c.roles, selected: b}
}

// resolve 为本次调用取得已绑定的引擎或当前默认引擎。
func (c *Client) resolve(ctx context.Context) (Engine, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if b := c.selected; b != nil {
		if b.engine == nil {
			return nil, fmt.Errorf("%w %q", ErrSpeakerNotFound, b.name)
		}
		return b.engine, nil
	}
	if r := c.roles; r != nil {
		r.RLock()
		defer r.RUnlock()
		if e := r.engines[r.primary]; e != nil {
			return e, nil
		}
	}
	return nil, ErrNoDefaultSpeaker
}

// Speak 用所选角色或默认角色合成语音。引擎错误原样返回，空音频视为服务错误。
func (c *Client) Speak(ctx context.Context, text string, overrides ...Options) (*Speech, error) {
	e, err := c.resolve(ctx)
	if err != nil {
		return nil, err
	}
	return synthesize(ctx, e, text, overrides)
}

// synthesize 检查自定义引擎返回的结果，避免用空音频覆盖文件。
func synthesize(ctx context.Context, e Engine, text string, overrides []Options) (*Speech, error) {
	s, err := e.Speak(ctx, text, overrides...)
	if err != nil {
		return nil, err
	}
	if s == nil || len(s.Audio) == 0 {
		return nil, fmt.Errorf("%w，合成结果为空", ErrProvider)
	}
	return s, nil
}

// Bytes 合成并返回完整的音频字节，不写入文件。
func (c *Client) Bytes(ctx context.Context, text string, overrides ...Options) ([]byte, error) {
	s, err := c.Speak(ctx, text, overrides...)
	if err != nil {
		return nil, err
	}
	return s.Audio, nil
}

// ToFile 合成成功后调用 [Speech.Save] 保存音频，文件名由调用者指定。
func (c *Client) ToFile(ctx context.Context, text, path string, overrides ...Options) error {
	s, err := c.Speak(ctx, text, overrides...)
	if err != nil {
		return err
	}
	return s.Save(path)
}

// Stream 按顺序将合成的音频写入 dst。支持 [Streamer] 的引擎边收边写，其余引擎一次写入。
// 失败时目标可能已有部分数据。调用者负责关闭输出。
func (c *Client) Stream(ctx context.Context, text string, dst io.Writer, overrides ...Options) error {
	if dst == nil {
		return fmt.Errorf("%w，输出不能为空", ErrConfig)
	}
	e, err := c.resolve(ctx)
	if err != nil {
		return err
	}
	if s, ok := e.(Streamer); ok {
		return s.Stream(ctx, text, dst, overrides...)
	}
	s, err := synthesize(ctx, e, text, overrides)
	if err != nil {
		return err
	}
	_, err = bytes.NewReader(s.Audio).WriteTo(dst)
	return err
}
