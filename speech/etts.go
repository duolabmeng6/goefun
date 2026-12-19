// Package speech 提供语音合成、音色选择和本地 MP3 时长读取。
package speech

import (
	"os"

	"github.com/hajimehoshi/go-mp3"
	"github.com/longbai/edgetts"

	gofile "github.com/duolabmeng6/goefun/v3/file"
	"github.com/duolabmeng6/goefun/v3/identifier"
)

// ETTSI 保留语音操作的接口声明。创建和合成的返回类型与当前 ETTS 方法不同。
type ETTSI interface {

	// E创建 创建并返回语音实例。
	E创建() *ETTS

	// E文本转语音 合成指定文本，失败时返回错误。
	E文本转语音(文本 string) error

	// E设置音色 按名称选择音色。
	E设置音色(人名 string)
}

// ETTS 保存语音客户端、音色名称和输出目录。
type ETTS struct {
	ETTSI
	TTS             *edgetts.EdgeTTS
	displayShortMap map[string]string
	E当前音色           string
	E存放目录           string
}

// NewETTS 创建语音客户端并设置默认音色和输出目录。目录为空时使用 ./tmp/，目录缺失时尝试创建。创建目录的错误不会返回。
func NewETTS(E存放目录 string) *ETTS {
	e := &ETTS{}
	e.E创建()

	e.displayShortMap = map[string]string{
		"晓晓(女)":    "zh-CN-XiaoxiaoNeural",
		"晓伊(女)":    "zh-CN-XiaoyiNeural",
		"云健(中年男人)": "zh-CN-YunjianNeural",
		"云希(男孩)":   "zh-CN-YunxiNeural",
		"云夏(女孩)":   "zh-CN-YunxiaNeural",
		"云扬(男青年)":  "zh-CN-YunyangNeural",
		"女粤语1":     "zh-HK-HiuGaaiNeural",
		"女粤语2":     "zh-HK-HiuMaanNeural",
		"男粤语":      "zh-HK-WanLungNeural",
		"小北东北人":    "zh-CN-XiaobeiNeural",
	}
	e.E设置音色("晓晓(女)")
	e.E存放目录 = E存放目录
	if E存放目录 == "" {
		e.E存放目录 = "./tmp"
	}
	if gofile.E文件是否存在(e.E存放目录) == false {
		gofile.E创建目录(e.E存放目录)
	}
	//检查最后一个字符是否为/
	if e.E存放目录[len(e.E存放目录)-1:] != "/" {
		e.E存放目录 = e.E存放目录 + "/"
	}

	return e
}

// E创建 分配新的语音客户端并替换原有的 TTS 字段，当前返回 nil。此方法不会初始化音色表或输出目录。
func (e *ETTS) E创建() error {
	e.TTS = new(edgetts.EdgeTTS)
	return nil
}

// textToMP3 默认调用语音 SDK。包内测试可隔离远端音频请求。
var textToMP3 = edgetts.TextToMp3

// E文本转语音 将文本和当前音色传给语音服务，在输出目录写入随机命名的 MP3 文件。成功返回路径，失败返回空串和错误。
//
// 语音服务需要网络，依赖库可能记录合成文本。调用方负责清理生成的文件。
func (e *ETTS) E文本转语音(文本 string) (string, error) {
	随机文件名 := e.E存放目录 + identifier.E取UUID() + ".mp3"
	err := textToMP3(e.TTS, 文本, e.E当前音色, 随机文件名)
	if err != nil {
		return "", err
	}
	return 随机文件名, nil
}

// E设置音色 根据内置显示名称更新当前音色，例如“晓晓(女)”。不认识的名称会把当前音色设为空串。
func (e *ETTS) E设置音色(人名 string) {
	e.E当前音色 = e.displayShortMap[人名]
}

// E取MP3时间 读取 MP3 音频时长，按毫秒返回并截去小数部分。打开文件或创建解码器失败时返回 0 和错误。
func E取MP3时间(文件路径 string) (int, error) {
	file, err := os.Open(文件路径)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	decoder, err := mp3.NewDecoder(file)
	if err != nil {
		return 0, err
	}

	length := decoder.Length()
	duration := float64(length) / float64(decoder.SampleRate()*4) // 4 = 2 channels * 2 bytes per sample
	//转换为毫秒
	durationInt := int(duration * 1000)
	return durationInt, nil
}
