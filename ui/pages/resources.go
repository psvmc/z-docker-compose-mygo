package pages

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"compose-studio/model"
	"compose-studio/service"
	"compose-studio/ui/components"
	"compose-studio/ui/styles"
)

// ResourcesPage 管理顶层项目名、网络、数据卷以及同目录 .env 环境变量。
func ResourcesPage(st *State) {
	projName := ui.NewSignal(st.ProjectName.Peek())
	netName := ui.NewSignal("")
	netDriver := ui.NewSignal("bridge")
	netExternal := ui.NewSignal(false)
	netInternal := ui.NewSignal(false)
	volName := ui.NewSignal("")
	volDriver := ui.NewSignal("")
	volExternal := ui.NewSignal(false)

	PageScroll(func() {
		ui.Column().Style(styles.PageNarrow).Children(func() {
			components.SectionHeader("网络、数据卷与变量", "统一管理 Compose 顶层网络、命名卷以及 .env 文件，避免在服务间遗漏声明。")

			components.Card(func() {
				components.CardHeader("Compose 项目名称", "对应顶层 name 字段，决定容器、网络与卷名称的统一前缀", nil)
				ui.Row().Style(styles.RowNoWrap).Children(func() {
					ui.TextInput(projName).Placeholder("例如 my-ecommerce").Label("Compose 项目名称").Style(s.Grow(1))
					components.PrimaryIcon(components.Save, "更新项目名", func() {
						st.SaveProjectName(projName.Peek())
						projName.Set(st.ProjectName.Peek())
					})
				})
			})

			// 网络管理
			components.Card(func() {
				components.CardHeader("网络定义 networks", "点击「编辑」将现有网络载入下方表单；仍被服务引用的网络无法直接删除", nil)
				ui.Column().Style(s.Gap(8)).Children(func() {
					ui.Dynamic(func() {
						st.DocYAML.Get()
						p := service.ParseCompose(st.DocYAML.Peek())
						if len(p.Networks) == 0 {
							ui.Text("尚未显式声明顶层网络（服务默认使用 Compose 隐式 default 网络）。").Style(styles.Subtitle)
							return
						}
						for _, n := range p.Networks {
							n := n
							ui.Row().Style(styles.ListRow).Children(func() {
								components.IconTile(components.Network, "blue")
								ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
									ui.Row().Style(styles.RowNoWrap).Children(func() {
										ui.Text(n.Name).Style(styles.Body, s.FontWeight(s.Semibold))
										if n.Driver != "" {
											components.Chip("驱动 " + n.Driver)
										}
										if n.External {
											components.Chip("外部网络")
										}
										if n.Internal {
											components.Chip("内部隔离")
										}
									})
									ui.Text(resourceSummary(n)).Style(styles.Caption)
								})
								components.SecondaryBtn("编辑", func() {
									netName.Set(n.Name)
									d := n.Driver
									if d == "" {
										d = "bridge"
									}
									netDriver.Set(d)
									netExternal.Set(n.External)
									netInternal.Set(n.Internal)
								})
								components.DangerBtn("删除", func() { st.RemoveTopResource("networks", n.Name) })
							})
						}
					})
				})
				components.Divider()
				ui.Row().Style(styles.PanelRow).Children(func() {
					ui.Text("新增或更新网络").Style(styles.CardTitle)
					components.GhostBtn("清空表单", func() {
						netName.Set("")
						netDriver.Set("bridge")
						netExternal.Set(false)
						netInternal.Set(false)
					})
				})
				ui.Row().Style(styles.Row).Children(func() {
					ui.TextInput(netName).Placeholder("网络名称，例如 backend-net").Label("网络名称").Style(s.Width(220))
					ui.SelectNamed(netDriver, []string{"bridge", "overlay", "macvlan", "host", "none"}, func(v string) string { return "驱动：" + v }).Label("网络驱动").Style(s.Width(160))
					ui.Checkbox(netExternal, "外部已存在").Style(styles.Body)
					ui.Checkbox(netInternal, "内部隔离").Style(styles.Body)
					components.PrimaryBtn("保存网络", func() {
						st.SaveTopResource("networks", netName.Peek(), netDriver.Peek(), netExternal.Peek(), netInternal.Peek())
					})
				})
			})

			// 数据卷管理
			components.Card(func() {
				components.CardHeader("数据卷定义 volumes", "命名卷的数据生命周期独立于容器，删除顶层定义不会清除 Docker 卷内数据", nil)
				ui.Column().Style(s.Gap(8)).Children(func() {
					ui.Dynamic(func() {
						st.DocYAML.Get()
						p := service.ParseCompose(st.DocYAML.Peek())
						if len(p.Volumes) == 0 {
							ui.Text("尚未声明命名卷（绑定挂载 ./ 路径无需在此声明）。").Style(styles.Subtitle)
							return
						}
						for _, v := range p.Volumes {
							v := v
							ui.Row().Style(styles.ListRow).Children(func() {
								components.IconTile(components.Database, "accent")
								ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
									ui.Row().Style(styles.RowNoWrap).Children(func() {
										ui.Text(v.Name).Style(styles.Body, s.FontWeight(s.Semibold))
										if v.External {
											components.Chip("外部数据卷")
										}
									})
									ui.Text(resourceSummary(v)).Style(styles.Caption)
								})
								components.SecondaryBtn("编辑", func() {
									volName.Set(v.Name)
									volDriver.Set(v.Driver)
									volExternal.Set(v.External)
								})
								components.DangerBtn("删除", func() { st.RemoveTopResource("volumes", v.Name) })
							})
						}
					})
				})
				components.Divider()
				ui.Row().Style(styles.Row).Children(func() {
					ui.TextInput(volName).Placeholder("数据卷名称，例如 pgdata").Label("数据卷名称").Style(s.Width(220))
					ui.TextInput(volDriver).Placeholder("存储驱动（可选，默认 local）").Label("卷驱动").Style(s.Width(220))
					ui.Checkbox(volExternal, "外部已存在").Style(styles.Body)
					components.PrimaryBtn("保存数据卷", func() {
						st.SaveTopResource("volumes", volName.Peek(), volDriver.Peek(), false, volExternal.Peek())
					})
				})
			})

			// .env 管理
			components.Card(func() {
				components.CardHeader(".env 环境变量文件", "Docker Compose 会自动读取 Compose 文件同目录下的 .env，用于替换 ${VAR} 表达式", func() {
					components.SecondaryIcon(components.Download, "写入 .env 文件", st.SaveEnvToDisk)
				})
				ui.TextArea(st.EnvContent).Lines(6, 12).Placeholder("DB_PASSWORD=secret\nREDIS_PASSWORD=123456").Label(".env 文件内容").
					Style(styles.Input, styles.Mono, s.MinHeight(150))
				ui.Column().Style(s.Gap(8)).Children(func() {
					ui.Dynamic(func() {
						st.EnvContent.Get()
						items := service.ParseEnv(st.EnvContent.Peek())
						ui.Row().Style(styles.Row, s.Gap(6)).Children(func() {
							ui.Text("已识别变量：").Style(styles.Caption)
							if len(items) == 0 {
								ui.Text("暂无").Style(styles.Caption)
							}
							for _, kv := range items {
								ui.Text(kv.Key).Style(styles.PortChip)
							}
						})
					})
				})
			})
		})
	})
}

func resourceSummary(r model.NamedResource) string {
	if r.Summary != "" {
		return "包含字段：" + r.Summary
	}
	return "默认配置（由 Docker Compose 自动创建）"
}
