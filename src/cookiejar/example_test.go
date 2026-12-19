// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cookiejar_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"time"

	"github.com/duolabmeng6/goefun/v2/src/cookiejar"
	"golang.org/x/net/publicsuffix"
)

// 用本地服务演示两次请求之间的 Cookie 更新。
func ExampleNew() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flavor := "Chocolate"
		if _, err := r.Cookie("Flavor"); err == nil {
			flavor = "Oatmeal"
		}
		http.SetCookie(w, &http.Cookie{Name: "Flavor", Value: flavor})
	}))
	defer server.Close()
	u, err := url.Parse(server.URL)
	if err != nil {
		panic(err)
	}
	jar, err := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	if err != nil {
		panic(err)
	}
	client := &http.Client{Jar: jar, Timeout: 3 * time.Second}
	for i := 0; i < 2; i++ {
		resp, err := client.Get(server.URL)
		if err != nil {
			panic(err)
		}
		resp.Body.Close()
		for _, c := range jar.Cookies(u) {
			fmt.Println(c.Value)
		}
	}
	// Output:
	// Chocolate
	// Oatmeal
}
