package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestKnowledge 交叉核对函数、类型别名、同名扩展、源码行和示例归属，包顺序不影响文件内容。
func TestKnowledge(t *testing.T) {
	packages := []string{"../../..", "../../../core", "../../../file", "../../../file/secure", "../../../array",
		"../../../convert", "../../../value", "../../../jsondata", "../../../internal/cachedata"}
	path := filepath.Join(t.TempDir(), "函数.json")
	build := func() []byte {
		t.Helper()
		if err := run(io.Discard, append([]string{"-strict", "-knowledge", path}, packages...)); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	data := build()
	for i, j := 0, len(packages)-1; i < j; i, j = i+1, j-1 {
		packages[i], packages[j] = packages[j], packages[i]
	}
	if !bytes.Equal(data, build()) {
		t.Fatal("扫描顺序改变了索引")
	}
	var list []entry
	if err := json.Unmarshal(data, &list); err != nil {
		t.Fatal(err)
	}
	sources := map[string][]string{}
	check := func(loc, name string) {
		t.Helper()
		path, line, _ := strings.Cut(loc, "#L")
		if filepath.IsAbs(path) || strings.HasPrefix(path, "..") {
			t.Fatal(loc)
		}
		if sources[path] == nil {
			src, err := os.ReadFile(filepath.Join("../../..", path))
			if err != nil {
				t.Fatal(err)
			}
			sources[path] = strings.Split(string(src), "\n")
		}
		n, err := strconv.Atoi(line)
		if err != nil || n < 1 || n > len(sources[path]) || !strings.Contains(sources[path][n-1], name) {
			t.Fatalf("%s 不指向 %s", loc, name)
		}
	}
	entries := map[string]entry{}
	for _, item := range list {
		if strings.Contains(item.Import, "/internal/") || item.Signature == "" || item.Brief == "" || len(item.Examples) == 0 {
			t.Fatalf("不完整的条目 %+v", item)
		}
		key := item.Package + "." + item.Receiver + "." + item.Name
		if _, ok := entries[key]; ok {
			t.Fatal(key)
		}
		entries[key] = item
		check(item.Location, item.Name)
		for _, sample := range item.Examples {
			if sample.Scenario == "" || !strings.HasPrefix(sample.Name, "Example") {
				t.Fatal(sample)
			}
			check(sample.Location, sample.Name)
		}
	}
	for _, want := range []struct{ key, term, domain, core, signature string }{
		{"core..E打开加密文件", "打开加密文件", "file", "core.E打开加密文件", "[T [32]byte"},
		{"file..E打开加密文件", "打开加密文件", "file", "core.E打开加密文件", "明文区长度 ...int"},
		{"secure..E打开加密文件", "打开加密文件", "file/secure", "", "文件密码 string"},
		{"array.StrArray.Len", "Len", "array", "core.StrArray.Len", "*StrArray"},
		{"value..E到整数", "到整数", "value", "", " int"},
		{"convert..E到整数", "到整数", "convert", "core.E到整数", " int64"},
		{"jsondata.Container.Exists", "Exists", "jsondata", "", "...string"},
	} {
		got := entries[want.key]
		if got.Term != want.term || got.Domain != want.domain || got.Core != want.core || !strings.Contains(got.Signature, want.signature) {
			t.Errorf("%s = %+v", want.key, got)
		}
	}
}
