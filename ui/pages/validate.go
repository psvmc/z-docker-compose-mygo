package pages

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"compose-studio/model"
	"compose-studio/ui/components"
	"compose-studio/ui/styles"
)

// ValidatePage 汇总静态规则诊断、Docker CLI 配置校验与容器运维控制台。
func ValidatePage(st *State) {
	filter := ui.NewSignal(0)
	shownDiag := ui.NewMemoFunc(func() []model.Diagnostic {
		all := st.Diagnostics.Get()
		mode := filter.Get()
		out := make([]model.Diagnostic, 0, len(all))
		for _, d := range all {
			if mode == 1 && d.Severity != "error" {
				continue
			}
			if mode == 2 && d.Severity == "error" {
				continue
			}
			out = append(out, d)
		}
		return out
	}, nil)

	PageScroll(func() {
		ui.Column().Style(styles.Page).Children(func() {
			components.SectionHeader("诊断与部署", "先用纯 Go 规则秒级定位配置隐患，再通过官方 Docker Compose CLI 完成配置校验与容器运维。", func() {
				components.SecondaryIcon(components.Refresh, "检测 Docker 环境", st.CheckDockerAsync)
				components.PrimaryIcon(components.Shield, "Compose 配置校验", func() {
					st.RunDockerAsync("config", "官方配置校验 (config -q)")
				}).Disabled(st.DockerRunning)
			})

			ui.Column().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(14), s.Width(s.Fill)).Children(func() {
				components.StatCard(components.Alert, "静态错误", st.ErrorCount, "会导致解析或运行失败的问题", "error")
				components.StatCard(components.Info, "静态警告", st.WarnCount, "潜在冲突或不规范的配置项", "warn")
			})

			components.Card(func() {
				components.CardHeader("静态配置诊断", "修改任意图形表单或源码后实时更新，点击「定位服务」可直接跳转编辑", func() {
					seg := ui.Segmented(filter, "全部", "仅错误", "警告与提示")
					seg.Style(styles.TabTrack).Label("诊断级别筛选")
					for i := 0; i < 3; i++ {
						seg.Choice(i).Style(styles.TabItem)
					}
				})
				components.Divider()
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.For(shownDiag, func(d model.Diagnostic) string { return d.Service + "|" + d.Field + "|" + d.Title }, func(d model.Diagnostic) {
						tone := "info"
						if d.Severity == "error" {
							tone = "error"
						} else if d.Severity == "warning" {
							tone = "warn"
						}
						ui.Row().Style(styles.ListRow).Children(func() {
							components.StatusPill(levelLabel(d.Severity), tone)
							ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
								ui.Row().Style(styles.Row, s.Width(s.Fill), s.Gap(8)).Children(func() {
									ui.Text(d.Title).Style(styles.Body, s.MinWidth(0), s.FontWeight(s.Semibold))
									if d.Service != "" {
										components.Chip(d.Service)
									}
									if d.Field != "" {
										components.Chip(d.Field)
									}
								})
								ui.Text(d.Detail).Style(styles.Subtitle, s.MinWidth(0), s.BreakAll(true))
							})
							ui.Show(func() bool { return d.Service != "" }, func() {
								components.SecondaryBtn("定位服务", func() { st.GoService(d.Service) })
							})
						})
					})
				})
			})

			dockerEnvCard(st)
			dockerOpsCard(st)
		})
	})
}

func dockerEnvCard(st *State) {
	components.Card(func() {
		components.CardHeader("本机 Docker 运行环境", "自动检测 Docker CLI、守护进程连接与 Compose v2 插件", func() {
			components.SecondaryBtn("重新检测", st.CheckDockerAsync)
		})
		ui.Dynamic(func() {
			env := st.DockerEnv.Get()
			ui.Row().Style(styles.Row, s.Gap(8)).Children(func() {
				components.StatusPill(boolStatus(env.CLIAvailable, "Docker CLI 可用", "未找到 Docker CLI"), boolTone(env.CLIAvailable))
				components.StatusPill(boolStatus(env.DaemonOK, "守护进程已连接", "守护进程未连接"), boolTone(env.DaemonOK))
				if env.ServerVersion != "" {
					components.Chip("Server " + env.ServerVersion)
				}
				if env.ComposeVersion != "" {
					components.Chip("Compose " + env.ComposeVersion)
				}
			})
			ui.Text(env.Message).Style(styles.Subtitle)
		})
	})
}

func dockerOpsCard(st *State) {
	components.Card(func() {
		components.CardHeader("Docker Compose 运维操作", "操作基于当前编辑器中的 YAML 生成临时文件执行（包含未保存修改），--project-directory 指向项目目录", func() {
			ui.Show(st.DockerRunning, func() {
				ui.Row().Style(styles.RowNoWrap).Children(func() {
					ui.Spinner().Style(s.Width(15), s.Height(15))
					ui.Text(func() string { return "正在执行：" + st.DockerAction.Get() }).Style(styles.Subtitle)
				})
			})
		})
		ui.Row().Style(styles.Row, s.Gap(8)).Children(func() {
			components.PrimaryBtn("启动 (up -d)", func() { st.RunDockerAsync("up", "启动服务 (up -d)") }).Disabled(st.DockerRunning)
			components.SecondaryBtn("重启", func() { st.RunDockerAsync("restart", "重启服务 (restart)") }).Disabled(st.DockerRunning)
			components.SecondaryBtn("拉取镜像", func() { st.RunDockerAsync("pull", "拉取镜像 (pull)") }).Disabled(st.DockerRunning)
			components.SecondaryBtn("容器状态", func() { st.RunDockerAsync("ps", "查看状态 (ps)") }).Disabled(st.DockerRunning)
			components.SecondaryBtn("最近日志", func() { st.RunDockerAsync("logs", "最近日志 (logs)") }).Disabled(st.DockerRunning)
			components.SecondaryBtn("停止容器", func() { st.RunDockerAsync("stop", "停止服务 (stop)") }).Disabled(st.DockerRunning)
			components.DangerBtn("停止并清理 (down)", func() { st.RunDockerAsync("down", "停止并清理 (down)") }).Disabled(st.DockerRunning)
		})
		ui.Show(st.DockerRunning, func() {
			components.DangerBtn("终止当前任务", st.CancelDocker)
		})
		components.CardHeader("实时输出控制台", "标准输出与错误合并展示，长任务每 120ms 批量回写到界面", func() {
			components.GhostBtn("清空控制台", st.ClearDockerOutput).Disabled(st.DockerRunning)
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(340), s.MinHeight(200)).Children(func() {
			components.CodeBlock(st.DockerOutput)
		})
	})
}

func boolStatus(v bool, yes, no string) string {
	if v {
		return yes
	}
	return no
}

func boolTone(v bool) string {
	if v {
		return "ok"
	}
	return "warn"
}
