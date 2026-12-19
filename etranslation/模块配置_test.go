package etranslation_test

import (
	"reflect"
	"testing"

	"github.com/duolabmeng6/goefun/v2/etranslation"
)

// TestNewDeepL免费翻译 验证DeepL免费翻译的语言映射和初始化参数约定。
func TestNewDeepL免费翻译(t *testing.T) {
	svc := etranslation.NewDeepL免费翻译()
	if got, want := svc.E取初始化参数(), []string{}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// TestNewDeepL翻译 验证DeepL翻译的语言映射和初始化参数约定。
func TestNewDeepL翻译(t *testing.T) {
	svc := etranslation.NewDeepL翻译("")
	if got, want := svc.E取初始化参数(), []string{"AuthKey"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// TestNewOpenAI翻译 验证OpenAI翻译的语言映射和初始化参数约定。
func TestNewOpenAI翻译(t *testing.T) {
	svc := etranslation.NewOpenAI翻译("", "")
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
	svc := etranslation.NewOpenAI翻译("", "")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}

// TestNew彩云小译 验证彩云小译的语言映射和初始化参数约定。
func TestNew彩云小译(t *testing.T) {
	svc := etranslation.New彩云小译("")
	if got, want := svc.E取初始化参数(), []string{"Token"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// Test彩云小译_配置检查 缺少凭据时彩云小译返回错误及空译文。
func Test彩云小译_配置检查(t *testing.T) {
	svc := etranslation.New彩云小译("")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}

// TestNew必应免费翻译 验证必应免费翻译的语言映射和初始化参数约定。
func TestNew必应免费翻译(t *testing.T) {
	svc := etranslation.New必应免费翻译()
	if got, want := svc.E取初始化参数(), []string{}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// TestNew搜狗免费翻译 验证搜狗免费翻译的语言映射和初始化参数约定。
func TestNew搜狗免费翻译(t *testing.T) {
	svc := etranslation.New搜狗免费翻译()
	if got, want := svc.E取初始化参数(), []string{}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// TestNew有道翻译 验证有道翻译的语言映射和初始化参数约定。
func TestNew有道翻译(t *testing.T) {
	svc := etranslation.New有道翻译("", "")
	if got, want := svc.E取初始化参数(), []string{"appKey", "appSecret"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// Test有道翻译_配置检查 缺少凭据时有道翻译返回错误及空译文。
func Test有道翻译_配置检查(t *testing.T) {
	svc := etranslation.New有道翻译("", "")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}

// TestNew火山翻译 验证火山翻译的语言映射和初始化参数约定。
func TestNew火山翻译(t *testing.T) {
	svc := etranslation.New火山翻译("", "")
	if got, want := svc.E取初始化参数(), []string{"AccessKey", "SecretKey"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// Test火山翻译_配置检查 缺少凭据时火山翻译返回错误及空译文。
func Test火山翻译_配置检查(t *testing.T) {
	svc := etranslation.New火山翻译("", "")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}

// TestNew爱词霸免费翻译 验证爱词霸免费翻译的语言映射和初始化参数约定。
func TestNew爱词霸免费翻译(t *testing.T) {
	svc := etranslation.New爱词霸免费翻译()
	if got, want := svc.E取初始化参数(), []string{}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// TestNew百度翻译 验证百度翻译的语言映射和初始化参数约定。
func TestNew百度翻译(t *testing.T) {
	svc := etranslation.New百度翻译("", "")
	if got, want := svc.E取初始化参数(), []string{"appid", "secret"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// Test百度翻译_配置检查 缺少凭据时百度翻译返回错误及空译文。
func Test百度翻译_配置检查(t *testing.T) {
	svc := etranslation.New百度翻译("", "")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}

// TestNew系统翻译 验证系统翻译的语言映射和初始化参数约定。
func TestNew系统翻译(t *testing.T) {
	svc := etranslation.New系统翻译()
	if got, want := svc.E取初始化参数(), []string{}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en_US" {
		t.Error("英语映射不符")
	}
}

// TestNew腾讯翻译 验证腾讯翻译的语言映射和初始化参数约定。
func TestNew腾讯翻译(t *testing.T) {
	svc := etranslation.New腾讯翻译("", "")
	if got, want := svc.E取初始化参数(), []string{"SecretId", "SecretKey"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// Test腾讯翻译_配置检查 缺少凭据时腾讯翻译返回错误及空译文。
func Test腾讯翻译_配置检查(t *testing.T) {
	svc := etranslation.New腾讯翻译("", "")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}

// TestNew阿里云免费翻译 验证阿里云免费翻译的语言映射和初始化参数约定。
func TestNew阿里云免费翻译(t *testing.T) {
	svc := etranslation.New阿里云免费翻译()
	if got, want := svc.E取初始化参数(), []string{}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// TestNew阿里云翻译 验证阿里云翻译的语言映射和初始化参数约定。
func TestNew阿里云翻译(t *testing.T) {
	svc := etranslation.New阿里云翻译("", "")
	if got, want := svc.E取初始化参数(), []string{"Access Key ID", "Access Key Secret"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// Test阿里云翻译_配置检查 缺少凭据时阿里云翻译返回错误及空译文。
func Test阿里云翻译_配置检查(t *testing.T) {
	svc := etranslation.New阿里云翻译("", "")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}
