package charset_test

import (
	"bytes"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/charset"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestMostlike 普通 UTF-8 与多种字节顺序标记分别返回对应名称。
func TestMostlike(t *testing.T) {
	testcheck.RequireEqualf(t, charset.Mostlike([]byte{0xdc, 0x30, 0x81, 0x30, 0, 0xdc, 0x40}), "gb18030", "最低分的唯一候选")
	for _, tc := range []struct{ sample, want string }{
		{"文档", "utf-8"}, {"\xef\xbb\xbfgo", "utf8"}, {"\xff\xfeA\x00", "utf16-le"}, {"\xfe\xff", "utf16-be"},
		{"\x00\x00\xfe\xff", "utf32-be"}, {"\xff\xfe\x00\x00", "utf32-le"}, {"\x84\x31\x95\x33", "gb18030"},
	} {
		testcheck.Equalf(t, charset.Mostlike([]byte(tc.sample)), tc.want, "输入 %x", tc.sample)
	}
}

// TestPossible 验证标记优先、短样本多解和仅有后备候选的情况。
func TestPossible(t *testing.T) {
	if got := charset.Possible([]byte("\xfe\xff")); !reflect.DeepEqual(got, []string{"utf16-be"}) {
		t.Errorf("标记候选 %v", got)
	}
	if got := charset.Possible([]byte("Go")); len(got) < 2 || got[0] != "utf-8" {
		t.Errorf("短文本候选 %v", got)
	}
	if got := charset.Possible([]byte{0xdc, 0x30, 0x81, 0x30, 0, 0xdc, 0x40}); !reflect.DeepEqual(got, []string{"gb18030"}) {
		t.Errorf("后备候选 %v", got)
	}
}

// TestNewReader 检查前缀与剩余字节只读一次，并识别未知编码。
func TestNewReader(t *testing.T) {
	r, err := charset.NewReader(strings.NewReader("\x42\x00"), "utf-16le", []byte("\xff\xfe\x41\x00"))
	testcheck.NoError(t, err)
	got, err := io.ReadAll(r)
	testcheck.Checkf(t, err == nil && string(got) == "AB", "读取 %q，错误 %v", got, err)
	if _, err := charset.NewReader(strings.NewReader(""), "utf8", nil); err != charset.ErrUnknown {
		t.Errorf("未注册名称返回 %v", err)
	}
}

// TestNeWriter 核对大端标记、中文往返和未注册编码的错误。
func TestNeWriter(t *testing.T) {
	var buf bytes.Buffer
	w, err := charset.NeWriter(&buf, "utf-16be", true)
	testcheck.NoError(t, err)
	if _, err = io.WriteString(w, "中"); err != nil {
		t.Fatal(err)
	}
	if err = w.(io.Closer).Close(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf.Bytes(), []byte{0xfe, 0xff, 0x4e, 0x2d}) {
		t.Fatalf("大端数据 %x", buf.Bytes())
	}
	r, err := charset.NewReader(strings.NewReader(""), "utf-16be", buf.Bytes())
	testcheck.NoError(t, err)
	got, err := io.ReadAll(r)
	testcheck.Checkf(t, err == nil && string(got) == "中", "读取 %q，错误 %v", got, err)
	if _, err = charset.NeWriter(io.Discard, "missing", false); err != charset.ErrUnknown {
		t.Errorf("未知编码返回 %v", err)
	}
}

// brokenStream 读完最后一段时报告截断。嵌入的 Reader 同时提供 WriteTo，直接使用它会漏报错误。
type brokenStream struct{ *strings.Reader }

// Read 返回剩余字节并在结尾报告读取失败。
func (s brokenStream) Read(dst []byte) (int, error) {
	n, e := s.Reader.Read(dst)
	if s.Len() == 0 {
		return n, io.ErrUnexpectedEOF
	}
	return n, e
}

// Test预读边界 匹配一个完整标记，保留后续内容和读到末尾时的错误。
func Test预读边界(t *testing.T) {
	const mark = "\xef\xbb\xbf"
	for _, head := range []string{mark, mark + mark, mark + "abc"} {
		in := brokenStream{strings.NewReader("尾\xff")}
		r, err := charset.NewReader(in, "utf8", []byte(head))
		testcheck.NoError(t, err)
		var b strings.Builder
		_, err = io.Copy(&b, r)
		testcheck.RequireErrorIs(t, err, io.ErrUnexpectedEOF)
		testcheck.Equal(t, b.String(), head[len(mark):]+"尾\xff")
	}
	for _, name := range []string{"", "utf8", "utf16-le", "utf16-be", "utf32-le", "utf32-be"} {
		if _, e := charset.NewReader(strings.NewReader(""), name, []byte("\xff")); e != charset.ErrUnknown {
			t.Errorf("%s 截断标记返回 %v", name, e)
		}
	}
	if _, e := charset.NewReader(strings.NewReader(""), "utf16-le", []byte("\xff\xfe\x00\x00")); e != charset.ErrUnknown {
		t.Errorf("忽略了更长的 UTF-32LE 标记，错误 %v", e)
	}
}
