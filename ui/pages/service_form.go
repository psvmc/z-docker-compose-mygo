package pages

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"compose-studio/model"
	"compose-studio/ui/components"
	"compose-studio/ui/styles"
)

func basicServicePanel(st *State, svc model.Service) {
	name := ui.NewSignal(svc.Name)
	image := ui.NewSignal(svc.Image)
	build := ui.NewSignal(svc.Build)
	containerName := ui.NewSignal(svc.ContainerName)
	hostname := ui.NewSignal(svc.Hostname)
	restart := ui.NewSignal(svc.Restart)
	command := ui.NewSignal(svc.Command)
	entrypoint := ui.NewSignal(svc.Entrypoint)
	workingDir := ui.NewSignal(svc.WorkingDir)
	user := ui.NewSignal(svc.User)
	stopGrace := ui.NewSignal(svc.StopGrace)
	networkMode := ui.NewSignal(svc.NetworkMode)
	privileged := ui.NewSignal(svc.Privileged)
	readOnly := ui.NewSignal(svc.ReadOnly)
	initProc := ui.NewSignal(svc.Init)
	stdinOpen := ui.NewSignal(svc.StdinOpen)
	tty := ui.NewSignal(svc.TTY)

	ui.Column().Style(styles.Stack, s.Gap(16)).Children(func() {
		components.Card(func() {
			components.CardHeader("基础与镜像", "修改服务名称会同步更新其他服务的 depends_on 引用", func() {
				components.PrimaryIcon(components.Save, "保存基础配置", func() {
					st.SaveBasicDraft(svc.Name, model.BasicDraft{
						NewName: name.Peek(), Image: image.Peek(), Build: build.Peek(),
						ContainerName: containerName.Peek(), Hostname: hostname.Peek(),
						Restart: restart.Peek(), Command: command.Peek(), Entrypoint: entrypoint.Peek(),
						WorkingDir: workingDir.Peek(), User: user.Peek(), StopGrace: stopGrace.Peek(),
						NetworkMode: networkMode.Peek(), Privileged: privileged.Peek(), ReadOnly: readOnly.Peek(),
						Init: initProc.Peek(), StdinOpen: stdinOpen.Peek(), TTY: tty.Peek(),
					})
				})
			})
			ui.Column().Style(styles.FormGrid2).Children(func() {
				components.TextField("服务名称", "例如 web、api", name)
				components.TextField("镜像 image", "例如 nginx:1.27-alpine", image)
				components.TextField("构建目录 build", "可选，例如 ./backend 或 .", build)
				components.TextField("容器名称 container_name", "可选；留空则由 Compose 自动命名", containerName)
				components.TextField("主机名 hostname", "可选，容器内部主机名", hostname)
				components.Field("重启策略 restart", "生产服务推荐 unless-stopped 或 always", func() {
					opts := withCurrent([]string{"", "unless-stopped", "always", "no", "on-failure"}, restart.Peek())
					ui.SelectNamed(restart, opts, restartOptionName).Label("重启策略").Style(styles.Input)
				})
			})
		})

		components.Card(func() {
			components.CardHeader("进程、目录与网络模式", "命令以字符串形式写入 Compose（shell 形式执行）", nil)
			ui.Column().Style(styles.FormGrid2).Children(func() {
				components.TextField("启动命令 command", "例如 --config /app/app.yml", command)
				components.TextField("入口点 entrypoint", "例如 /app/entrypoint.sh", entrypoint)
				components.TextField("工作目录 working_dir", "例如 /app", workingDir)
				components.TextField("运行用户 user", "例如 1000:1000 或 root", user)
				components.TextField("优雅停机等待 stop_grace_period", "例如 30s", stopGrace)
				components.Field("网络模式 network_mode", "指定 network_mode 后建议不要重复配置 networks", func() {
					ui.SelectNamed(networkMode, withCurrent([]string{"", "bridge", "host", "none"}, networkMode.Peek()), networkModeName).
						Label("网络模式").Style(styles.Input)
				})
			})
		})

		components.Card(func() {
			components.CardHeader("运行开关", "关闭的可选布尔项会从 YAML 中移除以保持文件简洁", nil)
			ui.Column().Style(s.Columns(s.Repeat(3, s.Fr(1))), s.GapX(12), s.GapY(8)).Children(func() {
				components.SwitchRow("特权模式 privileged", "允许容器执行特权系统操作", privileged)
				components.SwitchRow("只读根文件系统", "read_only: true", readOnly)
				components.SwitchRow("启用 init 进程", "init: true（自动回收僵尸进程）", initProc)
				components.SwitchRow("保持标准输入 stdin_open", "交互式容器适用", stdinOpen)
				components.SwitchRow("分配伪终端 tty", "tty: true", tty)
			})
			ui.Row().Style(styles.Row, s.Justify(s.End)).Children(func() {
				components.PrimaryBtn("应用全部基础修改", func() {
					st.SaveBasicDraft(svc.Name, model.BasicDraft{
						NewName: name.Peek(), Image: image.Peek(), Build: build.Peek(),
						ContainerName: containerName.Peek(), Hostname: hostname.Peek(),
						Restart: restart.Peek(), Command: command.Peek(), Entrypoint: entrypoint.Peek(),
						WorkingDir: workingDir.Peek(), User: user.Peek(), StopGrace: stopGrace.Peek(),
						NetworkMode: networkMode.Peek(), Privileged: privileged.Peek(), ReadOnly: readOnly.Peek(),
						Init: initProc.Peek(), StdinOpen: stdinOpen.Peek(), TTY: tty.Peek(),
					})
				})
			})
		})
	})
}

func portsNetworksPanel(st *State, proj model.Project, svc model.Service) {
	netNames := []string{"default"}
	for _, n := range proj.Networks {
		netNames = append(netNames, n.Name)
	}
	ui.Column().Style(styles.Stack, s.Gap(16)).Children(func() {
		components.StringListEditor(components.ListEditorProps{
			Title: "端口映射 ports", Hint: "支持 host:container、绑定地址 IP:host:container 以及 UDP 后缀 /udp",
			Placeholder: "例如 8080:80 或 127.0.0.1:5432:5432", Initial: svc.Ports,
			QuickExamples: []string{"8080:80", "443:443", "5432:5432", "6379:6379", "127.0.0.1:8080:80"},
			OnSave:        func(items []string) error { return st.SaveStringList(svc.Name, "ports", items) },
		})
		components.StringListEditor(components.ListEditorProps{
			Title: "所属网络 networks", Hint: "仅可选择已在顶层声明的网络或隐式 default 网络；可在「网络与变量」页新增网络",
			Initial: svc.Networks, Options: netNames,
			OnSave: func(items []string) error { return st.SaveStringList(svc.Name, "networks", items) },
		})
		components.StringListEditor(components.ListEditorProps{
			Title: "仅暴露端口 expose", Hint: "只在 Compose 内部网络可达、不映射到宿主机的容器端口",
			Placeholder: "例如 9090", Initial: svc.Expose, QuickExamples: []string{"9000", "9090", "6379"},
			OnSave: func(items []string) error { return st.SaveStringList(svc.Name, "expose", items) },
		})
	})
}

func environmentPanel(st *State, svc model.Service) {
	ui.Column().Style(styles.Stack, s.Gap(16)).Children(func() {
		components.KVEditor(components.KVEditorProps{
			Title: "环境变量 environment", Hint: "支持 ${VAR:-默认值} 插值；勾选「仅键名」表示从宿主机环境继承该变量",
			KeyPlaceholder: "变量名，例如 APP_ENV", ValPlaceholder: "变量值或 ${VAR:-default}", ShowInherit: true,
			Initial: svc.Environment,
			OnSave:  func(items []model.KV) error { return st.SaveKV(svc.Name, "environment", items) },
		})
		components.CardTight(func() {
			ui.Row().Style(styles.PanelRow).Children(func() {
				ui.Column().Style(s.Gap(3)).Children(func() {
					ui.Text("需要集中管理 ${VAR} 变量？").Style(styles.CardTitle)
					ui.Text("前往「网络与变量」维护同目录 .env 文件，并可实时预览变量插值后的配置。").Style(styles.Subtitle)
				})
				components.SecondaryIcon(components.ArrowRight, "管理 .env 变量", func() { st.Router.Push("/resources") })
			})
		})
	})
}

func storageDepsPanel(st *State, proj model.Project, svc model.Service) {
	others := []string{}
	for _, other := range proj.Services {
		if other.Name != svc.Name {
			others = append(others, other.Name)
		}
	}
	ui.Column().Style(styles.Stack, s.Gap(16)).Children(func() {
		components.StringListEditor(components.ListEditorProps{
			Title: "数据卷与目录挂载 volumes", Hint: "命名卷需在顶层 volumes 声明；相对路径绑定挂载请以 ./ 开头",
			Placeholder: "例如 ./data:/app/data 或 pgdata:/var/lib/postgresql/data", Initial: svc.Volumes,
			QuickExamples: []string{"./data:/app/data", "logs:/var/log/app", "pgdata:/var/lib/postgresql/data"},
			OnSave:        func(items []string) error { return st.SaveStringList(svc.Name, "volumes", items) },
		})
		components.StringListEditor(components.ListEditorProps{
			Title: "启动依赖 depends_on", Hint: "被依赖的服务会先启动；避免配置循环依赖（静态检查会自动提示）",
			Initial: svc.DependsOn, Options: others,
			OnSave: func(items []string) error { return st.SaveStringList(svc.Name, "depends_on", items) },
		})
		components.StringListEditor(components.ListEditorProps{
			Title: "额外 Hosts 映射 extra_hosts", Hint: "格式为 域名:IP，常用于容器内访问宿主机服务",
			Placeholder: "例如 host.docker.internal:host-gateway", Initial: svc.ExtraHosts,
			QuickExamples: []string{"host.docker.internal:host-gateway"},
			OnSave:        func(items []string) error { return st.SaveStringList(svc.Name, "extra_hosts", items) },
		})
	})
}

func restartOptionName(v string) string {
	switch v {
	case "":
		return "不指定（使用引擎默认）"
	case "unless-stopped":
		return "unless-stopped · 除非手动停止（推荐）"
	case "always":
		return "always · 总是重启"
	case "no":
		return "no · 不自动重启"
	case "on-failure":
		return "on-failure · 异常退出时重启"
	default:
		return v
	}
}

func networkModeName(v string) string {
	switch v {
	case "":
		return "默认（bridge 网络）"
	case "bridge":
		return "bridge · 桥接网络"
	case "host":
		return "host · 直接使用宿主机网络"
	case "none":
		return "none · 无网络"
	default:
		return v
	}
}
