// 日期格式符与识别范围参考 GoFrame v2.4.1 的 gtime，见仓库 LICENSE。
// Copyright (c) 2017 john@goframe.org https://goframe.org

package ginhelper

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/duolabmeng6/goefun/v3/value"
)

var dateTokens = map[byte]string{
	'd': "02", 'D': "Mon", 'w': "Monday", 'N': "Monday", 'j': "2", 'S': "02",
	'l': "Monday", 'z': "", 'W': "", 'F': "January", 'm': "01", 'M': "Jan",
	'n': "1", 't': "", 'Y': "2006", 'y': "06", 'a': "pm", 'A': "PM",
	'g': "3", 'G': "15", 'h': "03", 'H': "15", 'i': "04", 's': "05",
	'u': "000", 'U': "", 'O': "-0700", 'P': "-07:00", 'T': "MST",
	'c': "2006-01-02T15:04:05-07:00", 'r': "Mon, 02 Jan 06 15:04 MST",
}

// dateLayout 把 date-format 的格式符转成 Go 时间布局，反斜线转义下一个字符。
func dateLayout(format string) string {
	var out strings.Builder
	for i := 0; i < len(format); i++ {
		ch := format[i]
		if ch == '\\' {
			i++
			if i < len(format) {
				out.WriteByte(format[i])
			}
		} else if token, ok := dateTokens[ch]; ok {
			if ch == 'u' && (i == 0 || format[i-1] != '.') {
				out.WriteByte('.')
			}
			out.WriteString(token)
		} else {
			out.WriteByte(ch)
		}
	}
	return out.String()
}

// timePart 紧随日期捕获组，依次捕获时分秒、小数秒、时区标记、方向和偏移量。
const timePart = `[:\sT-]*(\d{0,2}:?\d{0,2}:?\d{0,2})\.?(\d{0,9})([\sZ]?)([+-]?)([:\d]*)`

var (
	timestamp   = regexp.MustCompile(`^(-?\d+(\.\d+)?|-\.\d+)$`)
	numericDate = regexp.MustCompile(`(\d{4}[-/.]\d{1,2}[-/.]\d{1,2})` + timePart)
	namedDate   = regexp.MustCompile(`(\d{1,2}[-/.][A-Za-z]{3,}[-/.]\d{4})` + timePart)
	clockTime   = regexp.MustCompile(`\d{2}:\d{2}:\d{2}`)
)

// compareZeroTime 单字段模式下关联日期恒为零时间。空串与无法解析的值也按零时间比较。
func compareZeroTime(s string) int {
	var zero time.Time
	if timestamp.MatchString(s) {
		n := value.E到整数64位(s)
		if n == 0 {
			return 0
		}
		if n > 0 {
			return 1
		}
		return time.Unix(n, 0).Compare(zero)
	}
	fields := numericDate.FindStringSubmatch(s)
	if fields == nil {
		fields = namedDate.FindStringSubmatch(s)
	}
	if fields == nil {
		if clockTime.MatchString(s) {
			return -1
		}
		return 0
	}
	sep := strings.IndexAny(fields[1], "-/.")
	date := strings.Split(fields[1], fields[1][sep:sep+1])
	if len(date) != 3 {
		return 0
	}
	month, _ := strconv.Atoi(date[1])
	if len(date[0]) != 4 {
		date[0], date[2] = date[2], date[0]
		month = monthNumber(date[1])
	}
	year, _ := strconv.Atoi(date[0])
	day, _ := strconv.Atoi(date[2])
	if month == 0 || day == 0 {
		return 0
	}
	h, m, sec := clockParts(fields[2])
	ns, _ := strconv.Atoi(fields[3] + strings.Repeat("0", 9-len(fields[3])))
	loc := time.Local
	if fields[4] != "" || fields[6] != "" {
		zone := strings.ReplaceAll(fields[6], ":", "")
		if len(zone) <= 6 {
			zh, zm, zs := clockParts(zone)
			if zh > 24 || zm > 59 || zs > 59 {
				return 0
			}
			offset := 3600*zh + 60*zm + zs
			if fields[5] != "+" {
				offset = -offset
			}
			loc = time.FixedZone("", offset)
		}
	}
	return time.Date(year, time.Month(month), day, h, m, sec, ns, loc).Compare(zero)
}

// clockParts 从紧凑或带冒号的时间中依次读取时、分、秒，缺位在右侧补零。
func clockParts(s string) (int, int, int) {
	digits := strings.ReplaceAll(s, ":", "") + "000000"
	h, _ := strconv.Atoi(digits[:2])
	m, _ := strconv.Atoi(digits[2:4])
	sec, _ := strconv.Atoi(digits[4:6])
	return h, m, sec
}

// monthNumber 识别英文月份全称及缩写。
func monthNumber(s string) int {
	for m := time.January; m <= time.December; m++ {
		if strings.EqualFold(s, m.String()) || strings.EqualFold(s, m.String()[:3]) || m == time.September && strings.EqualFold(s, "sept") {
			return int(m)
		}
	}
	return 0
}
