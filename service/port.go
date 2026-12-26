package service

import (
	"strings"

	"compose-studio/model"
)

const portVarSentinel = "\x00PORTVAR\x00"

// splitOutsideBraces 按分隔符切分字符串，忽略 ${...} 变量表达式与 IPv6 [...] 内部的冒号。
func splitOutsideBraces(s string, sep byte) []string {
	out := []string{}
	depth := 0
	brackets := 0
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '{':
			if i > 0 && s[i-1] == '$' {
				depth++
			}
		case '}':
			if depth > 0 {
				depth--
			}
		case '[':
			brackets++
		case ']':
			if brackets > 0 {
				brackets--
			}
		default:
			if s[i] == sep && depth == 0 && brackets == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	out = append(out, s[start:])
	return out
}

// resolvePortToken 解析端口片段中的 ${VAR} / ${VAR:-默认} 表达式。
// 返回可用于数值范围检查的目标字符串；若含无默认值的未知变量则返回 checkRange=false，
// 表示交由 docker compose 运行时替换校验，静态检查不将其误报为非法端口。
func resolvePortToken(seg string, vars map[string]string) (resolved string, checkRange bool, balanced bool) {
	// 检查 ${ 与 } 是否正确配对
	depth := 0
	for i := 0; i < len(seg); i++ {
		if i > 0 && seg[i] == '{' && seg[i-1] == '$' {
			depth++
		} else if seg[i] == '}' && depth > 0 {
			depth--
		}
	}
	balanced = depth == 0

	replaced := interpPattern.ReplaceAllStringFunc(seg, func(match string) string {
		m := interpPattern.FindStringSubmatch(match)
		name, mod := m[1], m[2]
		if v, ok := vars[name]; ok && v != "" {
			return v
		}
		if strings.HasPrefix(mod, ":-") {
			return strings.TrimPrefix(mod, ":-")
		}
		if strings.HasPrefix(mod, "-") {
			return strings.TrimPrefix(mod, "-")
		}
		return portVarSentinel
	})
	if strings.Contains(replaced, portVarSentinel) {
		return "", false, balanced
	}
	return strings.TrimSpace(replaced), true, balanced
}

// validatePortToken 检查单个端口（published 或 target）是否合法。
// 纯数字、区间（如 8000-8010）或合法的变量插值表达式返回 true。
func validatePortToken(seg string, vars map[string]string) bool {
	seg = strings.TrimSpace(seg)
	if seg == "" {
		return false
	}
	resolved, checkRange, balanced := resolvePortToken(seg, vars)
	if !balanced {
		return false
	}
	if !checkRange {
		return true
	}
	return validPortRange(resolved)
}

// portVarsFromEnv 将 .env 键值对转换为端口解析映射。
func portVarsFromEnv(items []model.KV) map[string]string {
	m := make(map[string]string, len(items))
	for _, kv := range items {
		k := strings.TrimSpace(kv.Key)
		if k != "" {
			m[k] = strings.TrimSpace(kv.Value)
		}
	}
	return m
}
