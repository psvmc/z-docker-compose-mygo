package service

import (
	"os"
	"regexp"
	"strconv"
	"strings"

	"compose-studio/model"
)

// ParseEnv 解析 .env 文本为有序键值对。
func ParseEnv(content string) []model.KV {
	out := []model.KV{}
	for _, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if !isEnvKey(key) {
			continue
		}
		val = strings.TrimSpace(val)
		if len(val) >= 2 && val[0] == '"' && val[len(val)-1] == '"' {
			if unq, err := strconv.Unquote(val); err == nil {
				val = unq
			}
		} else if len(val) >= 2 && val[0] == '\'' && val[len(val)-1] == '\'' {
			val = val[1 : len(val)-1]
		} else {
			if idx := strings.Index(val, " #"); idx >= 0 {
				val = strings.TrimSpace(val[:idx])
			}
		}
		out = append(out, model.KV{Key: key, Value: val, HasValue: true})
	}
	return out
}

// FormatEnv 将键值对序列化为标准 .env 文本。
func FormatEnv(items []model.KV) string {
	var b strings.Builder
	b.WriteString("# 由 Compose 工坊生成，保存后自动参与 ${VAR} 变量解析\n")
	for _, kv := range items {
		k := strings.TrimSpace(kv.Key)
		if k == "" {
			continue
		}
		v := kv.Value
		if strings.ContainsAny(v, " #\n\r\"\\") {
			v = strconv.Quote(v)
		}
		b.WriteString(k + "=" + v + "\n")
	}
	return b.String()
}

// EnvMap 将键值对转换为映射。
func EnvMap(items []model.KV) map[string]string {
	m := make(map[string]string, len(items))
	for _, kv := range items {
		if strings.TrimSpace(kv.Key) != "" {
			m[strings.TrimSpace(kv.Key)] = kv.Value
		}
	}
	return m
}

// EffectiveEnv 返回合并了系统环境变量（优先级更高）的变量表。
func EffectiveEnv(items []model.KV) map[string]string {
	m := EnvMap(items)
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			m[k] = v
		}
	}
	return m
}

var interpPattern = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)([^}]*)\}`)

// Interpolate 预览 Compose 变量插值结果，支持 ${VAR}、${VAR:-默认}、${VAR-默认} 与 $$ 转义。
func Interpolate(src string, vars map[string]string) string {
	const dollarSentinel = "\x00DOLLAR\x00"
	src = strings.ReplaceAll(src, "$$", dollarSentinel)
	src = interpPattern.ReplaceAllStringFunc(src, func(match string) string {
		parts := interpPattern.FindStringSubmatch(match)
		name, mod := parts[1], parts[2]
		val, exists := vars[name]
		switch {
		case strings.HasPrefix(mod, ":-"):
			if !exists || val == "" {
				return strings.TrimPrefix(mod, ":-")
			}
			return val
		case strings.HasPrefix(mod, "-"):
			if !exists {
				return strings.TrimPrefix(mod, "-")
			}
			return val
		default:
			return val
		}
	})
	return strings.ReplaceAll(src, dollarSentinel, "$")
}

// ExtractEnvVars 提取 YAML 文本中出现的所有 ${VAR} 变量名（按首次出现顺序去重）。
func ExtractEnvVars(src string) []string {
	matches := interpPattern.FindAllStringSubmatch(src, -1)
	seen := map[string]bool{}
	out := []string{}
	for _, m := range matches {
		if !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out
}
