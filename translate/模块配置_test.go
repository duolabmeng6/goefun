package translate_test

import (
	"reflect"
	"testing"

	"github.com/duolabmeng6/goefun/v3/translate"
)

// TestNewDeepL免费翻译 验证DeepL免费翻译的语言映射和初始化参数约定。
func TestNewDeepL免费翻译(t *testing.T) {
	svc := translate.NewDeepL免费翻译()
	if got, want := svc.E取初始化参数(), []string{}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// TestNewDeepL翻译 验证DeepL翻译的语言映射和初始化参数约定。
func TestNewDeepL翻译(t *testing.T) {
	svc := translate.NewDeepL翻译("")
	if got, want := svc.E取初始化参数(), []string{"AuthKey"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// TestNewOpenAI翻译 验证OpenAI翻译的语言映射和初始化参数约定。
func TestNewOpenAI翻译(t *testing.T) {
	svc := translate.NewOpenAI翻译("", "")
	if got, want := svc.E取初始化参数(), []string{"prompt", "openai key"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
	if svc.Prompt == "" {
		t.Fatal("默认提示词缺失")
	}
}

// TestOpenAI翻译_配置检查 缺少凭据时OpenAI翻译返回错误及空译文。
func TestOpenAI翻译_配置检查(t *testing.T) {
	svc := translate.NewOpenAI翻译("", "")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}

// TestNew彩云小译 验证彩云小译的语言映射和初始化参数约定。
func TestNew彩云小译(t *testing.T) {
	svc := translate.New彩云小译("")
	if got, want := svc.E取初始化参数(), []string{"Token"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// Test彩云小译_配置检查 缺少凭据时彩云小译返回错误及空译文。
func Test彩云小译_配置检查(t *testing.T) {
	svc := translate.New彩云小译("")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}

// TestNew必应免费翻译 验证必应免费翻译的语言映射和初始化参数约定。
func TestNew必应免费翻译(t *testing.T) {
	svc := translate.New必应免费翻译()
	if got, want := svc.E取初始化参数(), []string{}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// TestNew搜狗免费翻译 验证搜狗免费翻译的语言映射和初始化参数约定。
func TestNew搜狗免费翻译(t *testing.T) {
	svc := translate.New搜狗免费翻译()
	if got, want := svc.E取初始化参数(), []string{}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// TestNew有道翻译 验证有道翻译的语言映射和初始化参数约定。
func TestNew有道翻译(t *testing.T) {
	svc := translate.New有道翻译("", "")
	if got, want := svc.E取初始化参数(), []string{"appKey", "appSecret"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// Test有道翻译_配置检查 缺少凭据时有道翻译返回错误及空译文。
func Test有道翻译_配置检查(t *testing.T) {
	svc := translate.New有道翻译("", "")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}

// TestNew火山翻译 验证火山翻译的语言映射和初始化参数约定。
func TestNew火山翻译(t *testing.T) {
	svc := translate.New火山翻译("", "")
	if got, want := svc.E取初始化参数(), []string{"AccessKey", "SecretKey"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// Test火山翻译_配置检查 缺少凭据时火山翻译返回错误及空译文。
func Test火山翻译_配置检查(t *testing.T) {
	svc := translate.New火山翻译("", "")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}

// TestNew爱词霸免费翻译 验证爱词霸免费翻译的语言映射和初始化参数约定。
func TestNew爱词霸免费翻译(t *testing.T) {
	svc := translate.New爱词霸免费翻译()
	if got, want := svc.E取初始化参数(), []string{}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// TestNew百度翻译 验证百度翻译的语言映射和初始化参数约定。
func TestNew百度翻译(t *testing.T) {
	svc := translate.New百度翻译("", "")
	if got, want := svc.E取初始化参数(), []string{"appid", "secret"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// Test百度翻译_配置检查 缺少凭据时百度翻译返回错误及空译文。
func Test百度翻译_配置检查(t *testing.T) {
	svc := translate.New百度翻译("", "")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}

// TestNew系统翻译 验证系统翻译的语言映射和初始化参数约定。
func TestNew系统翻译(t *testing.T) {
	svc := translate.New系统翻译()
	if got, want := svc.E取初始化参数(), []string{}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en_US" {
		t.Error("英语映射不符")
	}
}

// TestNew腾讯翻译 验证腾讯翻译的语言映射和初始化参数约定。
func TestNew腾讯翻译(t *testing.T) {
	svc := translate.New腾讯翻译("", "")
	if got, want := svc.E取初始化参数(), []string{"SecretId", "SecretKey"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// Test腾讯翻译_配置检查 缺少凭据时腾讯翻译返回错误及空译文。
func Test腾讯翻译_配置检查(t *testing.T) {
	svc := translate.New腾讯翻译("", "")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}

// TestNew阿里云免费翻译 验证阿里云免费翻译的语言映射和初始化参数约定。
func TestNew阿里云免费翻译(t *testing.T) {
	svc := translate.New阿里云免费翻译()
	if got, want := svc.E取初始化参数(), []string{}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// TestNew阿里云翻译 验证阿里云翻译的语言映射和初始化参数约定。
func TestNew阿里云翻译(t *testing.T) {
	svc := translate.New阿里云翻译("", "")
	if got, want := svc.E取初始化参数(), []string{"Access Key ID", "Access Key Secret"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// Test阿里云翻译_配置检查 缺少凭据时阿里云翻译返回错误及空译文。
func Test阿里云翻译_配置检查(t *testing.T) {
	svc := translate.New阿里云翻译("", "")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}

// Test服务语言表属性 验证九个共享语言表的服务只在自动检测值上有区别，实例间可以独立修改。
func Test服务语言表属性(t *testing.T) {
	base := translate.NewDeepL翻译("").E语言转转换键值
	for _, tc := range []struct {
		name  string
		codes map[string]string
		auto  string
	}{

		{"DeepL免费翻译", translate.NewDeepL免费翻译().E语言转转换键值, ""},
		{"DeepL翻译", translate.NewDeepL翻译("").E语言转转换键值, ""},
		{"OpenAI翻译", translate.NewOpenAI翻译("", "").E语言转转换键值, "auto"},
		{"必应免费翻译", translate.New必应免费翻译().E语言转转换键值, ""},
		{"搜狗免费翻译", translate.New搜狗免费翻译().E语言转转换键值, ""},
		{"爱词霸免费翻译", translate.New爱词霸免费翻译().E语言转转换键值, ""},
		{"腾讯翻译", translate.New腾讯翻译("", "").E语言转转换键值, "auto"},
		{"阿里云免费翻译", translate.New阿里云免费翻译().E语言转转换键值, "auto"},
		{"阿里云翻译", translate.New阿里云翻译("", "").E语言转转换键值, "auto"},
	} {
		if len(tc.codes) != len(base) || tc.codes["Auto"] != tc.auto {
			t.Fatalf("%s 自动检测值不符", tc.name)
		}
		for k, v := range base {
			if k != "Auto" && tc.codes[k] != v {
				t.Fatalf("%s 语言 %s", tc.name, k)
			}
		}
		delete(tc.codes, "English")
		if base["English"] != "en" {
			t.Fatalf("%s 的修改影响了其他实例", tc.name)
		}
	}
}
