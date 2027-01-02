// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package cookiejar 提供实现 [http.CookieJar] 的内存容器及 JSON 导入导出。
//
// 请求时按 URL 筛选 Cookie。读写记录和 JSON 快照时自动加锁。直接访问 [Jar.Entries] 返回的映射时须由调用方排除并发访问。
package cookiejar

import (
	"cmp"
	"errors"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

// PublicSuffixList 提供域名的公共后缀，例如 example.com 的后缀为 com。
// 实现应能安全地被多个 goroutine 并发调用。
type PublicSuffixList interface {
	// PublicSuffix 返回指定域名的公共后缀。
	PublicSuffix(domain string) string
	// String 描述所用公共后缀表的来源或版本。
	String() string
}

// Options 配置 Cookie 容器的域名匹配策略。
type Options struct {
	// PublicSuffixList 决定哪些域可以设置 Cookie。实际服务请配置 golang.org/x/net/publicsuffix.List。
	PublicSuffixList PublicSuffixList
}

// Jar 为 HTTP 客户端保存 Cookie。容器方法可并发使用，共享底层映射时另见 [Jar.Entries]。
type Jar struct {
	psList PublicSuffixList

	// mu locks the remaining fields.
	mu sync.Mutex

	// entries is a set of entries, keyed by their eTLD+1 and subkeyed by
	// their name/domain/path.
	entries map[string]map[string]entry

	// nextSeqNum is the next sequence number assigned to a new cookie
	// created SetCookies.
	nextSeqNum uint64
}

// New 创建空的内存 Cookie 容器。传 nil 等效于零值配置。
//
// 生产环境应配置公共后缀表，避免域名之间不恰当地共享 Cookie。
func New(o *Options) (*Jar, error) {
	jar := &Jar{
		entries: make(map[string]map[string]entry),
	}
	if o != nil {
		jar.psList = o.PublicSuffixList
	}
	return jar, nil
}

// entry 保存 RFC 6265 中的条目和用于恢复顺序的序号，供 [Entry] 别名及会话快照使用。
type entry struct {
	Name       string
	Value      string
	Domain     string
	Path       string
	SameSite   string
	Secure     bool
	HttpOnly   bool
	Persistent bool
	HostOnly   bool
	Expires    time.Time
	Creation   time.Time
	LastAccess time.Time

	// Sequence 区分路径长度和创建时间相同的记录。旧快照缺少序号时按标识排序。
	Sequence uint64 `json:"sequence,omitempty"`
}

// id 按域名、路径和名称拼接容器内的条目标识。
func (e *entry) id() string {
	return e.Domain + ";" + e.Path + ";" + e.Name
}

// shouldSend 核对域名、路径和 Secure 属性，调用前须先排除过期记录。
func (e *entry) shouldSend(https bool, host, path string) bool {
	return e.domainMatch(host) && e.pathMatch(path) && (https || !e.Secure)
}

// domainMatch 判断主机与域是否相同，允许子域时再核对点号分隔的后缀。
func (e *entry) domainMatch(host string) bool {
	if e.Domain == host {
		return true
	}
	return !e.HostOnly && hasDotSuffix(host, e.Domain)
}

// pathMatch 判断请求路径是否匹配 Cookie 的非空路径及其目录边界。
func (e *entry) pathMatch(requestPath string) bool {
	n := len(e.Path)
	return n > 0 && strings.HasPrefix(requestPath, e.Path) &&
		(len(requestPath) == n || e.Path[n-1] == '/' || requestPath[n] == '/')
}

// hasDotSuffix 检查 s 是否以点号和给定后缀结尾。
func hasDotSuffix(s, suffix string) bool {
	return len(s) > len(suffix) && s[len(s)-len(suffix)-1] == '.' && s[len(s)-len(suffix):] == suffix
}

// site 核对请求协议和来源，按公共后缀表计算存储键。以 ok 区分地址错误和可读写的空主机。
func (j *Jar) site(u *url.URL) (host, key string, ok bool) {
	if u == nil || u.Scheme != "http" && u.Scheme != "https" {
		return "", "", false
	}
	h, err := canonicalHost(u.Host)
	if err != nil {
		return "", "", false
	}
	return h, jarKey(h, j.psList), true
}

// Cookies 返回当前可发送给 u 的 Cookie，清理已过期记录并更新访问时间。只处理 HTTP 和 HTTPS 地址。
func (j *Jar) Cookies(u *url.URL) (cookies []*http.Cookie) {
	return j.cookies(u, time.Now())
}

// cookies 以给定时刻筛选可发送的 Cookie，优先返回路径较长和较早创建的项。
func (j *Jar) cookies(u *url.URL, now time.Time) (cookies []*http.Cookie) {
	host, key, ok := j.site(u)
	if !ok {
		return cookies
	}

	j.mu.Lock()
	defer j.mu.Unlock()

	submap := j.entries[key]
	if submap == nil {
		return cookies
	}

	https := u.Scheme == "https"
	path := u.Path
	if path == "" {
		path = "/"
	}

	// 只复制排序所需的字段。常见的小批量在栈上，排序只移动下标。
	type match struct {
		key      string
		pathLen  int
		creation time.Time
		sequence uint64
		cookie   *http.Cookie
	}
	selected := make([]match, 0, 32)
	for id, e := range submap {
		if e.Persistent && !e.Expires.After(now) {
			delete(submap, id)
			continue
		}
		if !e.shouldSend(https, host, path) {
			continue
		}
		e.LastAccess = now
		submap[id] = e
		if n := len(selected); n == cap(selected) {
			// 以当前命中数为准，最多预留至四倍。大站点的其他路径可能占绝大多数。
			selected = slices.Grow(selected, min(len(submap)-n, 3*n))
		}
		selected = append(selected, match{
			id, len(e.Path), e.Creation, e.Sequence,
			&http.Cookie{Name: e.Name, Value: e.Value},
		})
	}
	if len(submap) == 0 {
		delete(j.entries, key)
	}

	switch len(selected) {
	case 0:
		return nil
	case 1:
		return []*http.Cookie{selected[0].cookie}
	}
	order := make([]int, len(selected))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(i, j int) int {
		a, b := &selected[i], &selected[j]
		// RFC 6265 第 5.4 节规定长路径优先，路径等长时早创建的优先。
		if d := b.pathLen - a.pathLen; d != 0 {
			return d
		}
		if d := a.creation.Compare(b.creation); d != 0 {
			return d
		}
		if d := cmp.Compare(a.sequence, b.sequence); d != 0 {
			return d
		}
		// 旧记录可能缺少序号，保留原标识的排序。
		u, v := submap[a.key], submap[b.key]
		return strings.Compare(u.id(), v.id())
	})
	cookies = make([]*http.Cookie, len(selected))
	for i, j := range order {
		cookies[i] = selected[j].cookie
	}

	return cookies
}

// SetCookies 按 HTTP 或 HTTPS 来源地址新增、更新或删除 Cookie。忽略空条目、空名称、无效域和不支持的协议。
func (j *Jar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	j.setCookies(u, cookies, time.Now())
}

// setCookies 以指定时间更新域内条目，对同名同域同路径的替换保留创建时间和序号。
func (j *Jar) setCookies(u *url.URL, cookies []*http.Cookie, now time.Time) {
	if len(cookies) == 0 {
		return
	}
	host, key, ok := j.site(u)
	if !ok {
		return
	}
	defPath := defaultPath(u.Path)

	j.mu.Lock()
	defer j.mu.Unlock()

	submap := j.entries[key]

	for _, cookie := range cookies {
		if cookie == nil || cookie.Name == "" {
			continue
		}
		e, remove, err := j.newEntry(cookie, now, defPath, host)
		if err != nil {
			continue
		}
		id := e.id()
		if remove {
			delete(submap, id)
			continue
		}
		if submap == nil {
			submap = make(map[string]entry)
		}

		if old, ok := submap[id]; ok {
			e.Creation = old.Creation
			e.Sequence = old.Sequence
		} else {
			e.Creation = now
			e.Sequence = j.nextSeqNum
			j.nextSeqNum++
		}
		e.LastAccess = now
		submap[id] = e
	}

	if len(submap) == 0 {
		delete(j.entries, key)
		return
	}
	if j.entries == nil {
		j.entries = make(map[string]map[string]entry)
	}
	j.entries[key] = submap
}

// canonicalHost 规范化主机名，去掉端口和末尾的点并转为小写 ASCII。地址或 Punycode 转换失败时返回错误。
func canonicalHost(host string) (string, error) {
	var err error
	host = strings.ToLower(host)
	if hasPort(host) {
		host, _, err = net.SplitHostPort(host)
		if err != nil {
			return "", err
		}
	}
	return toASCII(strings.TrimSuffix(host, "."))
}

// hasPort 根据冒号和 IPv6 方括号判断主机字符串是否带端口。
func hasPort(host string) bool {
	colons := strings.Count(host, ":")
	if colons == 0 {
		return false
	}
	if colons == 1 {
		return true
	}
	return host[0] == '[' && strings.Contains(host, "]:")
}

// jarKey 根据公共后缀表确定条目的站点键。IP 地址直接使用原值，未提供后缀表时按末段推断。
func jarKey(host string, psl PublicSuffixList) string {
	if isIP(host) {
		return host
	}

	var i int
	if psl == nil {
		i = strings.LastIndex(host, ".")
		if i <= 0 {
			return host
		}
	} else {
		suffix := psl.PublicSuffix(host)
		if suffix == host {
			return host
		}
		i = len(host) - len(suffix)
		if i <= 0 || host[i-1] != '.' {
			// The provided public suffix list psl is broken.
			// Storing cookies under host is a safe stopgap.
			return host
		}
		// Only len(suffix) is used to determine the jar key from
		// here on, so it is okay if psl.PublicSuffix("www.buggy.psl")
		// returns "com" as the jar key is generated from host.
	}
	prevDot := strings.LastIndex(host[:i-1], ".")
	return host[prevDot+1:]
}

// isIP 判断主机字符串是否是可解析的 IP 地址。
func isIP(host string) bool {
	// IPv4 以数字开头，IPv6 必含冒号。常见域名无需解析。
	startsWithDigit := len(host) != 0 && host[0] >= '0' && host[0] <= '9'
	return (startsWithDigit || strings.Contains(host, ":")) && net.ParseIP(host) != nil
}

// defaultPath 从请求路径计算 Cookie 默认目录，空路径或相对路径使用根目录。
func defaultPath(path string) string {
	if len(path) == 0 || path[0] != '/' {
		return "/" // Path is empty or malformed.
	}

	i := strings.LastIndex(path, "/") // Path starts with "/", so i != -1.
	if i == 0 {
		return "/" // Path has the form "/abc".
	}
	return path[:i] // Path is either of form "/abc/xyz" or "/abc/xyz/".
}

// newEntry 根据来源、默认路径和当前时间构造记录。过期时返回删除标记，域不合法时返回错误。
func (j *Jar) newEntry(c *http.Cookie, now time.Time, defPath, host string) (e entry, remove bool, err error) {
	e.Name = c.Name

	if c.Path == "" || c.Path[0] != '/' {
		e.Path = defPath
	} else {
		e.Path = c.Path
	}

	e.Domain, e.HostOnly, err = j.domainAndType(host, c.Domain)
	if err != nil {
		return e, false, err
	}

	// 正 MaxAge 优先，先比较秒数再相加，避免用纳秒表示长达几百年的间隔。
	e.Expires = endOfTime
	e.Persistent = c.MaxAge != 0 || !c.Expires.IsZero()
	switch {
	case c.MaxAge < 0:
		return e, true, nil
	case c.MaxAge > 0:
		if seconds := int64(c.MaxAge); seconds < endOfTime.Unix()-now.Unix() {
			e.Expires = time.Unix(now.Unix()+seconds, int64(now.Nanosecond())).UTC()
		}
	case e.Persistent:
		if !c.Expires.After(now) {
			return e, true, nil
		}
		if c.Expires.Before(endOfTime) {
			e.Expires = c.Expires.UTC()
		}
	}

	e.Value = c.Value
	e.Secure = c.Secure
	e.HttpOnly = c.HttpOnly

	switch c.SameSite {
	case http.SameSiteDefaultMode:
		e.SameSite = "SameSite"
	case http.SameSiteStrictMode:
		e.SameSite = "SameSite=Strict"
	case http.SameSiteLaxMode:
		e.SameSite = "SameSite=Lax"
	}

	return e, false, nil
}

var (
	errIllegalDomain   = errors.New("cookiejar: illegal cookie domain attribute")
	errMalformedDomain = errors.New("cookiejar: malformed cookie domain attribute")
	errNoHostname      = errors.New("cookiejar: no host name available (IP only)")
)

// endOfTime is the time when session (non-persistent) cookies expire.
// This instant is representable in most date/time formats (not just
// Go's time.Time) and should be far enough in the future.
var endOfTime = time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC)

// domainAndType 规范化 Cookie 所属域，返回是否仅限当前主机，并拒绝不匹配或非法的域。
func (j *Jar) domainAndType(host, domain string) (string, bool, error) {
	if domain == "" {
		// No domain attribute in the SetCookie header indicates a
		// host cookie.
		return host, true, nil
	}

	if isIP(host) {
		// According to RFC 6265 domain-matching includes not being
		// an IP address.
		// TODO: This might be relaxed as in common browsers.
		return "", false, errNoHostname
	}

	// From here on: If the cookie is valid, it is a domain cookie (with
	// the one exception of a public suffix below).
	// See RFC 6265 section 5.2.3.
	if domain[0] == '.' {
		domain = domain[1:]
	}

	if len(domain) == 0 || domain[0] == '.' {
		// Received either "Domain=." or "Domain=..some.thing",
		// both are illegal.
		return "", false, errMalformedDomain
	}
	domain = strings.ToLower(domain)

	if domain[len(domain)-1] == '.' {
		// We received stuff like "Domain=www.example.com.".
		// Browsers do handle such stuff (actually differently) but
		// RFC 6265 seems to be clear here (e.g. section 4.1.2.3) in
		// requiring a reject.  4.1.2.3 is not normative, but
		// "Domain Matching" (5.1.3) and "Canonicalized Host Names"
		// (5.1.2) are.
		return "", false, errMalformedDomain
	}

	// See RFC 6265 section 5.3 #5.
	if j.psList != nil {
		if ps := j.psList.PublicSuffix(domain); ps != "" && !hasDotSuffix(domain, ps) {
			if host == domain {
				// This is the one exception in which a cookie
				// with a domain attribute is a host cookie.
				return host, true, nil
			}
			return "", false, errIllegalDomain
		}
	}

	// The domain must domain-match host: www.mycompany.com cannot
	// set cookies for .ourcompetitors.com.
	if host != domain && !hasDotSuffix(host, domain) {
		return "", false, errIllegalDomain
	}

	return domain, false, nil
}
