package voice

import (
	"context"
	"io"
)

// E添加角色 注册或替换角色，可选传入 true 设为默认角色，参见 [Client.AddSpeaker]。
func (c *Client) E添加角色(名称 string, 引擎 Engine, 默认 ...bool) error {
	return c.AddSpeaker(名称, 引擎, 默认...)
}

// E取角色列表 按首次注册顺序返回所有角色名的副本。
func (c *Client) E取角色列表() []string { return c.Speakers() }

// E取默认角色 返回默认角色名，尚未注册时返回空字符串。
func (c *Client) E取默认角色() string { return c.DefaultName() }

// E设置默认角色 设置已注册的默认角色，失败时保留原角色。
func (c *Client) E设置默认角色(名称 string) error { return c.SetDefault(名称) }

// E取角色 取得指定角色当前的引擎绑定。未注册时在合成时返回错误，参见 [Client.Speaker]。
func (c *Client) E取角色(名称 string) *Client { return c.Speaker(名称) }

// E合成 使用所选或默认角色合成完整音频，参见 [Client.Speak]。
func (c *Client) E合成(ctx context.Context, 文本 string, 参数 ...Options) (*Speech, error) {
	return c.Speak(ctx, 文本, 参数...)
}

// E合成到文件 成功合成后保存音频，参见 [Client.ToFile]。
func (c *Client) E合成到文件(ctx context.Context, 文本, 路径 string, 参数 ...Options) error {
	return c.ToFile(ctx, 文本, 路径, 参数...)
}

// E合成到字节集 合成并返回音频字节，参见 [Client.Bytes]。
func (c *Client) E合成到字节集(ctx context.Context, 文本 string, 参数 ...Options) ([]byte, error) {
	return c.Bytes(ctx, 文本, 参数...)
}

// E流式合成 将音频按顺序写入输出，参见 [Client.Stream]。
func (c *Client) E流式合成(ctx context.Context, 文本 string, 输出 io.Writer, 参数 ...Options) error {
	return c.Stream(ctx, 文本, 输出, 参数...)
}
