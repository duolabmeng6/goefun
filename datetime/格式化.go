package datetime

import (
	"fmt"
	"strconv"
	"strings"
)

var 时间布局 = map[rune]string{
	'Y': "2006", 'y': "06", 'm': "01", 'n': "1", 'M': "Jan", 'F': "January", 'd': "02", 'D': "Mon", 'l': "Monday",
	'H': "15", 'h': "03", 'g': "3", 'i': "04", 's': "05", 'a': "pm", 'A': "PM",
	'O': "-0700", 'P': "-07:00", 'T': "MST", 'c': "2006-01-02T15:04:05-07:00", 'r': "Mon, 02 Jan 06 15:04 MST",
}

// 日期格式 逐个解析标记和转义，避免文字中的数字被误作 Go 布局的一部分。
func 日期格式(d *E日期时间型, format string) string {
	var out strings.Builder
	t := d.Time
	escaped := false
	for _, r := range format {
		if escaped {
			out.WriteRune(r)
			escaped = false
			continue
		}
		if layout, ok := 时间布局[r]; ok {
			out.WriteString(t.Format(layout))
			continue
		}
		switch r {
		case '\\':
			escaped = true
		case 'j':
			out.WriteString(strconv.Itoa(t.Day()))
		case 'G':
			out.WriteString(strconv.Itoa(t.Hour()))
		case 'u':
			fmt.Fprintf(&out, "%03d", d.E取毫秒())
		case 'w':
			out.WriteString(strconv.Itoa(int(t.Weekday())))
		case 'N':
			out.WriteString(strconv.FormatInt(d.E取星期几(), 10))
		case 't':
			out.WriteString(strconv.FormatInt(d.E取月天数(), 10))
		case 'U':
			out.WriteString(strconv.FormatInt(t.Unix(), 10))
		case 'z':
			out.WriteString(strconv.Itoa(t.YearDay() - 1))
		case 'W':
			_, week := t.ISOWeek()
			fmt.Fprintf(&out, "%02d", week)
		case 'S':
			switch t.Day() {
			case 1, 21, 31:
				out.WriteString("st")
			case 2, 22:
				out.WriteString("nd")
			case 3, 23:
				out.WriteString("rd")
			default:
				out.WriteString("th")
			}
		default:
			out.WriteRune(r)
		}
	}
	if escaped {
		out.WriteRune('\\')
	}
	return out.String()
}
