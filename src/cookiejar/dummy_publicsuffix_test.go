// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cookiejar_test

import (
	"net/http"
	"net/url"
	"testing"

	local "github.com/duolabmeng6/goefun/v2/src/cookiejar"

	"github.com/ganlvtech/go-exportable-cookiejar"
)

type dummypsl struct {
	List cookiejar.PublicSuffixList
}

// PublicSuffix 返回整个测试域名，供校验公共后缀接口使用。
func (dummypsl) PublicSuffix(domain string) string {
	return domain
}

// String 返回测试后缀表的固定名称。
func (dummypsl) String() string {
	return "dummy"
}

// TestPublicSuffixList 使用上游接口类型的后缀表，验证本包遵守该表设置的域边界。
func TestPublicSuffixList(t *testing.T) {
	table := dummypsl{List: dummypsl{}}
	jar, err := local.New(&local.Options{PublicSuffixList: table.List})
	if err != nil {
		t.Fatal(err)
	}
	u := &url.URL{Scheme: "https", Host: "sub.example.com", Path: "/"}
	jar.SetCookies(u, []*http.Cookie{{Name: "wide", Value: "test", Domain: "example.com"}, {Name: "local", Value: "test"}})
	if got := jar.Cookies(u); len(got) != 1 || got[0].Name != "local" {
		t.Errorf("后缀表 %s 下得到 %v", table.List.String(), got)
	}
}
