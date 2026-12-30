package dotenv_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/duolabmeng6/goefun/v2/dotenv"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test变量展开属性 检查等号、冒号、两种换行和 export 写法下的引号、转义及重复赋值。
func Test变量展开属性(t *testing.T) {
	t.Setenv("GOEFUN_MISSING", "进程变量")
	const value = `$A/<${A}>/\$A/$GOEFUN_MISSING/\n`
	for _, prefix := range []string{"", "export ", " export\t"} {
		for _, sep := range []string{"=", " : "} {
			for _, nl := range []string{"\n", "\r\n"} {
				data := "# 配置" + nl + prefix + "A" + sep + "杭州 # 城市" + nl +
					"B=" + value + nl + "C='" + value + "'" + nl + `D="` + value + `"` + nl +
					"E='第一行" + nl + "第二行'" + nl + "A=北京"
				got, err := dotenv.E加载环境变量_从内容到map(data)
				want := map[string]string{"A": "北京", "B": `杭州/<杭州>/$A//\n`, "C": value, "D": "杭州/<杭州>/$A//\n", "E": "第一行\n第二行"}
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("%q 得到 %q 和 %v，期望 %q", data, got, err, want)
				}
			}
		}
	}
}

// Test解析边界 检查行尾注释、转义引号、空值以及解析失败时返回的部分映射。
func Test解析边界(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want map[string]string
		fail bool
	}{
		{"\n# 文本", map[string]string{}, false},
		{"A=$lower\nB=$\nLAST", map[string]string{"A": "$lower", "B": "$", "": "LAST"}, false},
		{"A=ok\n汉=中文", map[string]string{"A": "ok"}, true},
		{"A=foo # one # two\nB=#tag\nC=", map[string]string{"A": "foo # one", "B": "#tag", "C": ""}, false},
		{`A='it\'s' B="a\"b\r\\n"`, map[string]string{"A": `it\'s`, "B": "a\"b\r\\n"}, false},
		{"A=ok\ninvalid-name=1", map[string]string{"A": "ok"}, true},
		{"A=ok\nB='未结束\nC=3", map[string]string{"A": "ok"}, true},
		{"A=ok\nexport ", map[string]string{"A": "ok"}, true},
	} {
		got, err := dotenv.E加载环境变量_从内容到map(tc.src)
		if (err != nil) != tc.fail || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q 得到 %q 和 %v，期望 %q，解析失败应为 %t", tc.src, got, err, tc.want, tc.fail)
		}
	}
}

// Test文件完整解析后加载 读取或解析失败不修改进程。已设为空串的值不覆盖，引用仍读取文件内的值。
func Test文件完整解析后加载(t *testing.T) {
	const key = "GOEFUN_ENV_NEW"
	t.Setenv("GOEFUN_ENV_EXISTING", "")
	t.Setenv(key, "")
	testcheck.NoError(t, os.Unsetenv(key))
	file := filepath.Join(t.TempDir(), "app.env")
	testcheck.Requiref(t, !dotenv.E加载环境变量_从文件(file), "不存在的文件加载成功")
	const data = "GOEFUN_ENV_EXISTING=文件值\nGOEFUN_ENV_NEW=$GOEFUN_ENV_EXISTING"
	for _, suffix := range []string{"\nBAD-KEY=1", ""} {
		testcheck.NoError(t, os.WriteFile(file, []byte(data+suffix), 0600))
		ok := dotenv.E加载环境变量_从文件(file)
		v, present := os.LookupEnv(key)
		old, exists := os.LookupEnv("GOEFUN_ENV_EXISTING")
		if ok != (suffix == "") || present != ok || ok && v != "文件值" || !exists || old != "" {
			t.Fatalf("配置后缀 %q，加载成功 %t，新变量 %q %t，已有变量 %q %t", suffix, ok, v, present, old, exists)
		}
	}
}
