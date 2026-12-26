package pages

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"compose-studio/model"
	"compose-studio/ui/components"
	"compose-studio/ui/styles"
)

func healthResourcesPanel(st *State, svc model.Service) {
	hc := svc.Healthcheck
	enabled := ui.NewSignal(hc.Defined)
	test := ui.NewSignal(hc.Test)
	interval := ui.NewSignal(hc.Interval)
	timeout := ui.NewSignal(hc.Timeout)
	startPeriod := ui.NewSignal(hc.StartPeriod)
	retries := ui.NewSignal(itoa(maxInt(hc.Retries, 3)))

	cpu := ui.NewSignal(svc.CPULimit)
	memory := ui.NewSignal(svc.MemoryLimit)
	scaleStr := ui.NewSignal(itoa(maxInt(svc.Scale, 1)))
	logDriver := ui.NewSignal(svc.LoggingDriver)

	ui.Column().Style(styles.Stack, s.Gap(16)).Children(func() {
		components.Card(func() {
			components.CardHeader("健康检查 healthcheck", "合理配置健康检查可避免依赖服务在数据库未就绪时提前启动", func() {
				components.PrimaryIcon(components.Save, "保存健康检查", func() {
					rn, _ := strconv.Atoi(retries.Peek())
					st.SaveHealth(svc.Name, model.Healthcheck{
						Defined: enabled.Peek(), Test: test.Peek(), Interval: interval.Peek(),
						Timeout: timeout.Peek(), Retries: rn, StartPeriod: startPeriod.Peek(),
					})
				})
			})
			components.SwitchRow("配置健康检查", "关闭并保存后将从 YAML 中移除整个 healthcheck 字段", enabled)
			ui.Column().Style(styles.FormGrid2).Children(func() {
				components.TextField("检测命令 test", "例如 CMD-SHELL curl -fs http://localhost:8080/healthz || exit 1", test)
				components.TextField("检测间隔 interval", "例如 10s、30s、1m", interval)
				components.TextField("超时时间 timeout", "例如 5s", timeout)
				components.TextField("启动宽限期 start_period", "例如 30s（可选）", startPeriod)
			})
			components.TextField("重试次数 retries", "例如 5", retries)
		})

		components.Card(func() {
			components.CardHeader("部署资源与日志", "配置容器副本数、CPU/内存上限以及日志驱动", func() {
				components.PrimaryIcon(components.Save, "保存资源与日志", func() {
					sc, _ := strconv.Atoi(scaleStr.Peek())
					st.SaveResources(svc.Name, model.ResourceDraft{
						CPULimit: cpu.Peek(), MemoryLimit: memory.Peek(), Scale: sc, LoggingDriver: logDriver.Peek(),
					})
				})
			})
			ui.Column().Style(styles.FormGrid2).Children(func() {
				components.TextField("CPU 上限 deploy.resources.limits.cpus", "例如 0.5 或 2（留空不限制）", cpu)
				components.TextField("内存上限 deploy.resources.limits.memory", "例如 512m 或 2g（留空不限制）", memory)
				components.TextField("副本数 deploy.replicas", "例如 1（普通端口映射多副本会冲突）", scaleStr)
				components.Field("日志驱动 logging.driver", "local 驱动支持日志轮转，适合生产环境", func() {
					ui.SelectNamed(logDriver, withCurrent([]string{"", "json-file", "local", "journald", "syslog", "fluentd", "none"}, logDriver.Peek()), logDriverName).
						Label("日志驱动").Style(styles.Input)
				})
			})
		})
	})
}

func labelsAdvancedPanel(st *State, svc model.Service) {
	ui.Column().Style(styles.Stack, s.Gap(16)).Children(func() {
		components.KVEditor(components.KVEditorProps{
			Title: "服务标签 labels", Hint: "常用于反向代理路由、监控发现与团队元数据标注",
			KeyPlaceholder: "标签键，例如 com.example.tier", ValPlaceholder: "标签值",
			Initial: svc.Labels,
			OnSave:  func(items []model.KV) error { return st.SaveKV(svc.Name, "labels", items) },
		})
		components.StringListEditor(components.ListEditorProps{
			Title: "激活配置 profiles", Hint: "为服务指定 profile 后，仅在 docker compose --profile xxx 启用时运行",
			Placeholder: "例如 dev、prod", Initial: svc.Profiles, QuickExamples: []string{"dev", "prod", "debug"},
			OnSave: func(items []string) error { return st.SaveStringList(svc.Name, "profiles", items) },
		})
		components.StringListEditor(components.ListEditorProps{
			Title: "增加 Linux 能力 cap_add", Hint: "按需最小授权，不建议滥用 NET_ADMIN 或 SYS_ADMIN",
			Placeholder: "例如 NET_BIND_SERVICE", Initial: svc.CapAdd, QuickExamples: []string{"NET_BIND_SERVICE", "NET_ADMIN", "SYS_PTRACE"},
			OnSave: func(items []string) error { return st.SaveStringList(svc.Name, "cap_add", items) },
		})
		components.StringListEditor(components.ListEditorProps{
			Title: "自定义 DNS 服务器 dns", Hint: "指定容器内使用的 DNS 解析地址",
			Placeholder: "例如 223.5.5.5", Initial: svc.DNS, QuickExamples: []string{"223.5.5.5", "8.8.8.8"},
			OnSave: func(items []string) error { return st.SaveStringList(svc.Name, "dns", items) },
		})
	})
}

func logDriverName(v string) string {
	switch v {
	case "":
		return "默认（跟随 Docker 守护进程）"
	case "json-file":
		return "json-file · 标准 JSON 文件日志"
	case "local":
		return "local · 本地轮转日志（推荐生产）"
	case "journald":
		return "journald · systemd 日志"
	case "syslog":
		return "syslog · 远程 Syslog"
	case "fluentd":
		return "fluentd · Fluentd 采集"
	case "none":
		return "none · 禁用日志"
	default:
		return v
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
