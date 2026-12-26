package util

import (
	"fmt"
	"strings"
)

// DiffSummary 计算两份文本的行级差异摘要。
func DiffSummary(oldText, newText string) string {
	if oldText == newText {
		return "两份内容完全一致"
	}
	oldLines := strings.Split(strings.TrimRight(oldText, "\n"), "\n")
	newLines := strings.Split(strings.TrimRight(newText, "\n"), "\n")
	common := 0
	for common < len(oldLines) && common < len(newLines) && oldLines[common] == newLines[common] {
		common++
	}
	oldEnd, newEnd := len(oldLines)-1, len(newLines)-1
	for oldEnd >= common && newEnd >= common && oldLines[oldEnd] == newLines[newEnd] {
		oldEnd--
		newEnd--
	}
	removed := oldEnd - common + 1
	added := newEnd - common + 1
	var b strings.Builder
	fmt.Fprintf(&b, "新增 %d 行，移除 %d 行，首个差异位于第 %d 行", added, removed, common+1)
	limit := added
	if removed > limit {
		limit = removed
	}
	if limit > 6 {
		limit = 6
	}
	b.WriteString("\n")
	for i := 0; i < removed && i < limit; i++ {
		b.WriteString("  - " + oldLines[common+i] + "\n")
	}
	for i := 0; i < added && i < limit; i++ {
		b.WriteString("  + " + newLines[common+i] + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
