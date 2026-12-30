package translate_test

import (
	"fmt"
	"math/rand"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/translate"
	"github.com/duolabmeng6/goefun/v2/translate/system"
)

// 回调服务 在列举过程中注销自身，验证注册表在调用外部方法前释放锁。
type 回调服务 struct {
	*system.E系统翻译
	表  *translate.E翻译
	参数 []string
}

// E取初始化参数 返回一份可由调用者验证的共享切片。
func (s *回调服务) E取初始化参数() []string {
	s.表.E注册服务("临时", nil)
	return s.参数
}

// Test注册表快照属性 检查零值、反复替换、删除、可重入与返回值隔离。
func Test注册表快照属性(t *testing.T) {
	var services translate.E翻译
	r := rand.New(rand.NewSource(61))
	model := map[string]translate.E翻译模块{}
	for i := 0; i < 600; i++ {
		key := fmt.Sprint(r.Intn(30))
		if r.Intn(3) == 0 {
			services.E注册服务(key, nil)
			delete(model, key)
		} else {
			model[key] = system.New系统翻译()
			services.E注册服务(key, model[key])
		}
		names := services.E列出翻译模块()
		items := services.E列出翻译模块和初始化参数()
		if !sort.StringsAreSorted(names) || len(names) != len(model) || len(items) != len(names) {
			t.Fatal(i, names)
		}
		for j, n := range names {
			if n != items[j].Name || !services.E模块是否存在(n) || services.E取翻译模块(n) != model[n] || (j > 0 && names[j-1] == n) {
				t.Fatal(i, n)
			}
		}
	}
	svc := &回调服务{system.New系统翻译(), &services, []string{"name"}}
	services.E注册服务("临时", svc)
	for _, item := range services.E列出翻译模块和初始化参数() {
		if item.Name == "临时" {
			item.Params[0] = "修改"
		}
	}
	testcheck.Requiref(t, !services.E模块是否存在("临时") && reflect.DeepEqual(svc.参数, []string{"name"}), "参数快照不独立或回调未完成")
}

// Test注册表并发属性 在不同注册名上同时读取、覆盖和注销，检查最终状态和快照次序。
func Test注册表并发属性(t *testing.T) {
	reg := translate.New翻译()
	var group sync.WaitGroup
	for i := 0; i < 8; i++ {
		group.Add(1)
		go func(name string) {
			defer group.Done()
			for j := 0; j < 100; j++ {
				reg.E注册服务(name, system.New系统翻译())
				testcheck.Checkf(t, reg.E模块是否存在(name) && sort.StringsAreSorted(reg.E列出翻译模块()), "丢失注册或次序错误")
				reg.E列出翻译模块和初始化参数()
				reg.E注册服务(name, nil)
			}
		}(fmt.Sprint(i))
	}
	group.Wait()
	testcheck.Requiref(t, len(reg.E列出翻译模块()) == 0, "残留注册")
}

// Test语言优先级属性 将单次扫描与原有 Unicode 正则的独立匹配结果对照。
func Test语言优先级属性(t *testing.T) {
	ja := regexp.MustCompile(`[\p{Hiragana}\p{Katakana}]`)
	zh := regexp.MustCompile(`\p{Han}`)
	ko := regexp.MustCompile(`\p{Hangul}`)
	alphabet := []string{"", "日", "汉", "𠀀", "a", "카", "チ", "さ", "\xff", "。", "😀"}
	for _, x := range alphabet {
		for _, y := range alphabet {
			for _, z := range alphabet {
				input := strings.Join([]string{x, y, z}, "")
				want := "en_US"
				switch {
				case ja.MatchString(input):
					want = "ja_JP"
				case zh.MatchString(input):
					want = "zh_CN"
				case ko.MatchString(input):
					want = "ko_KR"
				}
				if got := translate.E内容语言类型检测(input); got != want {
					t.Fatalf("%q 得到 %s，期望 %s", input, got, want)
				}
			}
		}
	}
}

// Test区域标识映射属性 轮换映射的插入顺序，检查首条区域记录和英文名称的匹配优先级。
func Test区域标识映射属性(t *testing.T) {
	list := translate.G语言列表{E语言数组: []translate.E语言列表结构{
		{LocaleIdentifier: "en_US", EnglishName: "English"},
		{LocaleIdentifier: "en_US", EnglishName: "Other"},
		{LocaleIdentifier: "empty"},
		{LocaleIdentifier: "empty", EnglishName: "English"},
		{LocaleIdentifier: "es_ES", EnglishName: "Spanish"},
	}}
	check := func(locale string, codes map[string]string, want string) {
		t.Helper()
		if got := list.E从区域标识取接口标识(locale, codes); got != want {
			t.Fatalf("区域 %q 映射 %q 得到 %q，期望 %q", locale, codes, got, want)
		}
	}
	entries := []struct{ key, code string }{
		{"english", "lower"}, {"ENGLISH", "upper"}, {"EnGlish", "mixed"},
		{"English", "exact"}, {"Other", "second"}, {"", "blank"}, {"ſpanish", "es"},
	}
	for start := range entries {
		codes := make(map[string]string, len(entries))
		for i := range entries {
			entry := entries[(start+i)%len(entries)]
			codes[entry.key] = entry.code
		}
		check("en_US", codes, "exact")
		check("empty", codes, "empty")
		check("en_us", codes, "en_us")
		check("es_ES", codes, "es")
		codes["English"] = ""
		check("en_US", codes, "")
		delete(codes, "English")
		check("en_US", codes, "upper")
		codes["ENGLISH"] = ""
		check("en_US", codes, "")
	}
	check("en_US", nil, "en_US")
	check("en_US", map[string]string{"Other": "second"}, "en_US")
}
