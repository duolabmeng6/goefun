package ini_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/ini"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestNew配置项 检查区分大小写的节名和缺省值。
func TestNew配置项(t *testing.T) {
	cfg := ini.New配置项("[app]\ncity=杭州\nport=9001", true)
	testcheck.Equal(t, cfg.E读配置项("APP", "city", "未知"), "未知")
}

// TestE配置项_E设置节名不区分大小写 确认设置应用于后续的解析。
func TestE配置项_E设置节名不区分大小写(t *testing.T) {
	var cfg ini.E配置项
	cfg.E设置节名不区分大小写()
	testcheck.Requiref(t, cfg.E加载配置项从内存("[APP]\nCity=成都"), "配置未载入")
	testcheck.Equal(t, cfg.E读配置项("app", "city", ""), "成都")
}

// TestE配置项_E加载配置项从文件 检查不存在的文件触发加载失败。
func TestE配置项_E加载配置项从文件(t *testing.T) {
	var cfg ini.E配置项
	testcheck.Requiref(t, !cfg.E加载配置项从文件(filepath.Join(t.TempDir(), "missing.ini")), "缺失文件不应成功加载")
}

// TestE配置项_E加载配置项从内存 确认重新加载会替换原有的节。
func TestE配置项_E加载配置项从内存(t *testing.T) {
	cfg := ini.New配置项("[app]\ncity=杭州\nport=9001", true)
	testcheck.Requiref(t, cfg.E加载配置项从内存("[new]\nport=2"), "载入失败")
	testcheck.DeepEqual(t, cfg.E取节名(), []string{"new"})
}

// TestE配置项_E读配置项 检查空值回退到传入的默认文本。
func TestE配置项_E读配置项(t *testing.T) {
	cfg := ini.New配置项("[app]\ncity=", true)
	testcheck.Equal(t, cfg.E读配置项("app", "city", "北京"), "北京")
}

// TestE配置项_E写配置项 核对写入新节和键后的返回值。
func TestE配置项_E写配置项(t *testing.T) {
	cfg := ini.New配置项("[app]\ncity=杭州\nport=9001", true)
	testcheck.Requiref(t, cfg.E写配置项("db", "host", "local"), "写入失败")
	testcheck.Equal(t, cfg.E读配置项("db", "host", ""), "local")
}

// TestE配置项_E写到文件 从文件内容验证配置确实落盘。
func TestE配置项_E写到文件(t *testing.T) {
	cfg := ini.New配置项("[app]\ncity=杭州\nport=9001", true)
	file := filepath.Join(t.TempDir(), "saved.ini")
	cfg.E写到文件(file)
	b, err := os.ReadFile(file)
	testcheck.Requiref(t, err == nil && strings.Contains(string(b), "杭州"), "配置 %q，错误 %v", b, err)
}

// TestE配置项_E取节名 验证默认节被略过，命名节保留原顺序。
func TestE配置项_E取节名(t *testing.T) {
	cfg := ini.New配置项("name=app\n[z]\n[a]", true)
	testcheck.DeepEqual(t, cfg.E取节名(), []string{"z", "a"})
}

// TestE配置项_E取项名 核对键的顺序和不存在的节。
func TestE配置项_E取项名(t *testing.T) {
	cfg := ini.New配置项("[app]\ncity=杭州\nport=9001", true)
	testcheck.DeepEqual(t, cfg.E取项名("app"), []string{"city", "port"})
	testcheck.Equal(t, len(cfg.E取项名("missing")), 0)
}

// Test查询不改文件 检查父级继承、空键、重复查询和回读，默认值只对本次调用生效。
func Test查询不改文件(t *testing.T) {
	c := ini.New配置项("[shop]\n运费=500\n[shop.北]\n城市=北京", false)
	for _, s := range []string{"shop.北", "shop.南.自提"} {
		testcheck.Equal(t, c.E读配置项(s, "运费", "0"), "500")
	}
	for _, v := range []string{"未启用", "0"} {
		testcheck.Equal(t, c.E读配置项("shop", "折扣", v), v)
		testcheck.Equal(t, c.E读配置项("促销", "", v), v)
	}
	testcheck.Equal(t, c.E写配置项("促销", "", "10"), false)
	testcheck.DeepEqual(t, c.E取项名("其他"), []string{})
	testcheck.Equal(t, c.E写配置项("shop.北", "运费", "0"), true)
	path := filepath.Join(t.TempDir(), "配置.ini")
	c.E写到文件(path)
	var check ini.E配置项
	testcheck.Equal(t, check.E加载配置项从文件(path), true)
	testcheck.DeepEqual(t, check.E取节名(), []string{"shop", "shop.北"})
	testcheck.DeepEqual(t, check.E取项名("shop"), []string{"运费"})
	testcheck.Equal(t, check.E读配置项("shop", "运费", ""), "500")
	testcheck.Equal(t, check.E读配置项("shop.北", "运费", ""), "0")
}

// Test配置更新 分别通过副本和原对象写入，检查名称折叠、继承和重载的可见性。
func Test配置更新(t *testing.T) {
	c := ini.New配置项("[西湖]\n城市=杭州", false)
	other := *c
	testcheck.Equal(t, c.E读配置项("西湖.杭州", "j", "未设置"), "未设置")
	for _, v := range []string{"0", "5", "10"} {
		testcheck.Equal(t, other.E写配置项("西湖", "J", v), true)
		testcheck.Equal(t, c.E读配置项("西湖.杭州", "j", "未设置"), v)
	}
	testcheck.Equal(t, c.E加载配置项从文件(filepath.Join(t.TempDir(), "缺少.ini")), false)
	testcheck.Equal(t, c.E加载配置项从内存("[西湖"), false)
	testcheck.Equal(t, c.E读配置项("西湖", "j", ""), "10")
	testcheck.Equal(t, c.E加载配置项从内存("[西湖]\nj=20"), true)
	testcheck.Equal(t, c.E读配置项("西湖.杭州", "J", ""), "20")
	testcheck.Equal(t, other.E读配置项("西湖.杭州", "J", ""), "10")
}
