package ui

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/sahaj-b/wakafetch/types"
)

var ansiRegex = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stringWidth(s string) int {
	w := 0
	for _, r := range s {
		if r >= 0x1100 && r <= 0x115F || // Hangul Jamo init. consonants
			r >= 0x2329 && r <= 0x232A || // angle brackets
			r >= 0x2E80 && r <= 0x2E99 || // CJK vertical
			r >= 0x2E9B && r <= 0x2EF3 || // CJK vertical
			r >= 0x2F00 && r <= 0x2FD5 || // Kangxi radicals
			r >= 0x2FF0 && r <= 0x2FFB || // Ideographic desc.
			r >= 0x3000 && r <= 0x303E || // CJK symbols
			r >= 0x3040 && r <= 0x309F || // Hiragana
			r >= 0x30A0 && r <= 0x30FF || // Katakana
			r >= 0x3130 && r <= 0x318F || // Hangul compat.
			r >= 0x31F0 && r <= 0x31FF || // Katakana extension
			r >= 0x3400 && r <= 0x4DB5 || // CJK extension A
			r >= 0x4E00 && r <= 0x9FFF || // CJK ideographs
			r >= 0xAC00 && r <= 0xD7AF || // Hangul syllables
			r >= 0xF900 && r <= 0xFAFF || // CJK compat. ideographs
			r >= 0xFE10 && r <= 0xFE19 || // Vertical forms
			r >= 0xFE30 && r <= 0xFE6F || // CJK vertical compat.
			r >= 0xFF00 && r <= 0xFF60 || // Fullwidth ASCII
			r >= 0xFFE0 && r <= 0xFFE6 || // Fullwidth symbols
			r >= 0x20000 && r <= 0x2FFFD || r >= 0x30000 && r <= 0x3FFFD {
			w += 2
		} else {
			w++
		}
	}
	return w
}

func stripANSI(s string) string {
	return ansiRegex.ReplaceAllString(s, "")
}

func visibleWidth(s string) int {
	return stringWidth(stripANSI(s))
}

func getMaxWidth(lines []string) int {
	maxW := 0
	for _, l := range lines {
		w := visibleWidth(l)
		if w > maxW {
			maxW = w
		}
	}
	return maxW
}

func padToWidth(s string, width int) string {
	pad := max(width-visibleWidth(s), 0)
	return s + strings.Repeat(" ", pad)
}

func formatDateRange(start, end string) string {
	if start == "" || end == "" {
		return ""
	}
	startParts := strings.Split(start, "T")
	endParts := strings.Split(end, "T")
	if len(startParts) < 1 || len(endParts) < 1 {
		return ""
	}
	startDate := startParts[0]
	endDate := endParts[0]

	const layout = "2006-01-02"
	const outLayout = "Jan 2"

	startTime, err1 := time.Parse(layout, startDate)
	endTime, err2 := time.Parse(layout, endDate)
	if err1 != nil || err2 != nil {
		return ""
	}

	startStr := startTime.Format(outLayout)
	endStr := endTime.Format(outLayout)

	if startDate == endDate {
		return startStr
	}
	return fmt.Sprintf("%s to %s", startStr, endStr)
}

func formatBestDay(dateStr string) string {
	if dateStr == "" {
		return "None"
	}
	dateParts := strings.Split(dateStr, "T")
	if len(dateParts) < 1 {
		return dateStr
	}

	const layout = "2006-01-02"
	const outLayout = "January 2, 2006"
	dateTime, err := time.Parse(layout, dateParts[0])
	if err != nil {
		return dateStr
	}
	return dateTime.Format(outLayout)
}

func formatDailyDate(dateStr string) string {
	if dateStr == "" {
		return ""
	}
	dateParts := strings.Split(dateStr, "T")
	if len(dateParts) < 1 {
		return dateStr
	}

	const layout = "2006-01-02"
	const outLayout = "Jan 2"
	dateTime, err := time.Parse(layout, dateParts[0])
	if err != nil {
		return dateStr
	}
	return dateTime.Format(outLayout)
}

func timeFmt(seconds float64) string {
	sec := int(seconds)
	if sec < 3600 {
		return fmt.Sprintf("%dm %ds", sec/60, sec%60)
	}
	hours := sec / 3600
	minutes := (sec % 3600) / 60
	return fmt.Sprintf("%dh %dm", hours, minutes)
}

func timeFmtPad(seconds, maxSeconds float64) string {
	sec := int(seconds)
	pad := 2
	if maxSeconds > 360000 {
		pad = 3
	}
	if sec < 3600 {
		return fmt.Sprintf("%*dm %2ds", pad, sec/60, sec%60)
	}
	hours := sec / 3600
	minutes := (sec % 3600) / 60
	return fmt.Sprintf("%*dh %2dm", pad, hours, minutes)
}

func topItemName(items []types.StatItem, skipUnknown bool) string {
	if len(items) == 0 {
		return "None"
	}
	top := items[0].Name
	if skipUnknown && top == "unknown" {
		if len(items) > 1 {
			top = items[1].Name
		}
	}
	return top
}

func Errorln(format string, args ...any) {
	fmt.Fprintf(os.Stderr, Clr.Red+format+Clr.Reset+"\n", args...)
	os.Exit(1)
}

func Warnln(format string, args ...any) {
	fmt.Fprintf(os.Stderr, Clr.Yellow+format+Clr.Reset+"\n", args...)
}
