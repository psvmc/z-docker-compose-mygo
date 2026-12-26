package pages

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"compose-studio/model"
	"compose-studio/ui/components"
	"compose-studio/ui/styles"
)

// OverviewPage 是项目概览工作台：顶部项目横幅与指标卡，下方左右等高主卡片网格。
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

			ui.Column().Style(styles.OverviewMainGrid).Children(func() {
				servicesPreviewCard(st)
				healthSummaryCard(st)
			})
		})
	})
}

func heroCard(st *State) {
	ui.Column().Style(styles.HeroCard).Children(func() {
		ui.Row().Style(styles.PanelRow, s.Wrap(false), s.Align(s.Center)).Children(func() {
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
				ui.Row().Style(styles.Row, s.Gap(8), s.Wrap(false)).Children(func() {
					components.SecondaryIcon(components.Folder, "打开文件", st.OpenDialog)
					recentOpenButton(st)
					components.SecondaryBtn("另存为", st.SaveAs)
					components.PrimaryIcon(components.Save, "保存配置", st.Save)
				})
				ui.Row().Style(styles.Row, s.Gap(8), s.Wrap(false)).Children(func() {
					components.GhostBtn("新建空白项目", st.NewBlankProject)
					components.GhostBtn("浏览模板库", func() { st.Router.Push("/templates") })
				})
			})
		})
	})
}

func servicesPreviewCard(st *State) {
	ui.Column().Style(styles.OverviewCard).Children(func() {
		components.CardHeader("服务速览", "点击服务卡片直接进入对应的图形配置页", func() {
			components.SecondaryBtn("+ 新建服务", func() {
				st.NewSvcName.Set("")
				st.NewSvcImage.Set("nginx:1.27-alpine")
				st.NewServiceOpen.Set(true)
			}).Style(styles.BtnSmall)
			components.GhostBtn("全部服务 ›", func() { st.Router.Push("/services") })
		})

		ui.Show(func() bool { return len(st.Project.Get().Services) == 0 }, func() {
			components.EmptyState(components.Boxes, "当前还没有服务", "新建第一个服务，或前往模板中心选择成熟架构。", func() {
				components.PrimaryIcon(components.Plus, "新建服务", func() { st.NewServiceOpen.Set(true) })
			})
		})

		ui.Column().Style(styles.OverviewServiceGrid).Children(func() {
			ui.For(func() []model.Service { return st.Project.Get().Services }, func(s model.Service) string { return s.Name }, func(svc model.Service) {
				overviewServiceCard(st, svc)
			})
		})
	})
}

func overviewServiceCard(st *State, svc model.Service) {
	ui.Column().Style(styles.OverviewServiceItem).Label("编辑服务 " + svc.Name).
		Tooltip("点击进入 " + svc.Name + " 服务配置").OnClick(func() { st.GoService(svc.Name) }).Children(func() {
		ui.Row().Style(styles.RowNoWrap, s.Justify(s.SpaceBetween)).Children(func() {
			ui.Row().Style(styles.RowNoWrap, s.Gap(8)).Children(func() {
				ui.Icon(components.Boxes).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Accent))
				ui.Text(svc.Name).Style(styles.CardTitle, s.NoWrap(true))
			})
			ui.Box().Style(s.Width(7), s.Height(7), s.Radius(999), s.Dynamic(func() s.Attr {
				if svc.Healthcheck.Defined {
					return s.Background(s.Palette.Success)
				}
				return s.Background(s.Palette.BorderStrong)
			})).Tooltip(healthDotTip(svc))
		})
		ui.Text(imageOrBuild(svc)).Style(styles.Caption, s.SingleLine(true))
		ui.Row().Style(styles.Row, s.Gap(4)).Children(func() {
			if len(svc.Ports) == 0 {
				components.Chip("内部服务")
			}
			for i, p := range svc.Ports {
				if i >= 2 {
					break
				}
				ui.Text(p).Style(styles.PortChip)
			}
			ui.Show(func() bool { return len(svc.Ports) > 2 }, func() {
				components.Chip("+" + itoa(len(svc.Ports)-2))
			})
		})
		ui.Box().Style(s.Grow(1))
		components.Divider()
		ui.Row().Style(styles.RowNoWrap, s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text(func() string { return "重启：" + restartLabel(svc.Restart) }).Style(styles.Caption)
			ui.Text(func() string {
				if len(svc.DependsOn) == 0 {
					return "无前置依赖 ›"
				}
				return "依赖 " + itoa(len(svc.DependsOn)) + " 项 ›"
			}).Style(styles.Caption)
		})
	})
}

func healthSummaryCard(st *State) {
	ui.Column().Style(styles.OverviewCard).Children(func() {
		components.CardHeader("配置健康度", "实时静态规则检查，无需启动 Docker", func() {
			components.GhostBtn("诊断详情 ›", func() { st.Router.Push("/validate") })
		})

		// 健康状态横幅
		ui.Column().Style(styles.SoftStrip).Children(func() {
			ui.Row().Style(s.Justify(s.SpaceBetween)).Children(func() {
				ui.Column().Style(s.Gap(3)).Children(func() {
					ui.Text(func() string {
						if st.ErrorCount.Get() > 0 {
							return "发现 " + itoa(st.ErrorCount.Get()) + " 个配置错误"
						}
						if st.WarnCount.Get() > 0 {
							return "配置可用，有 " + itoa(st.WarnCount.Get()) + " 项建议"
						}
						return "配置状态良好"
					}).Style(styles.CardTitle, s.FontSize(15))
					ui.Text(func() string {
						if st.ErrorCount.Get() > 0 {
							return "建议先修复阻断性错误再执行部署"
						}
						return "端口、依赖、网络与挂载规则检查通过"
					}).Style(styles.Caption)
				})
				ui.Row().Style(styles.RowNoWrap, s.Gap(6)).Children(func() {
					components.StatusPillFunc(func() string { return itoa(st.ErrorCount.Get()) + " 错误" }, func() string {
						if st.ErrorCount.Get() > 0 {
							return "error"
						}
						return "ok"
					})
					components.StatusPillFunc(func() string { return itoa(st.WarnCount.Get()) + " 警告" }, func() string {
						if st.WarnCount.Get() > 0 {
							return "warn"
						}
						return "ok"
					})
				})
			})
		})

		// 配置完备度三项小指标
		ui.Column().Style(styles.MiniStatGrid).Children(func() {
			miniMetric("已配健康检查", func() string {
				return fractionCount(st.Project.Get(), func(s model.Service) bool { return s.Healthcheck.Defined })
			})
			miniMetric("含持久挂载", func() string {
				return fractionCount(st.Project.Get(), func(s model.Service) bool { return len(s.Volumes) > 0 })
			})
			miniMetric("重启策略配置", func() string {
				return fractionCount(st.Project.Get(), func(s model.Service) bool { return s.Restart != "" })
			})
		})

		components.Divider()
		ui.Text("检查摘要").Style(styles.Caption, s.FontWeight(s.Semibold))
		ui.Column().Style(s.Gap(8)).Children(func() {
			ui.For(func() []model.Diagnostic { return topDiagnostics(st.Diagnostics.Get(), 3) }, func(d model.Diagnostic) string {
				return d.Service + d.Field + d.Title
			}, func(d model.Diagnostic) {
				tone := "info"
				if d.Severity == "error" {
					tone = "error"
				} else if d.Severity == "warning" {
					tone = "warn"
				}
				ui.Row().Style(styles.RowNoWrap, s.Align(s.Start), s.Gap(8)).Children(func() {
					components.StatusPill(levelLabel(d.Severity), tone)
					ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Text(d.Title).Style(styles.Body, s.FontWeight(s.Medium), s.NoWrap(true))
						ui.Text(d.Detail).Style(styles.Caption, s.MaxLines(2))
					})
				})
			})
		})

		ui.Box().Style(s.Grow(1))
		components.Divider()
		ui.Row().Style(styles.Row, s.Justify(s.SpaceBetween)).Children(func() {
			components.SecondaryIcon(components.Shield, "运行 Compose 校验", func() {
				st.RunDockerAsync("config", "官方配置校验 (config -q)")
			}).Disabled(st.DockerRunning)
			components.GhostBtn("诊断与部署 ›", func() { st.Router.Push("/validate") })
		})
	})
}

func miniMetric(label string, value func() string) {
	ui.Column().Style(styles.MiniStatBox).Children(func() {
		ui.Text(value).Style(styles.Body, s.FontWeight(s.Bold))
		ui.Text(label).Style(styles.Caption)
	})
}

func fractionCount(p model.Project, pred func(model.Service) bool) string {
	n := 0
	for _, s := range p.Services {
		if pred(s) {
			n++
		}
	}
	return itoa(n) + " / " + itoa(len(p.Services))
}

func healthDotTip(svc model.Service) string {
	if svc.Healthcheck.Defined {
		return "已配置健康检查"
	}
	return "未配置健康检查"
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
		return "通过"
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
