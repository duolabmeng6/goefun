package eini_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/model/eini"
)

// TestNew配置项 检查区分大小写的节名和缺省值。
func TestNew配置项(t *testing.T) {
	cfg := eini.New配置项("[app]\ncity=杭州\nport=9001", true)
	if got := cfg.E读配置项("APP", "city", "未知"); got != "未知" {
		t.Errorf("得到 %v，期望 %v", got, "未知")
	}
}

// TestE配置项_E设置节名不区分大小写 确认设置应用于后续的解析。
func TestE配置项_E设置节名不区分大小写(t *testing.T) {
	var cfg eini.E配置项
	cfg.E设置节名不区分大小写()
	if !cfg.E加载配置项从内存("[APP]\nCity=成都") {
		t.Fatal("配置未载入")
	}
	if got := cfg.E读配置项("app", "city", ""); got != "成都" {
		t.Errorf("得到 %v，期望 %v", got, "成都")
	}
}

// TestE配置项_E加载配置项从文件 检查不存在的文件触发加载失败。
func TestE配置项_E加载配置项从文件(t *testing.T) {
	var cfg eini.E配置项
	if cfg.E加载配置项从文件(filepath.Join(t.TempDir(), "missing.ini")) {
		t.Fatal("缺失文件不应成功加载")
	}
}

// TestE配置项_E加载配置项从内存 确认重新加载会替换原有的节。
func TestE配置项_E加载配置项从内存(t *testing.T) {
	cfg := eini.New配置项("[app]\ncity=杭州\nport=9001", true)
	if !cfg.E加载配置项从内存("[new]\nport=2") {
		t.Fatal("载入失败")
	}
	if got, want := cfg.E取节名(), []string{"new"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
}

// TestE配置项_E读配置项 检查空值回退到传入的默认文本。
func TestE配置项_E读配置项(t *testing.T) {
	cfg := eini.New配置项("[app]\ncity=", true)
	if got := cfg.E读配置项("app", "city", "北京"); got != "北京" {
		t.Errorf("得到 %v，期望 %v", got, "北京")
	}
}

// TestE配置项_E写配置项 核对写入新节和键后的返回值。
func TestE配置项_E写配置项(t *testing.T) {
	cfg := eini.New配置项("[app]\ncity=杭州\nport=9001", true)
	if !cfg.E写配置项("db", "host", "local") {
		t.Fatal("写入失败")
	}
	if got := cfg.E读配置项("db", "host", ""); got != "local" {
		t.Errorf("得到 %v，期望 %v", got, "local")
	}
}

// TestE配置项_E写到文件 从文件内容验证配置确实落盘。
func TestE配置项_E写到文件(t *testing.T) {
	cfg := eini.New配置项("[app]\ncity=杭州\nport=9001", true)
	file := filepath.Join(t.TempDir(), "saved.ini")
	cfg.E写到文件(file)
	b, err := os.ReadFile(file)
	if err != nil || !strings.Contains(string(b), "杭州") {
		t.Fatalf("配置 %q，错误 %v", b, err)
	}
}

// TestE配置项_E取节名 验证默认节被略过，命名节保留原顺序。
func TestE配置项_E取节名(t *testing.T) {
	cfg := eini.New配置项("name=app\n[z]\n[a]", true)
	if got, want := cfg.E取节名(), []string{"z", "a"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
}

// TestE配置项_E取项名 核对键的顺序和不存在的节。
func TestE配置项_E取项名(t *testing.T) {
	cfg := eini.New配置项("[app]\ncity=杭州\nport=9001", true)
	if got, want := cfg.E取项名("app"), []string{"city", "port"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if got := len(cfg.E取项名("missing")); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}
