package pages

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"compose-studio/model"
	"compose-studio/ui/components"
	"compose-studio/ui/styles"
)

// OverviewPage 是项目概览工作台：指标卡、最近项目、健康度与服务速览。
func OverviewPage(st *State) {
	PageScroll(func() {
		ui.Column().Style(styles.Page).Children(func() {
			heroCard(st)
			ui.Column().Style(styles.StatGrid4).Children(func() {
				components.StatCard(components.Boxes, "服务总数", st.ServiceCount, "Compose services 中的服务数量", "accent")
				components.StatCard(components.Globe, "端口映射", st.PortCount, "已声明的宿主机与容器端口映射", "blue")
				components.StatCard(components.Database, "存储挂载", st.VolumeCount, "服务级 volumes 挂载条目", "ok")
				components.StatCard(components.Topology, "依赖连线", st.DepCount, "服务间 depends_on 关系总数", "warn")
			})

			ui.Row().Style(s.Width(s.Fill), s.Align(s.Stretch), s.Direction(s.Horizontal), s.Gap(18), s.Wrap(true)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(420), s.Gap(18)).Children(func() {
					servicesPreviewCard(st)
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(360), s.Gap(18)).Children(func() {
					healthSummaryCard(st)
				})
			})
		})
	})
}

func heroCard(st *State) {
	ui.Column().Style(styles.HeroCard).Children(func() {
		ui.Row().Style(styles.PanelRow, s.Wrap(false), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Gap(6), s.Grow(1)).Children(func() {
				ui.Row().Style(styles.RowNoWrap).Children(func() {
					components.StatusPill("可视化编排", "accent")
					ui.Show(st.Dirty, func() {
						components.StatusPill("有未落盘修改", "warn")
					})
				})
				ui.Text(func() string { return st.ProjectName.Get() }).Style(s.FontSize(26), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
				ui.Text(func() string {
					if p := st.FilePath.Get(); p != "" {
						return "文件位置：" + p
					}
					return "当前为未落盘草稿 · 支持打开本地 docker-compose.yml、直接拖入文件或使用模板新建"
				}).Style(styles.Subtitle)
			})
			ui.Column().Style(s.Gap(8), s.Align(s.End)).Children(func() {
				ui.Row().Style(styles.Row, s.Gap(8)).Children(func() {
					components.SecondaryIcon(components.Folder, "打开文件", st.OpenDialog)
					recentOpenButton(st)
					components.SecondaryBtn("另存为", st.SaveAs)
					components.PrimaryIcon(components.Save, "保存配置", st.Save)
				})
				ui.Row().Style(styles.Row, s.Gap(8)).Children(func() {
					components.GhostBtn("新建空白项目", st.NewBlankProject)
					components.GhostBtn("浏览模板库", func() { st.Router.Push("/templates") })
				})
			})
		})
	})
}

func healthSummaryCard(st *State) {
	components.Card(func() {
		components.CardHeader("配置健康度", "纯 Go 静态规则实时检查，无需启动 Docker", func() {
			components.GhostBtn("查看全部", func() { st.Router.Push("/validate") })
		})
		ui.Row().Style(styles.RowNoWrap, s.Gap(10)).Children(func() {
			components.StatusPillFunc(func() string { return itoa(st.ErrorCount.Get()) + " 个错误" }, func() string {
				if st.ErrorCount.Get() > 0 {
					return "error"
				}
				return "ok"
			})
			components.StatusPillFunc(func() string { return itoa(st.WarnCount.Get()) + " 个警告" }, func() string {
				if st.WarnCount.Get() > 0 {
					return "warn"
				}
				return "ok"
			})
		})
		ui.For(func() []model.Diagnostic { return topDiagnostics(st.Diagnostics.Get(), 3) }, func(d model.Diagnostic) string {
			return d.Service + d.Field + d.Title
		}, func(d model.Diagnostic) {
			tone := "info"
			if d.Severity == "error" {
				tone = "error"
			} else if d.Severity == "warning" {
				tone = "warn"
			}
			ui.Row().Style(styles.RowNoWrap, s.Align(s.Start), s.Gap(9)).Children(func() {
				components.StatusPill(levelLabel(d.Severity), tone)
				ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
					ui.Text(d.Title).Style(styles.Body, s.FontWeight(s.Medium))
					ui.Text(d.Detail).Style(styles.Caption)
				})
			})
		})
		components.SecondaryIcon(components.Shield, "前往诊断与 Docker 校验", func() { st.Router.Push("/validate") })
	})
}

func servicesPreviewCard(st *State) {
	components.Card(func() {
		components.CardHeader("服务速览", "点击任意卡片直接编辑对应服务的详细参数", func() {
			components.GhostBtn("管理服务", func() { st.Router.Push("/services") })
		})
		ui.Column().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(10), s.Width(s.Fill)).Children(func() {
			ui.For(func() []model.Service { return st.Project.Get().Services }, func(s model.Service) string { return s.Name }, func(svc model.Service) {
				ui.Column().Style(styles.CardTight, styles.CardHover, s.Cursor(s.CursorPointer)).OnClick(func() {
					st.GoService(svc.Name)
				}).Children(func() {
					ui.Row().Style(styles.RowNoWrap, s.Justify(s.SpaceBetween)).Children(func() {
						ui.Text(svc.Name).Style(styles.CardTitle)
						ui.Icon(components.ArrowRight).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
					})
					ui.Text(imageOrBuild(svc)).Style(styles.Caption, s.SingleLine(true))
					ui.Row().Style(styles.Row, s.Gap(5)).Children(func() {
						if len(svc.Ports) == 0 {
							ui.Text("未映射外部端口").Style(styles.Caption)
						}
						for i, p := range svc.Ports {
							if i >= 3 {
								break
							}
							ui.Text(p).Style(styles.PortChip)
						}
					})
				})
			})
		})
	})
}

func topDiagnostics(list []model.Diagnostic, n int) []model.Diagnostic {
	ordered := make([]model.Diagnostic, 0, len(list))
	for _, sev := range []string{"error", "warning", "info"} {
		for _, d := range list {
			if d.Severity == sev {
				ordered = append(ordered, d)
			}
		}
	}
	if len(ordered) > n {
		return ordered[:n]
	}
	return ordered
}

func levelLabel(sev string) string {
	switch sev {
	case "error":
		return "错误"
	case "warning":
		return "警告"
	default:
		return "提示"
	}
}

func imageOrBuild(svc model.Service) string {
	if svc.Image != "" {
		return svc.Image
	}
	if svc.Build != "" {
		return "本地构建：" + svc.Build
	}
	return "未设置镜像"
}
