package cookiejar

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test会话期限属性 以不溢出的秒数运算为参照。正 MaxAge 优先于过期的 Expires，负数立即删除。
func Test会话期限属性(t *testing.T) {
	u := &url.URL{Scheme: "https", Host: "example.com", Path: "/"}
	for _, now := range []time.Time{time.Unix(1700000000, 123456789).UTC(), endOfTime.Add(-3 * time.Second)} {
		limit := endOfTime.Unix() - now.Unix()
		for _, n := range []int64{-1, 1, 2, 3, 4, 3600, math.MaxInt32, 9223372036, 9223372037, limit - 1, limit, limit + 1, math.MaxInt64} {
			if n > math.MaxInt {
				continue
			}
			j, _ := New(nil)
			c := &http.Cookie{Name: "x", Value: "ok", Expires: now.Add(-time.Second), MaxAge: int(n)}
			j.setCookies(u, []*http.Cookie{{Name: "x", Value: "old"}}, now)
			j.setCookies(u, []*http.Cookie{c}, now)
			if n < 0 {
				testcheck.Requiref(t, len(j.cookies(u, now)) == 0, "负数未删除")
				continue
			}
			seconds := new(big.Int).Add(big.NewInt(now.Unix()), big.NewInt(n))
			want := endOfTime
			if seconds.Cmp(big.NewInt(endOfTime.Unix())) < 0 {
				want = time.Unix(seconds.Int64(), int64(now.Nanosecond()))
			}
			e := j.entries[u.Host]["example.com;/;x"]
			if !e.Persistent || !e.Expires.Equal(want) {
				t.Fatalf("时刻 %s，期限 %d 秒，得到 %s，期望 %s", now, n, e.Expires, want)
			}
			testcheck.Result(j.JsonSerialize()).Must(t)
			if len(j.cookies(u, want.Add(-1))) != 1 || len(j.cookies(u, want)) != 0 || len(j.entries) != 0 {
				t.Fatalf("到期边界 %d", n)
			}
		}
	}
}

// Test会话顺序属性 同时写入的条目先按路径长度，再按原始顺序返回。覆盖和多次导入不能改变顺序。
func Test会话顺序属性(t *testing.T) {
	u := &url.URL{Scheme: "https", Host: "example.com", Path: "/a/b/c"}
	now := time.Unix(1700000000, 0)
	for _, n := range []int{1, 2, 9, 31, 32, 33, 129, 257} {
		j, _ := New(nil)
		var input []*http.Cookie
		for i := 0; i < n; i++ {
			input = append(input, &http.Cookie{Name: fmt.Sprintf("k%02d", n-i), Path: []string{"/", "/a", "/a/b"}[i%3]})
		}
		j.setCookies(u, input, now)
		for round := 0; round < 5; round++ {
			data := testcheck.Result(j.JsonSerialize()).Must(t)
			j, _ = New(nil)
			testcheck.NoError(t, j.JsonDeserialize(data))
			add := &http.Cookie{Name: fmt.Sprintf("new%d", round), Path: "/"}
			j.setCookies(u, []*http.Cookie{add, input[0]}, now)
			input = append(input, add)
			want := append([]*http.Cookie(nil), input...)
			sort.SliceStable(want, func(a, b int) bool { return len(want[a].Path) > len(want[b].Path) })
			got := j.cookies(u, now)
			testcheck.Requiref(t, len(got) == len(want), "条目数量改变")
			for i, c := range got {
				if c.Name != want[i].Name {
					t.Fatalf("第 %d 轮第 %d 项，得到 %s，期待 %s", round, i, c.Name, want[i].Name)
				}
			}
		}
	}
}

// Test旧会话与异常记录属性 旧快照没有序号，同一时间创建且同路径的记录按名称排序。结构错误时保留原状态。
func Test旧会话与异常记录属性(t *testing.T) {
	j, _ := New(nil)
	u := &url.URL{Scheme: "https", Host: "example.com", Path: "/"}
	entries := map[string]map[string]Entry{"example.com": {}}
	for _, name := range []string{"z", "b", "k", "a"} {
		e := Entry{Domain: u.Host, Path: "/", Name: name, Value: name}
		entries[u.Host][e.id()] = e
	}
	data, err := json.Marshal(entries)
	testcheck.Requiref(t, err == nil && j.JsonDeserialize(data) == nil, "旧会话导入失败")
	for i := 0; i < 32; i++ {
		var names []string
		for _, c := range j.Cookies(u) {
			names = append(names, c.Name)
		}
		testcheck.Requiref(t, strings.Join(names, "") == "abkz", "顺序 %v", names)
	}
	for _, invalid := range []string{`{"example.com":null}`, `{"example.com":{"x":{"Name":"v","Domain":"example.com"}}}`, `{"site":{"x":{"Path":"/","Name":"id"}}}`} {
		testcheck.Requiref(t, j.JsonDeserialize([]byte(invalid)) != nil && len(j.Cookies(u)) == 4, "错误记录影响原状态")
	}
	// 自定义导入键与记录标识相反时，仍按标识排序。
	j.SetEntries(map[string]map[string]Entry{u.Host: {
		"a": {Name: "z", Domain: u.Host, Path: "/"},
		"z": {Name: "a", Domain: u.Host, Path: "/"},
	}})
	got := j.Cookies(u)
	testcheck.Requiref(t, len(got) == 2 && got[0].Name == "a" && got[1].Name == "z", "自定义导入键改变顺序 %v", got)
	got[0].Value = "已改"
	testcheck.Equal(t, j.Cookies(u)[0].Value, "")
	j.SetEntries(map[string]map[string]Entry{u.Host: {"x": {Name: "id", Domain: u.Host}}})
	testcheck.Requiref(t, len(j.Cookies(u)) == 0, "不应发送路径为空的记录")
}

// Test无效会话来源属性 无来源或空名称不能产生记录。零值容器仍能在后续有效请求中正常工作。
func Test无效会话来源属性(t *testing.T) {
	var j Jar
	good := &url.URL{Scheme: "https", Host: "example.com"}
	for _, u := range []*url.URL{nil, {}, {Scheme: "file", Host: "example.com"}} {
		j.SetCookies(u, []*http.Cookie{{Name: "wrong"}})
		testcheck.Requiref(t, len(j.Cookies(u)) == 0 && len(j.Entries()) == 0, "无效来源被保存")
	}
	j.SetCookies(good, []*http.Cookie{nil, {}, {Name: "only", Value: "one"}})
	if got := j.Cookies(good); len(got) != 1 || got[0].Name != "only" {
		t.Fatalf("空条目处理错误 %v", got)
	}
	data, err := j.JsonSerialize()
	testcheck.Requiref(t, err == nil && j.JsonDeserialize(data) == nil, "快照无法恢复")
}

// Test空主机会话属性 保留历史空主机的读写行为，快照恢复后不能影响具名站点。
func Test空主机会话属性(t *testing.T) {
	for _, host := range []string{"", ".", "..", "..."} {
		j, _ := New(nil)
		u := &url.URL{Scheme: "http", Host: host, Path: "/"}
		j.SetCookies(u, []*http.Cookie{{Name: "legacy", Value: "ok"}})
		data := testcheck.Result(j.JsonSerialize()).Must(t)
		next, _ := New(nil)
		testcheck.NoError(t, next.JsonDeserialize(data))
		if len(next.Cookies(u)) != 1 || len(next.Cookies(&url.URL{Scheme: "http", Host: "example.com"})) != 0 {
			t.Fatalf("空主机 %q 作用域错误", host)
		}
	}
}
