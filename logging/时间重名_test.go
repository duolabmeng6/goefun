package logging

import (
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test轮换重名不覆盖 在固定的毫秒模拟压缩件、同名原件和新到日志同时存在，清理后逐份检查。
func Test轮换重名不覆盖(t *testing.T) {
	dir := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		current := filepath.Join(dir, "shop.log")
		stamp := func(i int) string {
			return filepath.Join(dir, "shop-"+time.Now().UTC().Add(time.Millisecond*time.Duration(i)).Format(backupStamp)+".log")
		}
		put := func(name, value string) { testcheck.NoError(t, os.WriteFile(name, []byte(value), 0600)) }
		put(stamp(0), "已压缩")
		compressLog(stamp(0))
		put(stamp(0), "同名原件")
		put(stamp(1), "下一毫秒")
		compressLog(stamp(1))
		put(current, "刚到")
		testcheck.NoError(t, rotate(current))
		testcheck.Equal(t, readLog(t, stamp(2)), "刚到")
		testcheck.Equal(t, readLog(t, stamp(0)+".gz"), "已压缩")
		tidyLogs(current)
		testcheck.Equal(t, readLog(t, stamp(0)+".gz"), "已压缩")
		testcheck.Equal(t, readLog(t, stamp(1)+".gz"), "下一毫秒")
		testcheck.Equal(t, readLog(t, stamp(2)+".gz"), "刚到")
		testcheck.Equal(t, readLog(t, stamp(0)), "同名原件")
		// 下一份归档才会让最早的这一组同时过期。
		put(current, "再来")
		testcheck.NoError(t, rotate(current))
		tidyLogs(current)
		for _, path := range []string{stamp(0), stamp(0) + ".gz"} {
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatalf("仍有过期备份 %s，错误 %v", path, err)
			}
		}
		testcheck.Equal(t, readLog(t, stamp(3)+".gz"), "再来")
	})
}

// Test同毫秒连续备份 先写满日志，再在同一毫秒完成五次轮换，最后一次轮换前重开日志。
func Test同毫秒连续备份(t *testing.T) {
	dir := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		w := &rollingLog{path: filepath.Join(dir, "shop.log"), limit: 1}
		for _, b := range []byte("012345") {
			if b == '5' {
				finishLog(t, w)
				w = &rollingLog{path: w.path, limit: 1}
			}
			_, err := w.Write([]byte{b})
			testcheck.NoError(t, err)
			synctest.Wait()
		}
		finishLog(t, w)
		names, err := os.ReadDir(dir)
		testcheck.NoError(t, err)
		var records string
		for _, name := range names {
			records += readLog(t, filepath.Join(dir, name.Name()))
		}
		testcheck.Equal(t, len(names), 4)
		testcheck.Equal(t, records, "2345")
	})
}

// Test日志扩展名和日期 按名称区分原件和压缩件，核对保留期限的毫秒边界。
func Test日志扩展名和日期(t *testing.T) {
	dir := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		cutoff := time.Now().UTC().Add(-365 * 24 * time.Hour)
		prefix := filepath.Join(dir, "sales-")
		live := prefix + cutoff.Format(backupStamp) + ".gz"
		old := prefix + cutoff.Add(-time.Millisecond).Format(backupStamp) + ".gz"
		other := prefix + cutoff.Add(-time.Millisecond).Format(backupStamp) + ".log"
		for _, p := range []string{live, old, other} {
			testcheck.NoError(t, os.WriteFile(p, []byte("日志"), 0600))
		}
		tidyLogs(filepath.Join(dir, "sales.gz"))
		testcheck.Equal(t, readLog(t, live+".gz"), "日志")
		testcheck.Equal(t, readLog(t, other), "日志")
		for _, p := range []string{live, old, old + ".gz"} {
			if _, err := os.Stat(p); !os.IsNotExist(err) {
				t.Fatalf("不应保留 %s，错误 %v", p, err)
			}
		}
	})
}

// Test日志时间上限 没有可用的四位年份时返回错误，仍可读到原日志和历史备份。
func Test日志时间上限(t *testing.T) {
	dir := t.TempDir()
	active := filepath.Join(dir, "app.log")
	last := filepath.Join(dir, "app-9999-12-31T23-59-59.999.log")
	testcheck.NoError(t, os.WriteFile(active, []byte("新"), 0600))
	testcheck.NoError(t, os.WriteFile(last, []byte("旧"), 0600))
	testcheck.Requiref(t, rotate(active) != nil, "时间戳只有四位年份")
	testcheck.Equal(t, readLog(t, active), "新")
	testcheck.Equal(t, readLog(t, last), "旧")
}

// Test日志压缩期间出现备份 已完成的临时文件不能覆盖另一个同名备份。
func Test日志压缩期间出现备份(t *testing.T) {
	dir := t.TempDir()
	tmp, old := filepath.Join(dir, "临时"), filepath.Join(dir, "已有")
	testcheck.NoError(t, os.WriteFile(tmp, []byte("刚压完"), 0600))
	testcheck.NoError(t, os.WriteFile(old, []byte("存档"), 0600))
	testcheck.Equal(t, publishLog(tmp, old), false)
	testcheck.Equal(t, readLog(t, old), "存档")
	testcheck.Equal(t, readLog(t, tmp), "刚压完")
}
