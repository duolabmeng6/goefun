package langmap_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/langmap"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test独立语言映射 验证自动检测值可选，修改一份映射不会污染其他服务。
func Test独立语言映射(t *testing.T) {
	a, b := langmap.Codes(""), langmap.Codes("auto")
	testcheck.Requiref(t, len(a) == 216 && len(a) == len(b) && a["Auto"] == "" && b["Auto"] == "auto", "语言数量或自动检测值不匹配")
	for k, v := range a {
		if k != "Auto" && b[k] != v {
			t.Fatalf("语言映射不匹配 %s", k)
		}
		delete(a, k)
	}
	testcheck.Requiref(t, len(b) == 216 && langmap.Codes("")["English"] == "en", "修改影响了其他实例")
}

// 两个实例可为自动检测语言设置不同的代码。
func ExampleCodes() {
	fmt.Println(langmap.Codes("")["English"], langmap.Codes("auto")["Auto"])
	// Output:
	// en auto
}

// TestPair 核对源语言和目标语言的转换顺序、空编码及未知区域的回退结果。
func TestPair(t *testing.T) {
	codes := map[string]string{"English": "custom-en", "Simplified Chinese": ""}
	for _, tc := range []struct{ from, to, wantFrom, wantTo string }{
		{"en_US", "zh_CN", "custom-en", ""},
		{"zh_CN", "unknown", "", "unknown"},
		{"unknown", "en_US", "unknown", "custom-en"},
		{"en_us", "zh_CN", "en_us", ""},
	} {
		from, to := langmap.Pair(tc.from, tc.to, codes)
		if from != tc.wantFrom || to != tc.wantTo {
			t.Errorf("Pair(%q, %q) 得到 (%q, %q)，期望 (%q, %q)", tc.from, tc.to, from, to, tc.wantFrom, tc.wantTo)
		}
	}
}

// 将英语和简体中文的区域标识转换为服务所需的代码。
func ExamplePair() {
	fmt.Println(langmap.Pair("en_US", "zh_CN", langmap.Codes("auto")))
	// Output:
	// en zh
}

// Test专用语言编码 两个服务收录的语言名称相同，编码和修改必须相互独立。
func Test专用语言编码(t *testing.T) {
	b, v := langmap.BaiduCodes(), langmap.VolcengineCodes()
	if len(b) != 50 || len(v) != 50 || b["Classical Chinese"] != "wyw" || v["Classical Chinese"] != "lzh" {
		t.Fatal("服务编码遗漏")
	}
	for name, code := range b {
		testcheck.Requiref(t, code != "" && v[name] != "", "缺少 %q", name)
		delete(b, name)
	}
	testcheck.Requiref(t, len(v) == 50 && len(langmap.BaiduCodes()) == 50, "修改影响了别的服务")
	clear(v)
	testcheck.Requiref(t, len(langmap.VolcengineCodes()) == 50, "修改影响了后续实例")
}

// 繁体中文在百度翻译中的代码。
func ExampleBaiduCodes() {
	fmt.Println(langmap.BaiduCodes()["Traditional Chinese"])
	// Output: cht
}

// 繁体中文在火山翻译中的代码。
func ExampleVolcengineCodes() {
	fmt.Println(langmap.VolcengineCodes()["Traditional Chinese"])
	// Output: zh-Hant
}
