package system

import (
	"os/exec"

	"github.com/duolabmeng6/goefun/v3/translate"
)

// E系统翻译 保存系统翻译所需的设置及语言映射。
type E系统翻译 struct {
	E语言转转换键值 map[string]string
}

// New系统翻译 创建依赖 macOS 系统脚本工具的翻译实例，构造时不会执行命令。
func New系统翻译() *E系统翻译 {
	return &E系统翻译{
		E语言转转换键值: map[string]string{
			"auto":                "",
			"Simplified Chinese":  "zh_CN",
			"Traditional Chinese": "zh_TW",
			"English":             "en_US",
			"Japanese":            "ja_JP",
			"Korean":              "ko_KR",
			"French":              "fr_FR",
			"Spanish":             "es_ES",
			"Portuguese":          "pt_BR",
			"Italian":             "it_IT",
			"German":              "de_DE",
			"Russian":             "ru_RU",
			"Arabic":              "ar_AE",
			"Thai":                "th_TH",
			"Polish":              "pl_PL",
			"Turkish":             "tr_TR",
			"Indonesian":          "id_ID",
			"Vietnamese":          "vi_VN",
		},
	}
}

// E取初始化参数 返回空切片，表示此模块不需要初始化参数。
func (b *E系统翻译) E取初始化参数() []string {
	return make([]string, 0)
}

// 执行翻译 将原文作为独立参数传递。脚本文本固定，输入不参与构造 AppleScript。
var 执行翻译 = func(input string) ([]byte, error) {
	const script = `on run argv
    set myInput to item 1 of argv
    tell application "Shortcuts"
        return run shortcut named "Easydict-Translate-V1.2.0" with input myInput
    end tell
end run`
	return exec.Command("osascript", "-e", script, input).Output()
}

// E翻译 使用 macOS 的 osascript 和已安装的 Easydict-Translate-V1.2.0 快捷指令。
// 缺少命令或快捷指令执行失败时返回错误。
func (b *E系统翻译) E翻译(text, from, to string) (string, error) {
	语言列表 := translate.New语言列表()
	from = 语言列表.E从区域标识取接口标识(from, b.E语言转转换键值)
	to = 语言列表.E从区域标识取接口标识(to, b.E语言转转换键值)

	data, err := 执行翻译("text=" + text + "&from=" + from + "&to=" + to)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
