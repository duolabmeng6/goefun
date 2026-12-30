package translate_test

import (
	"reflect"
	"sort"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/translate"
	"github.com/duolabmeng6/goefun/v2/translate/deepl"
	"github.com/duolabmeng6/goefun/v2/translate/system"
)

// TestE内容语言类型检测 按字符集顺序处理混合语言、韩文和空文本。
func TestE内容语言类型检测(t *testing.T) {
	testcheck.Equal(t, translate.E内容语言类型检测("東京です"), "ja_JP")
	testcheck.Equal(t, translate.E内容语言类型检测("汉字한"), "zh_CN")
	testcheck.Equal(t, translate.E内容语言类型检测("안녕"), "ko_KR")
	testcheck.Equal(t, translate.E内容语言类型检测(""), "en_US")
}

// TestE简写转中文 检查四种支持的区域代号及未识别值。
func TestE简写转中文(t *testing.T) {
	testcheck.Equal(t, translate.E简写转中文("zh_CN"), "中文")
	testcheck.Equal(t, translate.E简写转中文("ja_JP"), "日文")
	testcheck.Equal(t, translate.E简写转中文("en_US"), "英文")
	testcheck.Equal(t, translate.E简写转中文("ko_KR"), "韩文")
	testcheck.Equal(t, translate.E简写转中文("other"), "英文")
}

// TestNew语言列表 重复查询共享已初始化的语言列表。
func TestNew语言列表(t *testing.T) {
	list := translate.New语言列表()
	testcheck.Requiref(t, list == translate.New语言列表() && len(list.E获取全部语言()) != 0, "未取得共享语言列表")
}

// TestG语言列表_E获取全部语言 核对英文与日文记录，防止列表为空。
func TestG语言列表_E获取全部语言(t *testing.T) {
	list := translate.New语言列表()
	found := map[string]string{}
	for _, item := range list.E获取全部语言() {
		found[item.EnglishName] = item.LocaleIdentifier
	}
	testcheck.Checkf(t, found["English"] == "en_US" && found["Japanese"] == "ja_JP", "区域标识不匹配 %v", found)
}

// TestG语言列表_E取全部名称对照数组 逐项对照显示名称和区域代码，并检查结果互相独立。
func TestG语言列表_E取全部名称对照数组(t *testing.T) {
	var empty translate.G语言列表
	if got := empty.E取全部名称对照数组(); got == nil || len(got) != 0 {
		t.Fatalf("空列表应返回非 nil 的空切片，得到 %#v", got)
	}
	list := translate.New语言列表()
	all := list.E获取全部语言()
	options := list.E取全部名称对照数组()
	testcheck.Requiref(t, len(options) == len(all) && len(all) != 0, "列表长度 %d，选项 %d", len(all), len(options))
	for i, item := range all {
		if options[i].Name != item.FlagEmoji+item.ChineseName || options[i].Value != item.LocaleIdentifier {
			t.Fatalf("选项 %d 不匹配", i)
		}
	}
	options[0].Value = "changed"
	testcheck.Requiref(t, list.E取全部名称对照数组()[0].Value != "changed", "返回的选项应相互独立")
}

// TestG语言列表_E从区域标识取接口标识 忽略英文名称大小写，重复区域优先匹配首条，找不到则保留原值。
func TestG语言列表_E从区域标识取接口标识(t *testing.T) {
	list := translate.New语言列表()
	mapping := map[string]string{"simplified chinese": "zh", "Classical Chinese": "wyw", "ENGLISH": "en"}
	for input, want := range map[string]string{"zh_CN": "zh", "en_US": "en", "ko_KR": "ko_KR", "unknown": "unknown"} {
		if got := list.E从区域标识取接口标识(input, mapping); got != want {
			t.Errorf("%s 返回 %q，期望 %q", input, got, want)
		}
	}
	testcheck.Equal(t, list.E从区域标识取接口标识("en_US", nil), "en_US")
}

// TestNew翻译 注册表之间相互独立。
func TestNew翻译(t *testing.T) {
	reg := translate.New翻译()
	reg.E注册服务("demo", deepl.NewDeepL翻译(""))
	testcheck.Requiref(t, !translate.New翻译().E模块是否存在("demo"), "不同注册表共享服务")
}

// TestE翻译_E注册服务 同名注册覆盖已有模块。
func TestE翻译_E注册服务(t *testing.T) {
	reg := translate.New翻译()
	reg.E注册服务("demo", deepl.NewDeepL翻译(""))
	replacement := system.New系统翻译()
	reg.E注册服务("demo", replacement)
	testcheck.Requiref(t, reg.E取翻译模块("demo") == replacement && len(reg.E列出翻译模块()) == 1, "同名注册没有替换")
}

// TestE翻译_E取翻译模块 核对已注册服务的对象身份，未注册名称返回 nil。
func TestE翻译_E取翻译模块(t *testing.T) {
	reg := translate.New翻译()
	svc := system.New系统翻译()
	reg.E注册服务("local", svc)
	testcheck.Checkf(t, reg.E取翻译模块("local") == svc && reg.E取翻译模块("other") == nil, "按名称查找错误")
}

// TestE翻译_E模块是否存在 只识别完全一致的注册名。
func TestE翻译_E模块是否存在(t *testing.T) {
	reg := translate.New翻译()
	reg.E注册服务("demo", deepl.NewDeepL翻译(""))
	testcheck.Equal(t, reg.E模块是否存在("demo"), true)
	testcheck.Equal(t, reg.E模块是否存在("Demo"), false)
}

// TestE翻译_E列出翻译模块 无关注册顺序地核对全部名称。
func TestE翻译_E列出翻译模块(t *testing.T) {
	reg := translate.New翻译()
	reg.E注册服务("demo", deepl.NewDeepL翻译(""))
	reg.E注册服务("local", system.New系统翻译())
	items := reg.E列出翻译模块()
	sort.Strings(items)
	testcheck.DeepEqual(t, items, []string{"demo", "local"})
}

// TestE翻译_E列出翻译模块和初始化参数 核对注册名和服务要求的参数名。
func TestE翻译_E列出翻译模块和初始化参数(t *testing.T) {
	reg := translate.New翻译()
	reg.E注册服务("demo", deepl.NewDeepL翻译(""))
	items := reg.E列出翻译模块和初始化参数()
	if len(items) != 1 || items[0].Name != "demo" || !reflect.DeepEqual(items[0].Params, []string{"AuthKey"}) {
		t.Errorf("配置清单 %v", items)
	}
}
