//go:build !windows

package util

// InitConsole 在非 Windows 平台终端默认使用 UTF-8，无需额外处理。
func InitConsole() {}
