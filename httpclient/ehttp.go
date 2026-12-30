// Package httpclient 提供含请求头、Cookie 和代理设置的 HTTP 客户端。
//
// HTTPS 校验服务端证书。请求不会主动打印地址或响应。错误可能包含 URL，记录前请去除敏感字段。
package httpclient

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/publicsuffix"

	"github.com/duolabmeng6/goefun/v2/cookiejar"
	"github.com/duolabmeng6/goefun/v2/encoding"
	"github.com/duolabmeng6/goefun/v2/random"
)

// Ehttp 保存一次会话的请求设置和最近响应。使用 [NewHttp] 创建，不宜并发共用。
type Ehttp struct {
	client         *http.Client
	config         transportConfig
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

// E设置本次不使用代理 暂时停用当前实例的代理，返回同一实例。请求结束后恢复原代理配置。
func (c *Ehttp) E设置本次不使用代理() *Ehttp {
	c.E代理方式 = 1
	return c
}

// E设置超时时间 设置本次请求超时秒数并返回同一实例。与 [Ehttp.SetTimeOut] 相同。
func (c *Ehttp) E设置超时时间(超时时间 int) *Ehttp {
	return c.SetTimeOut(超时时间)
}

// reset 在完成请求后恢复 15 秒超时、自动重定向和实例级代理，保留响应和 Cookie。
func (c *Ehttp) reset() *Ehttp {
	c.TimeOut = 15
	c.E重定向方式 = 2
	c.E代理方式 = 0
	return c
}

// Get 发送 GET 请求并将正文作为字符串返回。网络错误通过 error 返回，HTTP 状态请查 [Ehttp.E取状态码]。
//
// 为保留原有调用约定，只有至少两个可选参数时才使用第一项请求头。也可以用 [Ehttp.E设置全局头信息] 指定。
func (c *Ehttp) Get(address string, v ...interface{}) (string, error) {
	data, err := c.GetByte(address, v...)
	return string(data), err
}

// GetByte 发送 GET 请求并返回正文和读取错误。与 [Ehttp.Get] 使用相同的可选参数规则。
// 二进制响应保留原始字节，文本的字符集处理见 [Ehttp.E访问]。
func (c *Ehttp) GetByte(address string, v ...interface{}) ([]byte, error) {
	var extra string
	if len(v) > 1 {
		extra = headerText(v[0])
	}
	return c.E访问(address, http.MethodGet, "", extra)
}

// PostByte 提交字符串、字节切片或映射，返回正文和请求错误。响应字符集处理见 [Ehttp.E访问]。
//
// 映射按 Content-Type 编为 JSON 或转义后的表单。字节切片原样发送，不解析文件标记。
// 字符串沿用 [Ehttp.E访问] 的文件字段语法，只能传入可信正文。附加头以最后一个字符串或映射为准。
func (c *Ehttp) PostByte(address string, s interface{}, headers ...interface{}) ([]byte, error) {
	defer c.reset()
	h := c.requestHeaders(headerText(headers...))
	value := reflect.ValueOf(s)
	switch value.Kind() {
	case reflect.String:
		return c.sendText(address, value.String(), h)
	case reflect.Slice:
		if value.Type().Elem().Kind() == reflect.Uint8 {
			return c.send(address, http.MethodPost, bytes.NewReader(value.Bytes()), h, true)
		}
	case reflect.Map:
		if isJSON(h) {
			data, err := json.Marshal(s)
			if err != nil {
				return nil, err
			}
			return c.send(address, http.MethodPost, bytes.NewReader(data), h, true)
		}
		fields, err := formFields(s, false)
		if err != nil {
			return nil, err
		}
		values := url.Values{}
		for k, v := range fields {
			values.Set(k, fmt.Sprint(v))
		}
		return c.send(address, http.MethodPost, strings.NewReader(values.Encode()), h, true)
	}
	return nil, fmt.Errorf("不支持的请求正文类型 %T", s)
}

// Post 以 [Ehttp.PostByte] 的规则发送 POST 请求，将响应按字符串返回。请求失败时检查 error。
func (c *Ehttp) Post(address string, s interface{}, headers ...interface{}) (string, error) {
	data, err := c.PostByte(address, s, headers...)
	return string(data), err
}

// PostFile 用 multipart/form-data 提交文本字段，返回原始正文和错误。
// 字符串键映射仅提交字符串及具名字符串。结构体和其他映射按 JSON 字段名提交其中的 JSON 字符串，忽略数字等非文本值。
// 文件路径作为普通文本发送，上传文件内容见 [Ehttp.E访问]。
func (c *Ehttp) PostFile(address string, s interface{}, headers ...interface{}) ([]byte, error) {
	defer c.reset()
	fields, err := formFields(s, true)
	if err != nil {
		return nil, err
	}
	var buffer bytes.Buffer
	w := multipart.NewWriter(&buffer)
	for k, v := range fields {
		if r := reflect.ValueOf(v); r.Kind() == reflect.String {
			if err = w.WriteField(k, r.String()); err != nil {
				return nil, err
			}
		}
	}
	if err = w.Close(); err != nil {
		return nil, err
	}
	h := c.requestHeaders(headerText(headers...))
	h.Set("Content-Type", w.FormDataContentType())
	return c.send(address, http.MethodPost, &buffer, h, false)
}

// formFields 将具名映射转换为表单字段，保留字符串的原始字节和整数精度。结构体按 JSON 标签取键名，jsonTextOnly 只从 JSON 中保留文本字段。
func formFields(v any, jsonTextOnly bool) (map[string]any, error) {
	value := reflect.ValueOf(v)
	if value.Kind() == reflect.Map && value.Type().Key().Kind() == reflect.String {
		fields := make(map[string]any, value.Len())
		iter := value.MapRange()
		for iter.Next() {
			item := iter.Value().Interface()
			switch reflect.ValueOf(item).Kind() {
			case reflect.Chan, reflect.Func, reflect.Complex64, reflect.Complex128, reflect.UnsafePointer:
				return nil, fmt.Errorf("不支持的表单字段类型 %T", item)
			}
			fields[iter.Key().String()] = item
		}
		return fields, nil
	}
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var fields map[string]any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	err = dec.Decode(&fields)
	// UseNumber 保留大整数精度，但 json.Number 的底层类型是字符串，不能据此把数字当作文本发出。
	if jsonTextOnly {
		for k, v := range fields {
			if _, ok := v.(string); !ok {
				delete(fields, k)
			}
		}
	}
	return fields, err
}

// headerText 按历史约定选择最后一项可用的请求头。映射中的换行不能生成额外字段。
func headerText(items ...any) string {
	for i := len(items) - 1; i >= 0; i-- {
		v := reflect.ValueOf(items[i])
		switch v.Kind() {
		case reflect.String:
			return v.String()
		case reflect.Map:
			fields, err := formFields(items[i], false)
			if err != nil {
				return ""
			}
			var out strings.Builder
			for k, val := range fields {
				s := fmt.Sprint(val)
				if !strings.ContainsAny(k, ":\r\n") && !strings.ContainsAny(s, "\r\n") {
					fmt.Fprintf(&out, "%s: %s\n", k, s)
				}
			}
			return out.String()
		}
	}
	return ""
}

// requestHeaders 将默认头、全局头和附加头依次叠加，只在首个冒号处分隔。
func (c *Ehttp) requestHeaders(extra string) http.Header {
	h := make(http.Header)
	for _, part := range []string{c.默认头信息, c.全局头信息, extra} {
		for line := range strings.Lines(part) {
			key, value, ok := strings.Cut(line, ":")
			if key = strings.TrimSpace(key); ok && key != "" {
				h.Set(key, strings.TrimSpace(value))
			}
		}
	}
	h.Del("Accept-Encoding")
	return h
}

// isJSON 判断最终的请求类型，忽略大小写和字符集参数。
func isJSON(h http.Header) bool {
	kind, _, _ := strings.Cut(h.Get("Content-Type"), ";")
	return strings.EqualFold(strings.TrimSpace(kind), "application/json")
}

// E访问 执行请求并返回响应正文和错误。访问方法为 GET 时发送 GET，其余按 POST 处理。
//
// 非 JSON 字符串正文支持“字段=@file:路径”上传本地文件，字段间用 & 分隔。此格式只用于可信输入。
// 普通二进制正文请传字节切片给 [Ehttp.PostByte]。二进制响应和未解开的内容编码不做字符集转换。
// 文本、JSON 等正文优先使用声明的字符集，缺少字符集或媒体类型时尝试检测。
// 未知字符集、无效的媒体类型和读取失败时得到的部分正文保留原字节。
// 跳转方式为 2 时最多跟随 10 次 301 或 302。请求完成后重置临时超时、代理和重定向设置。
func (c *Ehttp) E访问(address string, method string, body string, extra string) ([]byte, error) {
	defer c.reset()
	h := c.requestHeaders(extra)
	if method == http.MethodGet {
		return c.send(address, http.MethodGet, nil, h, true)
	}
	return c.sendText(address, body, h)
}

// sendText 仅处理明确的文件字段。普通文本和 JSON 中的标记内容按原文发送。
func (c *Ehttp) sendText(address, body string, h http.Header) ([]byte, error) {
	if isJSON(h) || !strings.Contains(body, "=@file:") {
		return c.send(address, http.MethodPost, strings.NewReader(body), h, true)
	}
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	for item := range strings.SplitSeq(body, "&") {
		name, value, ok := strings.Cut(item, "=")
		if !ok || name == "" {
			return nil, errors.New("文件表单缺少字段名或等号")
		}
		var err error
		if path, ok := strings.CutPrefix(value, "@file:"); ok {
			err = writeFile(w, name, path)
		} else {
			err = w.WriteField(name, value)
		}
		if err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	h.Set("Content-Type", w.FormDataContentType())
	return c.send(address, http.MethodPost, &b, h, true)
}

// writeFile 复制单个文件到表单，每个文件写完后立即释放句柄。
func writeFile(w *multipart.Writer, name, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	part, err := w.CreateFormFile(name, filepath.Base(path))
	if err != nil {
		return err
	}
	_, err = io.Copy(part, f)
	return err
}

// send 统一完成请求和响应处理。跨来源跳转不携带调用方附加头，Cookie 由 Jar 按目标地址选择。
func (c *Ehttp) send(address, method string, body io.Reader, h http.Header, decode bool) ([]byte, error) {
	c.Location = ""
	req, err := http.NewRequest(method, address, body)
	if err != nil {
		return nil, err
	}
	req.Header = h
	if _, ok := h["Referer"]; !ok {
		h.Set("Referer", req.URL.Scheme+"://"+req.URL.Host+req.URL.EscapedPath())
	}
	resp, err := c.session().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	c.Response, c.状态码 = resp, resp.StatusCode
	if c.E重定向方式 != 0 && (resp.StatusCode == 301 || resp.StatusCode == 302) {
		c.Location = resp.Header.Get("Location")
	}
	data, err := readResponse(resp)
	c.cookie_save()
	if decode && err == nil {
		data = decodeText(resp.Header, data)
	}
	return data, err
}

// responseBlock 暂存 64 KiB 未知长度的正文。每个块只在一个请求中使用，归还前清空。
type responseBlock [64 << 10]byte

var responseBlocks = sync.Pool{New: func() any { return new(responseBlock) }}

// readResponse 一直读到结尾，保留尾部字段和中断时收到的字节。
// 仅为 1 MiB 以内的明确长度预分配。额外预留 MinRead，避免最后一次读取触发扩容。
func readResponse(resp *http.Response) ([]byte, error) {
	if n := resp.ContentLength; n >= 0 {
		if n <= bytes.MinRead || n > 1<<20 {
			return io.ReadAll(resp.Body)
		}
		buf := bytes.NewBuffer(make([]byte, 0, n+bytes.MinRead))
		_, err := buf.ReadFrom(resp.Body)
		return buf.Bytes(), err
	}
	// 单次最多归还 16 块，避免一次大下载在池中留下整份正文的空间。
	const reuse = 16
	blocks := make([]*responseBlock, 0, reuse)
	var err error
	size := 0
	for err == nil {
		block := responseBlocks.Get().(*responseBlock)
		blocks = append(blocks, block)
		for offset := 0; offset < len(block) && err == nil; {
			var n int
			n, err = resp.Body.Read(block[offset:])
			offset += n
			size += n
		}
	}
	data := make([]byte, size)
	for i, block := range blocks {
		copy(data[i*len(block):], block[:])
		if i < reuse {
			clear(block[:])
			responseBlocks.Put(block)
		}
	}
	if err == io.EOF {
		err = nil
	}
	return data, err
}

// decodeText 只对文本正文进行字符集转换。已由传输层解压的响应不再带原 Content-Encoding。
func decodeText(h http.Header, data []byte) []byte {
	if len(data) == 0 {
		return data
	}
	for _, ce := range h.Values("Content-Encoding") {
		if ce != "" && !strings.EqualFold(ce, "identity") {
			return data
		}
	}
	media := h.Get("Content-Type")
	if _, param, ok := strings.Cut(media, ";"); ok && strings.EqualFold(strings.TrimSpace(param), "charset=utf-8") {
		return data
	}
	kind, params, err := mime.ParseMediaType(media)
	if err != nil && media != "" {
		return data
	}
	switch kind {
	case "", "application/json", "application/xml", "application/javascript", "application/x-www-form-urlencoded":
	default:
		if !strings.HasPrefix(kind, "text/") && !strings.HasSuffix(kind, "+json") && !strings.HasSuffix(kind, "+xml") {
			return data
		}
	}
	label := params["charset"]
	if label == "" {
		label = encoding.E编码_检测(data)
	}
	if label == "" || strings.EqualFold(label, "utf-8") || strings.EqualFold(label, "utf8") {
		return data
	}
	return []byte(encoding.E文本编码转换(string(data), label, "utf-8"))
}

// E访问失败 判断最近记录的状态码是否在 200 和 302 之外。请求前也返回 true，网络错误应另外检查。
func (c *Ehttp) E访问失败() bool { return c.状态码 != 200 && c.状态码 != 302 }

// E取状态码 返回最近一次收到的 HTTP 状态码，尚无响应时返回 0。请求失败时可能保留先前的值。
func (c *Ehttp) E取状态码() int { return c.状态码 }

// GetLcation 读取最近响应中的 Location 头，缺少时返回空串。
func (c *Ehttp) GetLcation() string { return c.E取头信息("Location") }

// E取头信息 按不区分大小写的名称取最近响应头的首个值。缺失或暂无响应时返回空串。
func (c *Ehttp) E取头信息(s string) string {
	if c.Response == nil {
		return ""
	}
	return c.Response.Header.Get(s)
}

// E取所有头信息 将最近响应的每种头的首个值拼成以回车换行结尾的多行文本。暂无响应时返回空串。
func (c *Ehttp) E取所有头信息() string {
	if c.Response == nil {
		return ""
	}
	var out strings.Builder
	for k, v := range c.Response.Header {
		if len(v) > 0 {
			fmt.Fprintf(&out, "%s: %s\r\n", k, v[0])
		}
	}
	return out.String()
}

// NewHttp 创建带独立 Cookie 容器和默认表单头的客户端。首次请求没有总超时，可先调用 [Ehttp.SetTimeOut]。
// HTTPS 使用系统信任的证书。Cookie 使用公共后缀表隔离不同站点。请通过不同实例隔离会话。
func NewHttp() *Ehttp {
	jar, _ := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	return &Ehttp{Cookies: jar, 默认头信息: `Accept: */*
Accept-Language: zh-cn
User-Agent: Mozilla/5.0 (Windows NT 10.0; WOW64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/69.0.3497.100 Safari/537.36
Content-Type: application/x-www-form-urlencoded`}
}

// transportConfig 标识可共用连接池的代理配置，同一会话串行使用。
type transportConfig struct{ proxy, auth string }

// session 复用连接池。客户端总超时覆盖连接、跳转和读取，代理发生变化时关闭旧的空闲连接。
func (c *Ehttp) session() *http.Client {
	config := transportConfig{}
	if c.E代理方式 != 1 && c.Proxy != "" {
		config = transportConfig{c.Proxy, c.ProxyAuth}
	}
	if c.client == nil || config != c.config {
		if c.client != nil {
			c.client.CloseIdleConnections()
		}
		tr := &http.Transport{MaxIdleConnsPerHost: 100, MaxConnsPerHost: 2, IdleConnTimeout: 90 * time.Second, ExpectContinueTimeout: time.Second}
		if config.proxy != "" {
			addr, err := url.Parse(config.proxy)
			// 代理凭据只绑定到代理 URL，由 net/http 在普通代理请求或 CONNECT 中设置。
			if user, pass, ok := strings.Cut(config.auth, ":"); ok && err == nil {
				addr.User = url.UserPassword(user, pass)
			}
			tr.Proxy = func(*http.Request) (*url.URL, error) { return addr, err }
		}
		c.config = config
		c.client = &http.Client{Transport: tr, CheckRedirect: c.redirect}
	}
	c.client.Jar = c.Cookies
	c.client.Timeout = time.Duration(c.TimeOut) * time.Second
	return c.client
}

// redirect 只跟随允许的状态码，限制整条请求链的跳转次数并隔离跨来源请求头。
func (c *Ehttp) redirect(req *http.Request, via []*http.Request) error {
	resp := req.Response
	if c.E重定向方式 != 2 || resp == nil || resp.StatusCode != 301 && resp.StatusCode != 302 {
		return http.ErrUseLastResponse
	}
	if len(via) > 10 {
		return errors.New("重定向超过 10 次")
	}
	c.Location = resp.Header.Get("Location")
	for _, previous := range via {
		if previous.URL.Scheme != req.URL.Scheme || !strings.EqualFold(previous.URL.Host, req.URL.Host) {
			req.Header = make(http.Header)
			break
		}
	}
	return nil
}

// SetProxy 为当前实例设置代理地址和可选的用户凭据。省略协议时使用 http，凭据格式为用户名和密码以冒号分隔。
// 凭据只发送给代理。普通 HTTP 代理链路没有加密，请在可信网络中使用。
func (c *Ehttp) SetProxy(proxy string, proxyAuth string) *Ehttp {
	if proxy != "" && !strings.Contains(proxy, "://") {
		proxy = "http://" + proxy
	}

	c.Proxy = proxy
	c.ProxyAuth = proxyAuth

	return c
}

// E设置全局HTTP代理 为当前实例的后续请求设置代理。参数与 [Ehttp.SetProxy] 相同。
func (c *Ehttp) E设置全局HTTP代理(proxy string, proxyAuth string) *Ehttp {
	return c.SetProxy(proxy, proxyAuth)
}

// SetTimeOut 按秒设置请求超时并返回当前实例。0 表示不设总超时，请求完成后重置为 15 秒。
func (c *Ehttp) SetTimeOut(超时时间 int) *Ehttp {
	c.TimeOut = 超时时间
	return c
}

// E取伪造代理ip头信息 返回带随机 IPv4 文本的 X-Forwarded-For 头字符串，不发送请求。此类头不能作为可信身份依据。
func (c *Ehttp) E取伪造代理ip头信息() string {
	return "X-Forwarded-For: " + random.E取随机ip()
}

// SetGlobalHeaders 用换行分隔的头文本替换实例的全局请求头。传空串可清除。
func (c *Ehttp) SetGlobalHeaders(str string) *Ehttp {
	c.全局头信息 = str
	return c
}

// E设置全局头信息 将字符串或映射设置为当前实例的请求头，覆盖原全局头。传入 nil 时清除。
func (c *Ehttp) E设置全局头信息(s interface{}) *Ehttp {
	return c.SetGlobalHeaders(headerText(s))
}

// E设置自动管理cookie 加载指定文件中的 Cookie 并在后续请求结束时尝试保存。参见 [Ehttp.SetAutoSaveCookie]。
func (c *Ehttp) E设置自动管理cookie(cookie文件路径 string) *Ehttp {
	return c.SetAutoSaveCookie(cookie文件路径)
}

// SetAutoSaveCookie 立即尝试从指定文件加载 Cookie，随后在读完响应时写回。传空串停用持久化。
//
// 文件中包含明文会话数据，应限制访问权限。读取、解析和写入错误不会返回给调用者。
func (c *Ehttp) SetAutoSaveCookie(filepath string) *Ehttp {
	c.cookieFilePath = filepath
	c.cookie_load()
	return c
}

// cookie_load 从非空路径读取已保存的 Cookie，忽略读取和反序列化错误。
func (c *Ehttp) cookie_load() *Ehttp {
	if c.cookieFilePath == "" {
		return c
	}
	if cdata, err := os.ReadFile(c.cookieFilePath); err == nil {
		_ = c.Cookies.JsonDeserialize(cdata)
	}
	return c
}

// cookie_save 保存所有记录（含清空后的空对象），新文件只授予当前用户读写权限。
func (c *Ehttp) cookie_save() {
	if c.cookieFilePath == "" {
		return
	}
	if data, err := c.Cookies.JsonSerialize(); err == nil {
		_ = os.WriteFile(c.cookieFilePath, data, 0600)
	}
}
