// Package httpclient 提供含请求头、Cookie 和代理设置的 HTTP 客户端。
//
// 客户端跳过 TLS 证书校验且会打印请求地址。仅在可信环境使用，避免发送敏感数据。
package httpclient

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strings"
	"time"

	"github.com/duolabmeng6/goefun/v3/clock"
	"github.com/duolabmeng6/goefun/v3/console"
	"github.com/duolabmeng6/goefun/v3/convert"
	"github.com/duolabmeng6/goefun/v3/cookiejar"
	"github.com/duolabmeng6/goefun/v3/encoding"
	gofile "github.com/duolabmeng6/goefun/v3/file"
	"github.com/duolabmeng6/goefun/v3/random"
	"github.com/duolabmeng6/goefun/v3/text"
)

// Ehttp 保存一次会话的请求设置和最近响应。使用 [NewHttp] 创建，不宜并发共用。
type Ehttp struct {
	client         *http.Client
	transport      *http.Transport
	Headers        http.Header
	Timeout        int
	Response       *http.Response
	Cookies        *cookiejar.Jar
	状态码            int
	cookieFilePath string
	// E重定向方式 为 0 时保留响应，1 时另记跳转地址，2 时跟随 301 和 302。
	E重定向方式 int
	// Location 保存记录到的跳转地址。
	Location string
	// E代理方式 为 1 时暂时忽略实例代理。
	E代理方式 int
	// Proxy 保存实例代理地址。
	Proxy string
	// ProxyAuth 保存代理凭据。
	ProxyAuth string
	// 全局头信息 由设置方法维护。
	全局头信息 string
	// 默认头信息 在初始化时写入。
	默认头信息 string
	// TimeOut 是本次请求的超时秒数。
	TimeOut int
}

// E设置本次不使用代理 暂时停用当前实例的代理，返回同一实例。正常读完响应并重置后恢复原代理配置。
func (this *Ehttp) E设置本次不使用代理() *Ehttp {
	this.E代理方式 = 1
	return this
}

// E设置超时时间 设置本次请求超时秒数并返回同一实例。与 [Ehttp.SetTimeOut] 相同。
func (this *Ehttp) E设置超时时间(超时时间 int) *Ehttp {
	this.TimeOut = 超时时间
	return this
}

// reset 在完成请求后恢复 15 秒超时、自动重定向和实例级代理，保留响应和 Cookie。
func (this *Ehttp) reset() *Ehttp {
	this.TimeOut = 15
	this.E重定向方式 = 2
	this.E代理方式 = 0
	return this
}

// Get 发送 GET 请求并将正文作为字符串返回。网络错误通过 error 返回，HTTP 状态请查 [Ehttp.E取状态码]。
//
// 只有提供至少两个可选参数时，第一个才作为附加请求头使用。建议用 [Ehttp.E设置全局头信息] 指定请求头。
func (this *Ehttp) Get(url string, v ...interface{}) (string, error) {
	var 附加头信息 string
	if len(v) > 1 {
		附加头信息 = convert.E到文本(v[0])
	}

	body, err := this.E访问(
		url,
		"GET",
		"",
		附加头信息,
	)

	return string(body), err
}

// GetByte 发送 GET 请求并返回正文和读取错误。与 [Ehttp.Get] 使用相同的可选参数规则。
//
// [Ehttp.E访问] 可能对响应转码，返回的字节可能与原始响应不同。
func (this *Ehttp) GetByte(url string, v ...interface{}) ([]byte, error) {
	var 附加头信息 string
	if len(v) > 1 {
		附加头信息 = convert.E到文本(v[0])
	}

	body, err := this.E访问(
		url,
		"GET",
		"",
		附加头信息,
	)

	return body, err
}

// PostByte 提交非 nil 的字符串或映射，返回可能经过转码的正文和请求错误。
//
// 请求头含有 “Content-Type: application/json” 时将映射编码为 JSON，否则用 & 连接未转义的键值对。附加头以最后一个字符串或映射为准。含有 @file: 的正文会触发 [Ehttp.E访问] 的本地文件读取逻辑，只能使用可信输入。
func (this *Ehttp) PostByte(url string, s interface{}, headers ...interface{}) ([]byte, error) {
	附加头信息 := this._附加协议头处理(headers...)
	//检查 s 的类型如果是string 则直接使用 如果是map 则转换为string
	提交数据 := ""
	if reflect.TypeOf(s).Kind() == reflect.Map {
		// 检查 附加头信息 和 全局头信息是否包含 Content-Type 如果是 json 则转换为json
		if strings.Contains(附加头信息, "Content-Type: application/json") || strings.Contains(this.全局头信息, "Content-Type: application/json") {
			marshal, _ := json.Marshal(s)
			提交数据 = string(marshal)
		} else {
			var mapData map[string]interface{}
			convert.E到结构体(s, &mapData)
			lines := make([]string, 0)
			for k, v := range mapData {
				lines = append(lines, fmt.Sprintf("%s=%v", k, v))
			}
			提交数据 = strings.Join(lines, "&")
		}
	}
	if reflect.TypeOf(s).Kind() == reflect.String {
		提交数据 = s.(string)
	}

	body, err := this.E访问(
		url,
		"POST",
		提交数据,
		附加头信息,
	)

	return body, err
}

// _附加协议头处理 将最后一组字符串或映射转换为换行分隔的请求头。参数不能为 nil。
func (this *Ehttp) _附加协议头处理(v ...interface{}) string {
	var 附加头信息 string
	for _, item := range v {
		itemType := reflect.TypeOf(item)
		if itemType.Kind() == reflect.String {
			附加头信息 = item.(string)
		}
		if itemType.Kind() == reflect.Map {
			var mapData map[string]interface{}
			convert.E到结构体(item, &mapData)
			lines := make([]string, 0)
			for k, v := range mapData {
				lines = append(lines, fmt.Sprintf("%s: %v", k, v))
			}
			附加头信息 = strings.Join(lines, "\n")
		}
	}
	return 附加头信息
}

// Post 以 [Ehttp.PostByte] 的规则发送 POST 请求，将响应按字符串返回。请求失败时检查 error。
func (this *Ehttp) Post(url string, s interface{}, headers ...interface{}) (string, error) {
	body, err := this.PostByte(url, s, headers...)
	return string(body), err
}

// PostFile 用 multipart/form-data 提交映射中的字符串字段，返回原始正文和错误。
//
// 字段值不能为 nil。此方法把文件路径当作普通文本发送。上传文件内容请使用 [Ehttp.E访问] 的文件字段语法。
func (this *Ehttp) PostFile(url string, s interface{}, headers ...interface{}) ([]byte, error) {
	this.setObj()
	附加头信息 := this._附加协议头处理(headers...)
	访问方法 := "POST"
	发送文本 := ""
	t := clock.New时间统计类()

	var req *http.Request
	var err error
	var 文件上传头信息 string
	文件上传头信息 = ""

	buffer := new(bytes.Buffer)
	writer := multipart.NewWriter(buffer)
	// 分析s中的数据
	var mapData map[string]interface{}
	convert.E到结构体(s, &mapData)
	for k, v := range mapData {
		//加入 form-data
		if reflect.TypeOf(v).Kind() == reflect.String {
			writer.WriteField(k, v.(string))
		}
	}
	writer.Close()

	if req, err = http.NewRequest("POST", url, buffer); err != nil {
		return nil, err
	}

	文件上传头信息 = "Content-Type:" + writer.FormDataContentType()
	填充来源地址 := "Referer:" + url
	_整理头信息 := this.默认头信息 + "\r\n" +
		填充来源地址 + "\r\n" +
		this.全局头信息 + "\r\n" +
		附加头信息 +
		"\r\n" +
		文件上传头信息

	arr := text.E分割文本(_整理头信息, "\n")
	for _, v := range arr {
		kk := text.E删首尾空(text.StrCut(v, "$:"))
		vv := text.E删首尾空(text.StrCut(v, ":$"))
		if kk == "" {
			continue
		}
		req.Header.Set(kk, vv)
	}
	//让程序自动处理gzip
	req.Header.Del("Accept-Encoding")

	//client := &http.Client{}
	resp, err := this.client.Do(req)
	if err != nil {
		console.E调试输出格式化("%s %s error:%s Time:%s ms \n", 访问方法, url, err.Error(), t.E取毫秒())

		return []byte{}, err
	}

	this.状态码 = resp.StatusCode
	//console.E调试输出(this)
	defer resp.Body.Close()

	content, err := io.ReadAll(resp.Body)
	//console.E调试输出(convert.E到文本(content))

	this.Response = resp

	//重定向的操作
	if this.E重定向方式 != 0 && (resp.StatusCode == 302 || resp.StatusCode == 301) {
		this.Location = resp.Header.Get("Location")
		console.E调试输出格式化("%s %s StatusCode:%d Time:%s ms \nLocation: %s\n", 访问方法, url, resp.StatusCode, t.E取毫秒(), this.Location)
		//自动处理重定向消息
		if this.E重定向方式 == 2 {
			return this.E访问(this.Location, "GET", 发送文本, 附加头信息)
		}
	} else {
		console.E调试输出格式化("%s %s StatusCode:%d Time:%s ms \n", 访问方法, url, resp.StatusCode, t.E取毫秒())
	}

	//if text.E判断文本(resp.Header.Get("Content-Type"),"UTF-8") {
	//
	//}else{
	//	content = convert.E到字节集(encoding.E文本编码转换(content, "", "utf-8"))
	//}

	this.cookie_save()
	this.reset()
	return content, err
}

// E访问 执行请求并返回响应正文和错误。访问方法仅在等于 “GET” 时发送 GET，其余按 POST 处理。
//
// 附加头按行分隔。含 @file: 的 POST 正文按 & 拆分，每段须形如 键=值，否则可能 panic。值为 @file:路径 时读取本地文件并上传，只能使用可信路径和正文。
//
// 响应类型未标注 UTF-8 时可能自动转码。状态码由 [Ehttp.E取状态码] 获取。读完响应通常会保存 Cookie 并重置临时设置。重定向方式为 2 时递归跟随 301 和 302，请避免循环地址。
func (this *Ehttp) E访问(url string, 访问方法 string, 发送文本 string, 附加头信息 string) ([]byte, error) {
	this.setObj()

	t := clock.New时间统计类()

	var req *http.Request
	var err error
	var 文件上传头信息 string
	文件上传头信息 = ""

	if 访问方法 == "GET" {
		req, err = http.NewRequest("GET", url, nil)
	} else {
		if strings.Contains(发送文本, "@file:") {
			// File uploading request.
			buffer := new(bytes.Buffer)
			writer := multipart.NewWriter(buffer)
			for _, item := range text.E分割文本(发送文本, "&") {
				array := text.E分割文本(item, "=")
				if len(array[1]) > 6 && array[1][0:6] == "@file:" {
					path := array[1][6:]
					if !gofile.E文件是否存在(path) {
						console.E调试输出格式化("%s %s error:%s Time:%s ms \n", 访问方法, url, text.E格式化文本(`"%s" 没有找到文件`, path), t.E取毫秒())

						return nil, errors.New(text.E格式化文本(`"%s" 没有找到文件`, path))
					}
					name := gofile.E文件取文件名(path, true)
					if file, err := writer.CreateFormFile(array[0], name); err == nil {
						if f, err := os.Open(path); err == nil {
							defer f.Close()
							if _, err = io.Copy(file, f); err != nil {
								return nil, err
							}
						} else {
							return nil, err
						}
					} else {
						return nil, err
					}
				} else {
					writer.WriteField(array[0], array[1])
				}
			}
			writer.Close()
			if req, err = http.NewRequest("POST", url, buffer); err != nil {
				return nil, err
			} else {
				文件上传头信息 = "Content-Type:" + writer.FormDataContentType()
			}
		} else {
			req, err = http.NewRequest("POST", url, strings.NewReader(发送文本))
		}

	}
	if err != nil {
		return []byte{}, err
	}

	填充来源地址 := "Referer:" + url

	_整理头信息 := this.默认头信息 + "\r\n" +
		填充来源地址 + "\r\n" +
		this.全局头信息 + "\r\n" +
		附加头信息 +
		文件上传头信息

	arr := text.E分割文本(_整理头信息, "\n")

	for _, v := range arr {
		kk := text.E删首尾空(text.StrCut(v, "$:"))
		vv := text.E删首尾空(text.StrCut(v, ":$"))
		if kk == "" {
			continue
		}
		req.Header.Set(kk, vv)
	}

	//让程序自动处理gzip
	req.Header.Del("Accept-Encoding")

	//client := &http.Client{}
	resp, err := this.client.Do(req)
	if err != nil {
		console.E调试输出格式化("%s %s error:%s Time:%s ms \n", 访问方法, url, err.Error(), t.E取毫秒())

		return []byte{}, err
	}

	this.状态码 = resp.StatusCode
	//console.E调试输出(this)
	defer resp.Body.Close()

	content, err := io.ReadAll(resp.Body)
	//console.E调试输出(convert.E到文本(content))

	this.Response = resp

	//重定向的操作
	if this.E重定向方式 != 0 && (resp.StatusCode == 302 || resp.StatusCode == 301) {
		this.Location = resp.Header.Get("Location")
		console.E调试输出格式化("%s %s StatusCode:%d Time:%s ms \nLocation: %s\n", 访问方法, url, resp.StatusCode, t.E取毫秒(), this.Location)
		//自动处理重定向消息
		if this.E重定向方式 == 2 {
			return this.E访问(this.Location, "GET", 发送文本, 附加头信息)
		}
	} else {
		console.E调试输出格式化("%s %s StatusCode:%d Time:%s ms \n", 访问方法, url, resp.StatusCode, t.E取毫秒())
	}

	if text.E判断文本(resp.Header.Get("Content-Type"), "UTF-8") {

	} else {
		content = convert.E到字节集(encoding.E文本编码转换(content, "", "utf-8"))
	}

	this.cookie_save()
	this.reset()
	if this.状态码 == 0 {
		return content, errors.New("访问失败")
	}

	return content, err
}

// E访问失败 判断最近记录的状态码是否在 200 和 302 之外。请求前也返回 true，网络错误应另外检查。
func (this *Ehttp) E访问失败() bool {
	if this.状态码 == 200 {
		return false
	} else {
		if this.状态码 == 302 {
			return false
		}
	}
	return true

}

// E取状态码 返回最近一次收到的 HTTP 状态码，尚无响应时返回 0。请求失败时可能保留先前的值。
func (this *Ehttp) E取状态码() int {
	return this.状态码
}

// GetLcation 读取最近响应中的 Location 头，缺少时返回空串。调用前须确保 Response 非 nil。
func (this *Ehttp) GetLcation() string {
	return this.Response.Header.Get("Location")
}

// E取头信息 按不区分大小写的名称取最近响应头的首个值。缺失时返回空串，Response 为 nil 时会 panic。
func (this *Ehttp) E取头信息(s string) string {
	return this.Response.Header.Get(s)
}

// E取所有头信息 将最近响应的每种头的首个值拼成以回车换行结尾的多行文本，行序不固定。Response 必须非 nil。
func (this *Ehttp) E取所有头信息() string {
	str := ""
	for k, v := range this.Response.Header {
		//E调试输出P(k,v)
		str = str + text.E格式化文本("%v: %v\r\n", k, v[0])
	}
	return str
}

// NewHttp 创建带独立 Cookie 容器和默认表单头的客户端。首次请求没有总超时，可先调用 [Ehttp.SetTimeOut]。
//
// 客户端会记录访问地址，且跳过 HTTPS 服务端证书校验。请仅在可信、隔离的环境中使用，不要在地址中放置凭据。
func NewHttp() *Ehttp {
	ehttp := new(Ehttp)
	ehttp.client = &http.Client{}
	ehttp.transport = &http.Transport{}
	ehttp.Cookies, _ = cookiejar.New(nil)
	ehttp.默认头信息 = `
		Accept : */*
		Accept-Language: zh-cn
		User-Agent: Mozilla/5.0 (Windows NT 10.0; WOW64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/69.0.3497.100 Safari/537.36
		Content-Type: application/x-www-form-urlencoded
`
	return ehttp
}

// setObj 按当前代理、Cookie 和超时重建传输层，禁用自动跳转并由调用方处理重定向。当前实现不校验 TLS 证书。
func (this *Ehttp) setObj() *Ehttp {

	trans := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   time.Duration(this.TimeOut) * time.Second,
			KeepAlive: time.Duration(this.TimeOut) * time.Second,
		}).DialContext,
		MaxIdleConns:        0,
		MaxIdleConnsPerHost: 100,
		MaxConnsPerHost:     2,
		IdleConnTimeout:     90 * time.Second,
		//TLSHandshakeTimeout指定等待TLS握手完成的最长时间。零值表示不设置超时。
		TLSHandshakeTimeout:   time.Duration(this.TimeOut) * time.Second,
		TLSClientConfig:       &tls.Config{InsecureSkipVerify: true},
		ExpectContinueTimeout: 1 * time.Second,
		//ResponseHeaderTimeout指定在发送完请求（包括其可能的主体）之后，
		//等待接收服务端的回复的头域的最大时间。零值表示不设置超时。
		ResponseHeaderTimeout: time.Duration(this.TimeOut) * time.Second,
		Proxy:                 nil,
		ProxyConnectHeader:    nil,
		//如果DisableKeepAlives为真，会禁止不同HTTP请求之间TCP连接的重用。
		DisableKeepAlives:  false,
		DisableCompression: false,
	}
	//this.Proxy = "http://127.0.0.1:8888"

	if this.E代理方式 == 1 || this.Proxy == "" {
		trans.Proxy = nil
	} else {
		trans.Proxy = func(_ *http.Request) (*url.URL, error) {
			return url.Parse(this.Proxy)
		}
		if len(this.ProxyAuth) > 3 && strings.Index(this.ProxyAuth, ":") > -1 {
			encodedAuth := base64.StdEncoding.EncodeToString([]byte(this.ProxyAuth))

			trans.ProxyConnectHeader = http.Header{
				"Proxy-Authorization": []string{"Basic " + encodedAuth},
			}
		} else {
			trans.ProxyConnectHeader = nil
		}
	}

	client := &http.Client{
		Transport: trans,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Jar:     this.Cookies,
		Timeout: time.Duration(this.TimeOut) * time.Second,
	}
	this.client = client
	this.transport = trans

	return this
}

// SetProxy 为当前实例设置代理地址和可选的用户凭据。省略协议时使用 http，凭据格式为用户名和密码以冒号分隔。
func (this *Ehttp) SetProxy(proxy string, proxyAuth string) *Ehttp {
	//检查 前面是否带有 http:// 或者 https:// 如果没有则自动添加 socks5:// 则不自动添加
	if strings.Index(proxy, "://") == -1 {
		proxy = "http://" + proxy
	}

	this.Proxy = proxy
	this.ProxyAuth = proxyAuth

	return this
}

// E设置全局HTTP代理 为当前实例的后续请求设置代理。参数与 [Ehttp.SetProxy] 相同。
func (this *Ehttp) E设置全局HTTP代理(proxy string, proxyAuth string) *Ehttp {
	return this.SetProxy(proxy, proxyAuth)
}

// SetTimeOut 按秒设置请求超时并返回当前实例。0 表示不设总超时，请求完成后通常会重置为 15 秒。
func (this *Ehttp) SetTimeOut(超时时间 int) *Ehttp {
	this.TimeOut = 超时时间
	return this
}

// E取伪造代理ip头信息 返回带随机 IPv4 文本的 X-Forwarded-For 头字符串，不发送请求。此类头不能作为可信身份依据。
func (this *Ehttp) E取伪造代理ip头信息() string {
	return "X-Forwarded-For: " + random.E取随机ip()
}

// SetGlobalHeaders 用换行分隔的头文本替换实例的全局请求头。传空串可清除。
func (this *Ehttp) SetGlobalHeaders(str string) *Ehttp {
	this.全局头信息 = str
	return this
}

// E设置全局头信息 将字符串或映射设置为当前实例的请求头，覆盖原全局头。参数不能为 nil。
func (this *Ehttp) E设置全局头信息(s interface{}) *Ehttp {
	全局头信息 := this._附加协议头处理(s)

	return this.SetGlobalHeaders(全局头信息)
}

// E设置自动管理cookie 加载指定文件中的 Cookie 并在后续请求结束时尝试保存。参见 [Ehttp.SetAutoSaveCookie]。
func (this *Ehttp) E设置自动管理cookie(cookie文件路径 string) *Ehttp {
	return this.SetAutoSaveCookie(cookie文件路径)
}

// SetAutoSaveCookie 立即尝试从指定文件加载 Cookie，随后在读完响应时写回。传空串停用持久化。
//
// 文件中包含明文会话数据，应限制访问权限。读取、解析和写入错误不会返回给调用者。
func (this *Ehttp) SetAutoSaveCookie(filepath string) *Ehttp {
	this.cookieFilePath = filepath
	this.cookie_load()
	return this
}

// cookie_load 从非空路径读取已保存的 Cookie，忽略读取和反序列化错误。
func (this *Ehttp) cookie_load() *Ehttp {
	if this.cookieFilePath == "" {
		return this
	}
	cdata := gofile.E读入文件(this.cookieFilePath)
	this.Cookies.JsonDeserialize(cdata)
	return this
}

// cookie_save 将非空的 Cookie 集合序列化到已配置的文件，忽略写入错误。
func (this *Ehttp) cookie_save() *Ehttp {
	if this.cookieFilePath == "" {
		return this
	}
	cdata, _ := this.Cookies.JsonSerialize()
	if len(cdata) == 2 {
		return this
	}
	gofile.E写到文件(this.cookieFilePath, cdata)
	return this
}
