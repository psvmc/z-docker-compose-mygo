package pages

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"compose-studio/ui/components"
	"compose-studio/ui/styles"
)

// RootView 构建应用主窗口界面；视图只运行一次，后续由信号驱动局部刷新。
func RootView(st *State, appTitle string, win *mygo.Window) {
	st.initDerived()
	c := ui.Current()
	c.SetThemes(styles.LightTheme(), styles.DarkTheme())
	ui.Shortcut(ui.Cmd, ui.KeyS, st.Save)
	ui.Shortcut(ui.Cmd, ui.KeyZ, st.Undo)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyZ, st.Redo)
	st.Init(c, win)

	ui.Row().Style(styles.Root).
		OnFileDragOver(func(over bool) { st.DropHover.Set(over) }).
		OnFileDrop(func(files []string) { st.HandleDroppedFiles(files) }).Children(func() {
		sidebar(st, appTitle)
		ui.Column().Style(styles.Main).Children(func() {
			topBar(st)
			ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
				st.Router.View(func(r *ui.Route) {
					r.Page().Style(s.Width(s.Fill), s.Height(s.Fill))
					switch {
					case r.Match("/overview"):
						r.Title("项目概览")
						OverviewPage(st)
					case r.Match("/services"):
						r.Title("服务编排")
						ServicesPage(st)
					case r.Match("/topology"):
						r.Title("依赖拓扑")
						TopologyPage(st)
					case r.Match("/resources"):
						r.Title("网络与变量")
						ResourcesPage(st)
					case r.Match("/anchors"):
						r.Title("YAML 锚点")
						AnchorsPage(st)
					case r.Match("/yaml"):
						r.Title("YAML 源码")
						YAMLEditorPage(st)
					case r.Match("/validate"):
						r.Title("诊断与部署")
						ValidatePage(st)
					case r.Match("/templates"):
						r.Title("模板中心")
						TemplatesPage(st)
					case r.Match("/history"):
						r.Title("版本快照")
						HistoryPage(st)
					case r.Match("/settings"):
						r.Title("设置与关于")
						SettingsPage(st, appTitle)
					default:
						r.Title("页面未找到")
						PageScroll(func() {
							ui.Column().Style(styles.Page).Children(func() {
								components.EmptyState(components.Info, "未找到该页面", "请通过左侧导航选择工作区。", func() {
									components.PrimaryBtn("返回项目概览", func() { st.Router.Replace("/overview") })
								})
							})
						})
					}
				})
			})
			statusBar(st, appTitle)
		})
	})

	globalDialogs(st)
}

// PageScroll 是各页面统一的滚动容器与居中限宽容器。
func PageScroll(content func()) ui.Element {
	return ui.ScrollView().Style(styles.ToolScroll).Children(func() {
		ui.Column().Style(styles.PageCenter).Children(content)
	})
}

func sidebar(st *State, appTitle string) {
	selected := ui.NewSignal(ui.Untrack(st.Router.Path))
	ui.Watch(st.Router.Path, func(p, _ string) { selected.Set(p) })
	ui.Watch(selected.Get, func(p, _ string) {
		if p != "" && p != ui.Untrack(st.Router.Path) {
			st.Router.Push(p)
		}
	})

	ui.Column().Style(styles.Sidebar).Children(func() {
		ui.Row().Style(styles.BrandRow).Children(func() {
			ui.Image(components.LogoBadge).Style(s.Width(38), s.Height(38))
			ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
				ui.Text("ZCompose").Style(styles.BrandTitle)
				ui.Text("Docker Compose 可视化编排").Style(styles.BrandSub)
			})
		})

		ui.Text("编排设计").Style(styles.NavCaption)
		navItem(st, selected, "/overview", "项目概览", components.Dashboard)
		navItem(st, selected, "/services", "服务编排", components.Boxes)
		navItem(st, selected, "/topology", "依赖拓扑", components.Topology)

		ui.Text("配置与运行").Style(styles.NavCaption)
		navItem(st, selected, "/resources", "网络与变量", components.Network)
		navItem(st, selected, "/anchors", "YAML 锚点", components.Code)
		navItem(st, selected, "/yaml", "YAML 源码", components.FileCode)
		validateNavItem(st, selected)

		ui.Text("资产与系统").Style(styles.NavCaption)
		navItem(st, selected, "/templates", "模板中心", components.Grid)
		navItem(st, selected, "/history", "版本快照", components.History)
		navItem(st, selected, "/settings", "设置与关于", components.Settings)

		ui.Box().Style(styles.SidebarSpace)
		ui.Column().Style(styles.SidebarCard).Children(func() {
			ui.Row().Style(styles.RowNoWrap).Children(func() {
				ui.Box().Style(s.Width(7), s.Height(7), s.Radius(999), s.Dynamic(func() s.Attr {
					if st.DockerEnv.Get().DaemonOK {
						return s.Background(s.Hex("#10B981"))
					}
					return s.Background(s.Hex("#F59E0B"))
				}))
				ui.Text(func() string {
					if st.DockerEnv.Get().DaemonOK {
						return "Docker 引擎已连接"
					}
					return "Docker 未连接（离线可编辑）"
				}).Style(styles.BrandSub)
			})
			ui.Text(appTitle).Style(styles.Caption)
		})
	})
}

func navItem(st *State, selected *ui.Signal[string], path, label string, iconSVG *ui.SVG) {
	ui.Button("").Label(label).Style(styles.NavBase,
		s.When(func() bool { return selected.Get() == path }, styles.NavActive)).
		OnClick(func() { selected.Set(path) }).Children(func() {
		ui.Icon(iconSVG).Style(styles.NavIcon)
		ui.Text(label).Style(styles.NavLabel)
	})
}

func validateNavItem(st *State, selected *ui.Signal[string]) {
	path := "/validate"
	ui.Button("").Label("诊断与部署").Style(styles.NavBase,
		s.When(func() bool { return selected.Get() == path }, styles.NavActive)).
		OnClick(func() { selected.Set(path) }).Children(func() {
		ui.Icon(components.Shield).Style(styles.NavIcon)
		ui.Text("诊断与部署").Style(styles.NavLabel)
		ui.Show(func() bool { return st.ErrorCount.Get() > 0 }, func() {
			ui.Textf("%d", st.ErrorCount).Style(s.FontSize(10), s.FontWeight(s.Bold), s.NoShrink(true),
				s.TextColor(s.Palette.Danger))
		})
	})
}

func topBar(st *State) {
	onOverview := func() bool { return st.Router.Path() == "/overview" }
	ui.Row().Style(styles.TopBar, s.Justify(s.SpaceBetween)).Children(func() {
		ui.Column().Style(s.Gap(1), s.MinWidth(125), s.Grow(1), s.MaxWidth(420)).Children(func() {
			ui.Text(st.FileTitle).Style(styles.TopTitle, styles.CompactText).TruncateMiddle().TooltipTruncated()
			ui.Row().Style(styles.RowNoWrap, s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.Text(st.Router.Title).Style(styles.TopPath)
				components.StatusPillFunc(func() string {
					if st.Dirty.Get() {
						return "未保存"
					}
					return "已同步"
				}, func() string {
					if st.Dirty.Get() {
						return "warn"
					}
					return "ok"
				}).Style(s.NoShrink(true))
			})
		})

		ui.Row().Style(styles.RowNoWrap, s.Gap(6), s.NoShrink(true)).Children(func() {
			ui.Button("").Label("撤销").Tooltip("撤销上一步修改 (Ctrl+Z)").Style(styles.BtnToolIcon).
				OnClick(st.Undo).Disabled(func() bool { return !st.CanUndo.Get() }).Children(func() {
				ui.Icon(components.Undo).Style(s.Width(17), s.Height(17))
			})
			ui.Button("").Label("重做").Tooltip("重做已撤销修改 (Ctrl+Shift+Z)").Style(styles.BtnToolIcon).
				OnClick(st.Redo).Disabled(func() bool { return !st.CanRedo.Get() }).Children(func() {
				ui.Icon(components.Redo).Style(s.Width(17), s.Height(17))
			})
			ui.Button("").Label("刷新").Tooltip("重新加载本地 Compose 文件和 .env").Style(styles.BtnToolIcon).
				OnClick(st.ReloadFile).Disabled(func() bool { return st.FilePath.Get() == "" || st.ReloadingFile.Get() }).Children(func() {
				ui.Icon(components.Refresh).Style(s.Width(17), s.Height(17))
			})
			ui.Show(onOverview, func() {
				components.GhostBtn("新建", st.NewBlankProject).Label("新建空白项目").Tooltip("新建空白项目")
				components.GhostBtn("模板", func() { st.Router.Push("/templates") }).Label("浏览模板库").Tooltip("浏览模板库")
			})
			components.SecondaryIcon(components.Folder, "打开文件", st.OpenDialog)
			ui.Show(onOverview, func() {
				recentOpenButton(st)
				components.SecondaryBtn("另存为", st.SaveAs)
			})
			components.SecondaryIcon(components.Save, "保存", st.Save)
			components.PrimaryIcon(components.Play, "启动", func() { st.RunDockerAsync("up", "启动服务 (up -d)") }).
				Disabled(st.DockerRunning)
		})
	})
}

func statusBar(st *State, appTitle string) {
	ui.Row().Style(s.Width(s.Fill), s.Height(36), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Justify(s.SpaceBetween), s.Padding(0, 18), s.Gap(12), s.NoShrink(true),
		s.Background(s.LightDark(s.Hex("#F9FCFB"), s.Hex("#101B1D"))),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
		ui.Row().Style(styles.RowNoWrap, s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Box().Style(s.Width(6), s.Height(6), s.NoShrink(true), s.Radius(999), s.Dynamic(func() s.Attr {
				switch st.Tone.Get() {
				case "error":
					return s.Background(s.Palette.Danger)
				case "warning":
					return s.Background(s.Palette.Warning)
				default:
					return s.Background(s.Palette.Success)
				}
			}))
			ui.Text(func() string {
				if m := st.Message.Get(); m != "" {
					return m
				}
				return "就绪 · 图形编辑会实时汇总为 YAML，保存后写入磁盘并自动备份"
			}).Style(styles.Caption, styles.CompactText).Role(ui.RoleStatus).TooltipTruncated()
		})
		ui.Row().Style(styles.RowNoWrap, s.NoShrink(true)).Children(func() {
			ui.Text(func() string {
				return "服务 " + itoa(st.ServiceCount.Get()) + "  ·  错误 " + itoa(st.ErrorCount.Get()) +
					"  ·  警告 " + itoa(st.WarnCount.Get()) + "  ·  " + appTitle
			}).Style(styles.Caption, s.NoWrap(true))
		})
	})
}
