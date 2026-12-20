package datetime

import (
	"strconv"
	"unicode/utf8"
)

var 时间布局 = map[rune]string{
	'Y': "2006", 'y': "06", 'm': "01", 'n': "1", 'M': "Jan", 'F': "January", 'd': "02", 'D': "Mon", 'l': "Monday",
	'H': "15", 'h': "03", 'g': "3", 'i': "04", 's': "05", 'a': "pm", 'A': "PM",
	'O': "-0700", 'P': "-07:00", 'T': "MST", 'c': "2006-01-02T15:04:05-07:00", 'r': "Mon, 02 Jan 06 15:04 MST",
}

// 日期格式 逐个解析标记和转义，避免文字中的数字被误作 Go 布局的一部分。
func 日期格式(d *E日期时间型, format string) string {
	var buf [64]byte
	out := buf[:0]
	t := d.Time
	escaped := false
	for _, r := range format {
		if escaped {
			out = utf8.AppendRune(out, r)
			escaped = false
			continue
		}
		if layout, ok := 时间布局[r]; ok {
			out = t.AppendFormat(out, layout)
			continue
		}
		switch r {
		case '\\':
			escaped = true
		case 'j':
			out = strconv.AppendInt(out, int64(t.Day()), 10)
		case 'G':
			out = strconv.AppendInt(out, int64(t.Hour()), 10)
		case 'u':
			ms := d.E取毫秒()
			out = append(out, '0'+byte(ms/100), '0'+byte(ms/10%10), '0'+byte(ms%10))
		case 'w':
			out = strconv.AppendInt(out, int64(t.Weekday()), 10)
		case 'N':
			out = strconv.AppendInt(out, d.E取星期几(), 10)
		case 't':
			out = strconv.AppendInt(out, d.E取月天数(), 10)
		case 'U':
			out = strconv.AppendInt(out, t.Unix(), 10)
		case 'z':
			out = strconv.AppendInt(out, int64(t.YearDay()-1), 10)
		case 'W':
			_, week := t.ISOWeek()
			out = append(out, '0'+byte(week/10), '0'+byte(week%10))
		case 'S':
			switch t.Day() {
			case 1, 21, 31:
				out = append(out, "st"...)
			case 2, 22:
				out = append(out, "nd"...)
			case 3, 23:
				out = append(out, "rd"...)
			default:
				out = append(out, "th"...)
			}
		default:
			out = utf8.AppendRune(out, r)
		}
	}
	if escaped {
		out = append(out, '\\')
	}
	return string(out)
}
