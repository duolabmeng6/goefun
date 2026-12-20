// Package storagetest 在隔离的测试空间中检查各文件后端遵循的共同约定。
package storagetest

import (
	"bytes"
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/duolabmeng6/goefun/v2/storage"
)

// Check 依次验证写入、元数据、复制、移动、删除以及对应的对象状态。
// 仅用于空的临时目录或本地模拟服务。会覆盖 a.txt、b.txt 和 c.txt 并保留 a.txt。
func Check(disk storage.E文件储存接口) error {
	for _, n := range []int{1, 13, 511, 513, 4096} {
		data := bytes.Repeat([]byte{byte(n)}, n)
		if err := disk.Put("a.txt", data); err != nil {
			return err
		}
		if ok, err := disk.Copy("a.txt", "b.txt"); !ok || err != nil {
			return fmt.Errorf("复制长度 %d 失败 %v", n, err)
		}
		if ok, err := disk.Move("b.txt", "b.txt"); ok && err != nil {
			return fmt.Errorf("同名移动同时报告成功和错误 %v", err)
		}
		for _, key := range []string{"a.txt", "b.txt"} {
			got, err := disk.Get(key)
			if err != nil || !bytes.Equal(got, data) {
				return fmt.Errorf("长度 %d 的 %s 内容异常 %v", n, key, err)
			}
			if size, err := disk.Size(key); err != nil || size != int64(n) {
				return fmt.Errorf("%s 长度 %d，期望 %d，错误 %v", key, size, n, err)
			}
		}
	}
	data := []byte(strings.Repeat("x", 512))
	if err := disk.Put("a.txt", data); err != nil {
		return err
	}
	if got, err := disk.Get("a.txt"); err != nil || !bytes.Equal(got, data) {
		return fmt.Errorf("回读长度 %d，错误 %v", len(got), err)
	}
	if found, err := disk.Exists("a.txt"); err != nil || !found {
		return fmt.Errorf("文件应存在 %t，错误 %v", found, err)
	}
	if size, err := disk.Size("a.txt"); err != nil || size != 512 {
		return fmt.Errorf("字节数 %d，错误 %v", size, err)
	}
	if mime, err := disk.MimeType("a.txt"); err != nil || !strings.HasPrefix(mime, "text/plain") {
		return fmt.Errorf("类型 %s，错误 %v", mime, err)
	}
	if ok, err := disk.Copy("a.txt", "b.txt"); err != nil || !ok {
		return fmt.Errorf("复制 %t，错误 %v", ok, err)
	}
	if ok, err := disk.Move("b.txt", "c.txt"); err != nil || !ok {
		return fmt.Errorf("移动 %t，错误 %v", ok, err)
	}
	if got, err := disk.Get("c.txt"); err != nil || !bytes.Equal(got, data) {
		return fmt.Errorf("移动后回读长度 %d，错误 %v", len(got), err)
	}
	names, err := disk.List("")
	if err != nil {
		return err
	}
	sort.Strings(names)
	if !reflect.DeepEqual(names, []string{"a.txt", "c.txt"}) {
		return fmt.Errorf("文件列表 %v", names)
	}
	if err := disk.Delete("c.txt"); err != nil {
		return err
	}
	if found, _ := disk.Exists("c.txt"); found {
		return fmt.Errorf("删除后仍能找到目标")
	}
	// 同一键移动可拒绝或作为空操作，但成功返回后不能丢失原值。
	_, _ = disk.Move("a.txt", "a.txt")
	if got, err := disk.Get("a.txt"); err != nil || !bytes.Equal(got, data) {
		return fmt.Errorf("同名移动后文件丢失或损坏，错误 %v", err)
	}
	return nil
}
