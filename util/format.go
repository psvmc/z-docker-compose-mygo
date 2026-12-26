package util

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// TimeLabel 将时间格式化为中文界面易读的时间文本。
func TimeLabel(t time.Time) string {
	if t.IsZero() {
		return "暂无记录"
	}
	return t.Local().Format("2006-01-02 15:04")
}

// RelativeTime 返回“刚刚 / n 分钟前”等中文相对时间。
func RelativeTime(t time.Time) string {
	if t.IsZero() {
		return "暂无记录"
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "刚刚"
	case d < time.Hour:
		return fmt.Sprintf("%d 分钟前", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d 小时前", int(d.Hours()))
	default:
		return TimeLabel(t)
	}
}

// ProjectKey 返回文件或项目的稳定标识，用于快照归档。
func ProjectKey(filePath, projectName string) string {
	if strings.TrimSpace(filePath) != "" {
		p := strings.ToLower(filepath.Clean(filePath))
		return p
	}
	if strings.TrimSpace(projectName) != "" {
		return "untitled:" + strings.ToLower(strings.TrimSpace(projectName))
	}
	return "untitled:default"
}

var nonProjectChar = regexp.MustCompile(`[^a-z0-9_-]+`)

// ComposeProjectName 规范化 Docker Compose 项目名。
func ComposeProjectName(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = nonProjectChar.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-_")
	if s == "" {
		return "compose-app"
	}
	if s[0] < 'a' || s[0] > 'z' {
		s = "app-" + s
	}
	if len(s) > 48 {
		s = strings.Trim(s[:48], "-_")
	}
	return s
}

// TruncateRunes 按字符数截断字符串。
func TruncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}
