package translate

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// translationSample 在内存中提供指定响应，并只保留验证所需的调用信息。
type translationSample struct {
	reply   string
	token   bool
	fail    bool
	actions []string
	request string
}

// Get 记录查询地址。需要两次请求的服务先取得本地占位令牌。
func (s *translationSample) Get(address string, headers ...interface{}) (string, error) {
	for _, h := range headers {
		if m, ok := h.(map[string]string); ok {
			for key := range m {
				if strings.EqualFold(key, "Cookie") {
					return "", errors.New("翻译请求不应携带预设会话")
				}
			}
		}
	}
	s.actions = append(s.actions, "GET")
	s.request = address
	if s.fail {
		return "", errors.New("本地模拟失败")
	}
	if s.token {
		return "local", nil
	}
	return s.reply, nil
}

// Post 记录固定样本中的请求正文，模拟服务正常应答或网络错误。
func (s *translationSample) Post(_ string, value interface{}, _ ...interface{}) (string, error) {
	s.actions = append(s.actions, "POST")
	switch v := value.(type) {
	case string:
		s.request = v
	case []byte:
		s.request = string(v)
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return "", err
		}
		s.request = string(b)
	}
	if s.fail {
		return "", errors.New("本地模拟失败")
	}
	return s.reply, nil
}

// useTranslationSample 在当前串行示例或测试中隔离网页调用，返回恢复函数。
func useTranslationSample(s *translationSample) func() {
	old := newTranslationClient
	newTranslationClient = func() translationClient { return s }
	return func() { newTranslationClient = old }
}

// 用包内的固定应答验证DeepL免费翻译的译文提取，未发送网络请求。
func ExampleDeepL免费翻译_E翻译() {
	sample := &translationSample{reply: `{"result":{"texts":[{"text":"你好"}]}}`}
	defer useTranslationSample(sample)()
	service := NewDeepL免费翻译()
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
	// Output:
	// 你好
}

// 用包内的固定应答验证DeepL翻译的译文提取，未发送网络请求。
func ExampleDeepL翻译_E翻译() {
	sample := &translationSample{reply: `{"translations":[{"text":"你好"}]}`}
	defer useTranslationSample(sample)()
	service := NewDeepL翻译("sample")
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
	// Output:
	// 你好
}

// 用包内的固定应答验证百度翻译的译文提取，未发送网络请求。
func ExampleNew百度翻译_response() {
	sample := &translationSample{reply: `{"trans_result":[{"dst":"你好"}]}`}
	defer useTranslationSample(sample)()
	service := New百度翻译("demo", "sample")
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
	// Output:
	// 你好
}

// 用包内的固定应答验证有道翻译的译文提取，未发送网络请求。
func ExampleNew有道翻译_response() {
	sample := &translationSample{reply: `{"translation":"你好"}`}
	defer useTranslationSample(sample)()
	service := New有道翻译("demo", "sample")
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
	// Output:
	// 你好
}

// 用包内的固定应答验证彩云小译的译文提取，未发送网络请求。
func ExampleNew彩云小译_response() {
	sample := &translationSample{reply: `{"target":"你好"}`}
	defer useTranslationSample(sample)()
	service := New彩云小译("sample")
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
	// Output:
	// 你好
}

// 用包内的固定应答验证必应免费翻译的译文提取，未发送网络请求。
func ExampleNew必应免费翻译_response() {
	sample := &translationSample{reply: `[{"translations":[{"text":"你好"}]}]`, token: true}
	defer useTranslationSample(sample)()
	service := New必应免费翻译()
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
	// Output:
	// 你好
}

// 用包内的固定应答验证搜狗免费翻译的译文提取，未发送网络请求。
func ExampleNew搜狗免费翻译_response() {
	sample := &translationSample{reply: `{"dit":"你好"}`}
	defer useTranslationSample(sample)()
	service := New搜狗免费翻译()
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
	// Output:
	// 你好
}

// 用包内的固定应答验证阿里云免费翻译的译文提取，未发送网络请求。
func ExampleNew阿里云免费翻译_response() {
	sample := &translationSample{reply: `{"data":{"translateText":"你&amp;好"}}`}
	defer useTranslationSample(sample)()
	service := New阿里云免费翻译()
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
	// Output:
	// 你&好
}

// 用包内的固定应答验证爱词霸免费翻译的译文提取，未发送网络请求。
func ExampleNew爱词霸免费翻译_response() {
	sample := &translationSample{reply: `{"content":{"out":"你好"}}`}
	defer useTranslationSample(sample)()
	service := New爱词霸免费翻译()
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
	// Output:
	// 你好
}

// 查看签名文本的字节截取规则。
func ExampleNew有道翻译_truncate() {
	svc := New有道翻译("", "")
	fmt.Println(svc.Truncate("1234567890abc1234567890"))
	// Output:
	// 1234567890231234567890
}

// 用本地样本核对摘要的十六进制长度。
func ExampleNew有道翻译_digest() {
	svc := New有道翻译("", "")
	fmt.Println(len(svc.Encrypt("sample")))
	// Output:
	// 64
}
