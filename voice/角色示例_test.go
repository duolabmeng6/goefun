package voice_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v3/voice"
)

// exampleEngine 每次只输出一个有标记的 PCM 样本，用于离线演示角色选择。
func exampleEngine(mark byte) voice.EngineFunc {
	return func(ctx context.Context, text string, opts ...voice.Options) (*voice.Speech, error) {
		return &voice.Speech{Text: text, Audio: []byte{mark, 0}, Metadata: map[string]any{"format": "pcm"}}, nil
	}
}

// exampleClient 注册两个本地角色，不请求语音服务。
func exampleClient() *voice.Client {
	c := voice.New语音管理器()
	if err := c.AddSpeaker("旁白", exampleEngine(1)); err != nil {
		panic(err)
	}
	if err := c.AddSpeaker("主角", exampleEngine(2)); err != nil {
		panic(err)
	}
	return c
}

// 空管理器会报告还没有默认角色。
func ExampleNew语音管理器() {
	c := voice.New语音管理器()
	_, err := c.Speak(context.Background(), "开场")
	fmt.Println(errors.Is(err, voice.ErrNoDefaultSpeaker))
	// Output: true
}

// 用合成函数返回两个本地 PCM 采样字节。
func ExampleEngineFunc_Speak() {
	engine := voice.EngineFunc(func(ctx context.Context, text string, opts ...voice.Options) (*voice.Speech, error) {
		return &voice.Speech{Text: text, Audio: []byte{0, 0}}, nil
	})
	s, err := engine.Speak(context.Background(), "静音")
	if err != nil {
		panic(err)
	}
	fmt.Println(s.Text, len(s.Audio))
	// Output: 静音 2
}

// 注册旁白时自动去掉角色名两端的空白。
func ExampleClient_AddSpeaker() {
	c := voice.New语音管理器()
	if err := c.AddSpeaker(" 旁白 ", exampleEngine(1)); err != nil {
		panic(err)
	}
	fmt.Println(c.DefaultName())
	// Output: 旁白
}

// 添加角色时可以指定新的默认角色。
func ExampleClient_E添加角色() {
	c := exampleClient()
	if err := c.E添加角色("广告音", exampleEngine(3), true); err != nil {
		panic(err)
	}
	fmt.Println(c.E取默认角色())
	// Output: 广告音
}

// 修改返回的列表不会影响已注册的角色。
func ExampleClient_Speakers() {
	c := exampleClient()
	names := c.Speakers()
	names[0] = "其他"
	fmt.Println(c.Speakers())
	// Output: [旁白 主角]
}

// 同名替换不会重复添加角色名。
func ExampleClient_E取角色列表() {
	c := exampleClient()
	if err := c.E添加角色("主角", exampleEngine(3)); err != nil {
		panic(err)
	}
	fmt.Println(c.E取角色列表())
	// Output: [旁白 主角]
}

// 没有显式设置时，第一个角色就是默认角色。
func ExampleClient_DefaultName() {
	fmt.Println(exampleClient().DefaultName())
	// Output: 旁白
}

// 尚未注册时默认角色名为空。
func ExampleClient_E取默认角色() {
	fmt.Println(voice.New语音管理器().E取默认角色() == "")
	// Output: true
}

// 设置一个未知角色会保留原先的默认选择。
func ExampleClient_SetDefault() {
	c := exampleClient()
	err := c.SetDefault("来宾")
	fmt.Println(errors.Is(err, voice.ErrSpeakerNotFound), c.DefaultName())
	// Output: true 旁白
}

// 为后续合成切换默认角色。
func ExampleClient_E设置默认角色() {
	c := exampleClient()
	if err := c.E设置默认角色("主角"); err != nil {
		panic(err)
	}
	fmt.Println(c.E取默认角色())
	// Output: 主角
}

// 只为本句话选择主角，默认角色不变。
func ExampleClient_Speaker() {
	c := exampleClient()
	s, err := c.Speaker("主角").Speak(context.Background(), "你好")
	if err != nil {
		panic(err)
	}
	fmt.Println(s.Audio, c.DefaultName())
	// Output: [2 0] 旁白
}

// 选择未注册的角色，在合成时得到错误。
func ExampleClient_E取角色() {
	c := exampleClient().E取角色("来宾")
	_, err := c.E合成(context.Background(), "你好")
	fmt.Println(errors.Is(err, voice.ErrSpeakerNotFound))
	// Output: true
}

// 使用本地引擎同时取得原文和音频。
func ExampleClient_Speak() {
	s, err := exampleClient().Speak(context.Background(), "欢迎")
	if err != nil {
		panic(err)
	}
	fmt.Println(s.Text, s.Audio)
	// Output: 欢迎 [1 0]
}

// 用同一个合成结果取字节与元数据。
func ExampleClient_E合成() {
	s, err := exampleClient().E合成(context.Background(), "早安")
	if err != nil {
		panic(err)
	}
	fmt.Println(s.Metadata["format"], len(s.Audio))
	// Output: pcm 2
}

// 只取默认角色的音频内容。
func ExampleClient_Bytes() {
	b, err := exampleClient().Bytes(context.Background(), "早安")
	if err != nil {
		panic(err)
	}
	fmt.Println(b)
	// Output: [1 0]
}

// 将主角的语音保存在内存中。
func ExampleClient_E合成到字节集() {
	b, err := exampleClient().E取角色("主角").E合成到字节集(context.Background(), "早安")
	if err != nil {
		panic(err)
	}
	fmt.Println(b)
	// Output: [2 0]
}

// 接收没有分片能力的引擎输出。
func ExampleClient_Stream() {
	var dst bytes.Buffer
	if err := exampleClient().Stream(context.Background(), "早安", &dst); err != nil {
		panic(err)
	}
	fmt.Println(dst.Len())
	// Output: 2
}

// 把角色的音频写入指定输出。
func ExampleClient_E流式合成() {
	var dst bytes.Buffer
	if err := exampleClient().E取角色("主角").E流式合成(context.Background(), "早安", &dst); err != nil {
		panic(err)
	}
	fmt.Println(dst.Bytes())
	// Output: [2 0]
}

// 合成并创建不存在的子目录。
func ExampleClient_ToFile() {
	dir, err := os.MkdirTemp("", "voice-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "音频", "旁白.pcm")
	if err := exampleClient().ToFile(context.Background(), "你好", path); err != nil {
		panic(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	fmt.Println(b)
	// Output: [1 0]
}

// 将主角的合成结果保存为 PCM。
func ExampleClient_E合成到文件() {
	dir, err := os.MkdirTemp("", "voice-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "音频", "旁白.pcm")
	if err := exampleClient().E取角色("主角").E合成到文件(context.Background(), "你好", path); err != nil {
		panic(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	fmt.Println(b)
	// Output: [2 0]
}

// 已有音频可以直接写到本地。
func ExampleSpeech_Save() {
	dir, err := os.MkdirTemp("", "voice-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "音频", "旁白.pcm")
	if err := (&voice.Speech{Audio: []byte{0, 1}}).Save(path); err != nil {
		panic(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	fmt.Println(b)
	// Output: [0 1]
}

// 直接保存原始字节。
func ExampleSpeech_E保存() {
	dir, err := os.MkdirTemp("", "voice-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "音频", "旁白.pcm")
	if err := (&voice.Speech{Audio: []byte{1, 2}}).E保存(path); err != nil {
		panic(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	fmt.Println(b)
	// Output: [1 2]
}
