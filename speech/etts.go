// Package speech 提供语音合成、音色选择和本地 MP3 时长读取。
package speech

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"strings"

	"github.com/hajimehoshi/go-mp3"
	"github.com/longbai/edgetts"

	"github.com/duolabmeng6/goefun/v2/identifier"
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

// voices 是只读的音色对照。客户端各自保存当前选择。
var voices = map[string]string{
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

// NewETTS 选择默认音色并尝试创建输出目录及其父目录。目录为空时使用 ./tmp/。
// 构造函数不返回创建错误。[ETTS.E文本转语音] 在提交前会再次检查目录。
func NewETTS(E存放目录 string) *ETTS {
	if E存放目录 == "" {
		E存放目录 = "./tmp/"
	}
	E存放目录, _ = prepareDir(E存放目录)
	e := &ETTS{displayShortMap: voices, E存放目录: E存放目录}
	e.E创建()
	e.E设置音色("晓晓(女)")
	return e
}

// prepareDir 保留相对路径与末尾斜杠。手工清空输出目录时仍使用当前工作目录。
func prepareDir(dir string) (string, error) {
	if dir == "" {
		return "", nil
	}
	e := os.MkdirAll(dir, os.ModePerm)
	if !strings.HasSuffix(dir, "/") {
		dir += "/"
	}
	return dir, e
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
// 目录不存在时尝试创建，失败则直接返回错误。语音服务需要网络，依赖库可能记录合成文本。调用方负责清理生成的文件。
func (e *ETTS) E文本转语音(文本 string) (string, error) {
	dir, err := prepareDir(e.E存放目录)
	if err != nil {
		return "", err
	}
	随机文件名 := dir + identifier.E取UUID() + ".mp3"
	err = textToMP3(e.TTS, 文本, e.E当前音色, 随机文件名)
	if err != nil {
		return "", err
	}
	return 随机文件名, nil
}

// E设置音色 根据内置显示名称更新当前音色，例如“晓晓(女)”。不认识的名称会把当前音色设为空串。
func (e *ETTS) E设置音色(人名 string) {
	e.E当前音色 = e.displayShortMap[人名]
}

// frameTime 连续读取 Layer III 帧的头部，采样率保持不变才可按帧数累加。
// 只需解码首帧，避免为后续每帧建立定位表。完整帧以外的格式交给原解码器。
func frameTime(r *bufio.Reader) (int, bool) {
	h, err := r.Peek(10)
	if err != nil {
		return 0, false
	}
	if string(h[:3]) == "ID3" {
		size := 0
		// ID3v2 长度由四个七位字节组成，不包括十字节的头。
		for _, b := range h[6:10] {
			if b >= 128 {
				return 0, false
			}
			size = size*128 + int(b)
		}
		if _, err = r.Discard(size + 10); err != nil {
			return 0, false
		}
	}
	var frames, info int64
	var hz, samples int
	for {
		h, err = r.Peek(4)
		if err == io.EOF && len(h) == 0 {
			break
		}
		if err != nil {
			return 0, false
		}
		if string(h[:3]) == "TAG" {
			if tag, e := r.Peek(129); e == io.EOF && len(tag) == 128 {
				break
			}
			return 0, false
		}
		// 同步位、层、版本、采样率、码率和预加重均不能使用保留值。自由码率交回解码器。
		version, f, b := h[1]>>3&3, h[2]>>2&3, h[2]>>4
		if h[0] != 255 || h[1]&0xe6 != 0xe2 || version == 1 || f == 3 || b == 0 || b == 15 || h[3]&3 == 2 {
			return 0, false
		}
		rate := [3]int{44100, 48000, 32000}[f] >> [4]uint{2, 0, 1, 0}[version]
		if frames > 0 && rate != hz {
			return 0, false
		}
		hz = rate
		samples = 576
		kbps := [15]int{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160}[b]
		if version == 3 {
			samples = 1152
			kbps = [15]int{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320}[b]
		}
		// 千比特换算成字节，再加可选的一个填充字节。
		n := samples*125*kbps/hz + int(h[2]>>1&1)
		if frames == 0 {
			frame, e := r.Peek(n)
			if e != nil {
				return 0, false
			}
			if version != 0 {
				if _, e = mp3.NewDecoder(bytes.NewBuffer(frame)); e != nil {
					return 0, false
				}
			}
			info = infoFrames(frame, version == 3)
		}
		if _, err = r.Discard(n); err != nil {
			return 0, false
		}
		frames++
	}
	if frames == 0 || hz <= 12000 && frames < 2 {
		return 0, false
	}
	if info > 0 {
		if frames != info+1 {
			return 0, false
		}
		frames = info
	}
	return int(frames * int64(samples) * 1000 / int64(hz)), true
}

// infoFrames 读取首帧的 Xing 或 Info 声明。偏移由版本、声道数和 CRC 决定。
// 仅当声明的音频帧数与完整文件一致时，调用方才扣除这个索引帧。
func infoFrames(frame []byte, mpeg1 bool) int64 {
	pos := 21
	mono := frame[3]>>6 == 3
	if mono && !mpeg1 {
		pos = 13
	} else if !mono && mpeg1 {
		pos = 36
	}
	if frame[1]&1 == 0 {
		pos += 2
	}
	if pos+12 > len(frame) || frame[pos+7]&1 == 0 {
		return 0
	}
	switch string(frame[pos : pos+4]) {
	case "Info", "Xing":
		return int64(binary.BigEndian.Uint32(frame[pos+8:]))
	}
	return 0
}

// E取MP3时间 读取 MP3 音频的帧时长，按毫秒返回并截去小数部分。打开或解析失败时返回 0 和错误。
//
// 连续的 Layer III 帧按采样数计时。经帧数核实的 Xing 和 Info 索引帧不计入时长。
// MPEG-2.5 需要至少两帧并且头部完整。其他格式或不完整的流交给原解码器处理。
// 计时不扣除编码器延迟或补齐的样本，也不逐帧检查音频内容。
func E取MP3时间(文件路径 string) (int, error) {
	file, err := os.Open(文件路径)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	if ms, ok := frameTime(bufio.NewReaderSize(file, 16384)); ok {
		return ms, nil
	}
	if _, err = file.Seek(0, io.SeekStart); err != nil {
		return 0, err
	}
	decoder, err := mp3.NewDecoder(file)
	if err != nil {
		return 0, err
	}

	length := decoder.Length()
	duration := float64(length) / float64(decoder.SampleRate()*4) // 4 = 2 channels * 2 bytes per sample
	return int(duration * 1000), nil
}
