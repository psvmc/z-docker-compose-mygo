package service

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"compose-studio/model"
)

// ValidateCompose 执行纯 Go 静态规则检查，无需安装 Docker。
func ValidateCompose(src string) (model.Project, []model.Diagnostic) {
	return ValidateComposeWithEnv(src, nil)
}

// ValidateComposeWithEnv 结合 .env 变量执行静态规则检查，正确处理 ${PORT:-8088} 等端口写法。
func ValidateComposeWithEnv(src string, envItems []model.KV) (model.Project, []model.Diagnostic) {
	vars := portVarsFromEnv(envItems)
	p := ParseCompose(src)
	diags := []model.Diagnostic{}
	if p.ParseErr != "" {
		return p, append(diags, model.Diagnostic{
			Severity: "error", Field: "YAML", Title: "YAML 结构解析失败",
			Detail: "无法按 Compose 格式解析：" + p.ParseErr + "。请前往“YAML 源码”页修复。",
		})
	}
	if len(p.Services) == 0 {
		diags = append(diags, model.Diagnostic{
			Severity: "warning", Field: "services", Title: "尚未定义任何服务",
			Detail: "点击“新建服务”或使用内置模板快速创建编排。",
		})
	}

	declaredNets := map[string]bool{"default": true}
	for _, n := range p.Networks {
		declaredNets[n.Name] = true
	}
	declaredVols := map[string]bool{}
	for _, v := range p.Volumes {
		declaredVols[v.Name] = true
	}

	serviceNames := map[string]bool{}
	containerNames := map[string]string{}
	hostPorts := map[string]string{}
	validRestart := map[string]bool{
		"no": true, "always": true, "unless-stopped": true, "on-failure": true,
	}

	for _, s := range p.Services {
		serviceNames[s.Name] = true
		if s.Image == "" && !s.HasBuild {
			diags = append(diags, model.Diagnostic{
				Severity: "error", Service: s.Name, Field: "image",
				Title: "缺少镜像或构建配置", Detail: "服务必须配置 image 或 build 字段之一。",
			})
		}
		if s.ContainerName != "" {
			if other, ok := containerNames[s.ContainerName]; ok && other != s.Name {
				diags = append(diags, model.Diagnostic{
					Severity: "warning", Service: s.Name, Field: "container_name",
					Title: "容器名称重复", Detail: fmt.Sprintf("container_name“%s”同时被服务 %s 使用，可能导致启动冲突。", s.ContainerName, other),
				})
			}
			containerNames[s.ContainerName] = s.Name
		}
		if s.Restart != "" && !validRestart[s.Restart] && !strings.HasPrefix(s.Restart, "on-failure:") {
			diags = append(diags, model.Diagnostic{
				Severity: "warning", Service: s.Name, Field: "restart",
				Title: "重启策略不规范", Detail: fmt.Sprintf("当前 restart 为“%s”，推荐 always、unless-stopped、no 或 on-failure[:次数]。", s.Restart),
			})
		}
		for _, port := range s.Ports {
			checkPort(port, s.Name, hostPorts, &diags, vars)
		}
		seenEnv := map[string]bool{}
		for _, kv := range s.Environment {
			if seenEnv[kv.Key] {
				diags = append(diags, model.Diagnostic{
					Severity: "warning", Service: s.Name, Field: "environment",
					Title: "环境变量重复", Detail: "环境变量“" + kv.Key + "”重复定义，后面的值会覆盖前面的值。",
				})
			}
			seenEnv[kv.Key] = true
			if !isEnvKey(kv.Key) {
				diags = append(diags, model.Diagnostic{
					Severity: "warning", Service: s.Name, Field: "environment",
					Title: "环境变量键名不规范", Detail: fmt.Sprintf("“%s”包含特殊字符，建议仅使用字母、数字和下划线。", kv.Key),
				})
			}
		}
		for _, dep := range s.DependsOn {
			if !serviceNames[dep] && !hasServiceNamed(p, dep) {
				diags = append(diags, model.Diagnostic{
					Severity: "error", Service: s.Name, Field: "depends_on",
					Title: "依赖了不存在的服务", Detail: fmt.Sprintf("depends_on 引用的服务“%s”未在 services 中定义。", dep),
				})
			}
		}
		if len(s.Networks) == 0 {
			// Compose 隐式 default 网络无需声明。
		}
		for _, n := range s.Networks {
			if !declaredNets[n] {
				diags = append(diags, model.Diagnostic{
					Severity: "warning", Service: s.Name, Field: "networks",
					Title: "未声明的网络引用", Detail: fmt.Sprintf("网络“%s”未在顶层 networks 中声明，将使用外部网络或导致校验失败。", n),
				})
			}
		}
		for _, v := range s.Volumes {
			srcName := volumeSource(v)
			if srcName != "" && !declaredVols[srcName] {
				diags = append(diags, model.Diagnostic{
					Severity: "warning", Service: s.Name, Field: "volumes",
					Title: "命名卷未在顶层声明", Detail: fmt.Sprintf("卷“%s”未在顶层 volumes 中声明；若是绑定挂载请使用 ./ 或绝对路径开头。", srcName),
				})
			}
		}
		if s.Healthcheck.Defined && !s.Healthcheck.Disable {
			if s.Healthcheck.Test == "" {
				diags = append(diags, model.Diagnostic{
					Severity: "error", Service: s.Name, Field: "healthcheck",
					Title: "健康检查缺少命令", Detail: "healthcheck.test 为空，容器启动后可能被判定为不健康。",
				})
			}
			if d := s.Healthcheck.Interval; d != "" && !validDuration(d) {
				diags = append(diags, model.Diagnostic{
					Severity: "warning", Service: s.Name, Field: "healthcheck",
					Title: "健康检查周期格式异常", Detail: fmt.Sprintf("interval“%s”不是有效的时长（如 10s、30s、1m）。", d),
				})
			}
		}
	}

	for _, cycle := range dependencyCycles(p) {
		diags = append(diags, model.Diagnostic{
			Severity: "error", Service: cycle[0], Field: "depends_on",
			Title: "服务依赖存在循环", Detail: "循环依赖链：" + strings.Join(append(cycle, cycle[0]), " → "),
		})
	}
	if len(diags) == 0 {
		diags = append(diags, model.Diagnostic{
			Severity: "info", Field: "all", Title: "静态检查全部通过",
			Detail: fmt.Sprintf("共检查 %d 个服务、%d 条端口映射与 %d 条依赖关系，未发现配置风险。", len(p.Services), countPorts(p), countDeps(p)),
		})
	}
	return p, diags
}

func hasServiceNamed(p model.Project, name string) bool {
	_, ok := FindService(p, name)
	return ok
}

func isEnvKey(k string) bool {
	if k == "" {
		return false
	}
	for i, r := range k {
		if r == '_' || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (i > 0 && r >= '0' && r <= '9') {
			continue
		}
		return false
	}
	return true
}

func validDuration(s string) bool {
	s = strings.TrimSpace(s)
	if _, err := time.ParseDuration(s); err == nil {
		return true
	}
	if n, err := strconv.Atoi(s); err == nil && n > 0 {
		return true
	}
	return false
}

func volumeSource(v string) string {
	if len(v) >= 2 && v[1] == ':' { // Windows 盘符 C:\...
		return ""
	}
	src := strings.TrimSpace(strings.SplitN(v, ":", 3)[0])
	if src == "" || strings.HasPrefix(src, ".") || strings.HasPrefix(src, "/") ||
		strings.HasPrefix(src, "~") || strings.HasPrefix(src, "\\") {
		return ""
	}
	return src
}

func checkPort(raw, svc string, seen map[string]string, diags *[]model.Diagnostic, vars map[string]string) {
	s := strings.TrimSpace(raw)
	proto := "tcp"
	slashParts := splitOutsideBraces(s, '/')
	if len(slashParts) > 1 {
		s = strings.Join(slashParts[:len(slashParts)-1], "/")
		proto = strings.ToLower(strings.TrimSpace(slashParts[len(slashParts)-1]))
		if proto != "tcp" && proto != "udp" && !strings.Contains(proto, "${") {
			*diags = append(*diags, model.Diagnostic{
				Severity: "warning", Service: svc, Field: "ports",
				Title: "端口协议不常见", Detail: fmt.Sprintf("端口“%s”使用了未识别的协议“%s”。", raw, proto),
			})
		}
	}
	parts := splitOutsideBraces(s, ':')
	if len(parts) > 3 {
		*diags = append(*diags, model.Diagnostic{
			Severity: "error", Service: svc, Field: "ports",
			Title: "端口格式错误", Detail: fmt.Sprintf("端口映射“%s”包含过多冒号分隔段（IPv6 地址请使用 [::1]:8080:80 格式）。", raw),
		})
		return
	}
	target := parts[len(parts)-1]
	pub := ""
	if len(parts) >= 2 {
		pub = parts[len(parts)-2]
	}
	// "80" 单独写法表示随机宿主机端口；${PORT} 等表达式交由变量与默认值解析。
	if !validatePortToken(target, vars) || (pub != "" && !validatePortToken(pub, vars)) {
		*diags = append(*diags, model.Diagnostic{
			Severity: "error", Service: svc, Field: "ports",
			Title: "端口超出有效范围", Detail: fmt.Sprintf("端口映射“%s”解析后的端口必须是 1-65535 的整数或合法区间（支持 ${VAR:-默认值}）。", raw),
		})
		return
	}
	if pub != "" {
		if resolvedPub, checkRange, _ := resolvePortToken(pub, vars); checkRange && resolvedPub != "" {
			key := resolvedPub + "/" + proto
			if prev, ok := seen[key]; ok && prev != svc {
				*diags = append(*diags, model.Diagnostic{
					Severity: "warning", Service: svc, Field: "ports",
					Title: "宿主机端口可能被重复占用", Detail: fmt.Sprintf("宿主机端口 %s（%s）与服务 %s 的映射重叠，若绑定地址不同可忽略。", resolvedPub, proto, prev),
				})
			}
			seen[key] = svc
		}
	}
}

func validPortRange(s string) bool {
	a, b, hasRange := strings.Cut(s, "-")
	ai, err := strconv.Atoi(a)
	if err != nil || ai < 1 || ai > 65535 {
		return false
	}
	if !hasRange {
		return true
	}
	bi, err := strconv.Atoi(b)
	return err == nil && bi >= ai && bi <= 65535
}

func dependencyCycles(p model.Project) [][]string {
	state := map[string]int{}
	stack := []string{}
	cycles := [][]string{}
	seenSig := map[string]bool{}
	adj := map[string][]string{}
	for _, s := range p.Services {
		adj[s.Name] = s.DependsOn
	}
	var dfs func(string)
	dfs = func(u string) {
		state[u] = 1
		stack = append(stack, u)
		for _, v := range adj[u] {
			if _, ok := adj[v]; !ok {
				continue
			}
			if state[v] == 1 {
				cyc := []string{}
				for i := len(stack) - 1; i >= 0; i-- {
					cyc = append([]string{stack[i]}, cyc...)
					if stack[i] == v {
						break
					}
				}
				sig := strings.Join(cyc, ">")
				if !seenSig[sig] {
					seenSig[sig] = true
					cycles = append(cycles, cyc)
				}
			} else if state[v] == 0 {
				dfs(v)
			}
		}
		stack = stack[:len(stack)-1]
		state[u] = 2
	}
	for _, s := range p.Services {
		if state[s.Name] == 0 {
			dfs(s.Name)
		}
	}
	return cycles
}

func countPorts(p model.Project) int {
	n := 0
	for _, s := range p.Services {
		n += len(s.Ports)
	}
	return n
}

func countDeps(p model.Project) int {
	n := 0
	for _, s := range p.Services {
		n += len(s.DependsOn)
	}
	return n
}

// TopologyLayer 是按 depends_on 拓扑分层后的服务集合。
type TopologyLayer struct {
	Index    int
	Caption  string
	Services []model.Service
}

// BuildTopology 将服务按依赖深度分层，供拓扑画布展示。
func BuildTopology(p model.Project) []TopologyLayer {
	layerOf := map[string]int{}
	var depth func(string, map[string]bool) int
	depth = func(name string, visiting map[string]bool) int {
		if v, ok := layerOf[name]; ok {
			return v
		}
		if visiting[name] {
			return 0
		}
		visiting[name] = true
		s, ok := FindService(p, name)
		d := 0
		if ok {
			for _, dep := range s.DependsOn {
				if _, exists := FindService(p, dep); exists {
					if v := depth(dep, visiting) + 1; v > d {
						d = v
					}
				}
			}
		}
		delete(visiting, name)
		layerOf[name] = d
		return d
	}
	maxLayer := 0
	for _, s := range p.Services {
		if l := depth(s.Name, map[string]bool{}); l > maxLayer {
			maxLayer = l
		}
	}
	out := make([]TopologyLayer, 0, maxLayer+1)
	for i := 0; i <= maxLayer; i++ {
		caption := fmt.Sprintf("第 %d 层 · 依赖入口", i+1)
		if i == 0 {
			caption = "第 1 层 · 基础依赖（数据库 / 缓存）"
		} else if i == maxLayer && maxLayer > 0 {
			caption = fmt.Sprintf("第 %d 层 · 前端与接入层", i+1)
		}
		layer := TopologyLayer{Index: i, Caption: caption, Services: []model.Service{}}
		for _, s := range p.Services {
			if layerOf[s.Name] == i {
				layer.Services = append(layer.Services, s)
			}
		}
		out = append(out, layer)
	}
	return out
}
