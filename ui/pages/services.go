package pages

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"compose-studio/model"
	"compose-studio/service"
	"compose-studio/ui/components"
	"compose-studio/ui/styles"
)

// ServicesPage 是服务编排工作台：左侧服务检索列表 + 右侧分组图形化编辑器。
func ServicesPage(st *State) {
	filtered := ui.NewMemoFunc(func() []model.Service {
		q := strings.ToLower(strings.TrimSpace(st.ServiceSearch.Get()))
		out := []model.Service{}
		for _, svc := range st.Project.Get().Services {
			if q == "" || strings.Contains(strings.ToLower(svc.Name), q) ||
				strings.Contains(strings.ToLower(svc.Image), q) || strings.Contains(strings.Join(svc.Ports, " "), q) {
				out = append(out, svc)
			}
		}
		return out
	}, nil)

	PageScroll(func() {
		ui.Column().Style(styles.Page).Children(func() {
			components.SectionHeader("服务编排", "通过表单维护镜像、端口、环境变量、挂载、依赖与健康检查，修改自动汇总为合规 YAML。", func() {
				components.PrimaryIcon(components.Plus, "新建服务", func() {
					st.NewSvcName.Set("")
					st.NewSvcImage.Set("nginx:1.27-alpine")
					st.NewServiceOpen.Set(true)
				})
			})

			ui.Row().Style(styles.ToolbarCard).Children(func() {
				ui.Row().Style(s.Grow(1), s.MinWidth(260), s.Align(s.Center)).Children(func() {
					ui.TextInput(st.ServiceSearch).Search().Placeholder("搜索服务名称、镜像或端口…").Label("搜索服务").
						Style(styles.Input, s.MaxWidth(420))
				})
				ui.Row().Style(styles.RowNoWrap).Children(func() {
					ui.Text(func() string {
						return "显示 " + itoa(len(filtered.Get())) + " / " + itoa(st.ServiceCount.Get()) + " 个服务"
					}).Style(styles.Caption)
					components.SecondaryBtn("依赖拓扑", func() { st.Router.Push("/topology") })
				})
			})

			ui.Column().Style(styles.WorkspaceSplit).Children(func() {
				components.ListCard(func() {
					ui.Row().Style(styles.Row, s.Padding(8, 6)).Children(func() {
						ui.Icon(components.Boxes).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.TextMuted))
						ui.Text("服务列表").Style(styles.Subtitle, s.FontWeight(s.Semibold))
					})
					components.Divider()
					ui.Show(func() bool { return len(filtered.Get()) == 0 }, func() {
						ui.Column().Style(s.Padding(14, 6)).Children(func() {
							ui.Text("没有匹配的服务").Style(styles.Subtitle)
							components.GhostBtn("清空搜索条件", func() { st.ServiceSearch.Set("") })
						})
					})
					ui.Column().Style(styles.ServiceListGroup).Children(func() {
						ui.For(filtered, func(s model.Service) string { return s.Name }, func(svc model.Service) {
							serviceListItem(st, svc)
						})
					})
				})

				ui.Column().Style(s.Gap(14), s.MinWidth(0)).Children(func() {
					ui.Dynamic(func() {
						st.FormVersion.Get()
						p := service.ParseCompose(st.DocYAML.Peek())
						if len(p.Services) == 0 {
							components.EmptyState(components.Boxes, "当前编排还没有服务", "新建一个服务或前往模板中心选择成熟架构。", func() {
								components.PrimaryIcon(components.Plus, "立即新建服务", func() { st.NewServiceOpen.Set(true) })
							})
							return
						}
						svc, ok := service.FindService(p, st.SelectedService.Peek())
						if !ok {
							svc = p.Services[0]
						}
						renderServiceDetail(st, p, svc)
					})
				})
			})
		})
	})
}

func serviceListItem(st *State, svc model.Service) {
	ui.Column().Style(styles.CardTight, styles.CardHover, s.Radius(10), s.Cursor(s.CursorPointer),
		s.When(func() bool { return st.SelectedService.Get() == svc.Name }, styles.SelectedCard)).
		OnClick(func() { st.SelectService(svc.Name) }).Children(func() {
		ui.Row().Style(styles.RowNoWrap, s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text(svc.Name).Style(styles.Body, s.FontWeight(s.Semibold), s.NoWrap(true))
			ui.Icon(components.ChevronRight).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
		})
		ui.Text(imageOrBuild(svc)).Style(styles.Caption, s.SingleLine(true))
		if len(svc.Ports) > 0 {
			ui.Row().Style(styles.Row, s.Gap(4)).Children(func() {
				for i, p := range svc.Ports {
					if i >= 2 {
						break
					}
					ui.Text(p).Style(styles.PortChip)
				}
			})
		}
	})
}

func renderServiceDetail(st *State, proj model.Project, svc model.Service) {
	tab := ui.NewSignal(0)
	components.CardTight(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.Wrap(true)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(12), s.Wrap(true)).Children(func() {
				components.IconTile(components.Boxes, "accent")
				ui.Column().Style(s.Gap(3)).Children(func() {
					ui.Row().Style(styles.RowNoWrap).Children(func() {
						ui.Text(svc.Name).Style(styles.PageTitle).Style(s.FontSize(19))
						components.StatusPill(restartLabel(svc.Restart), "accent")
					})
					ui.Text(imageOrBuild(svc)).Style(styles.Subtitle)
				})
			})
			ui.Row().Style(styles.Row, s.Gap(6)).Children(func() {
				components.SecondaryIcon(components.Copy, "复制", func() { st.OpenDuplicateDialog(svc.Name) })
				components.SecondaryIcon(components.FileCode, "YAML", func() {
					st.SyncYAMLDraft()
					st.Router.Push("/yaml")
				})
				components.DangerBtn("删除服务", func() { st.RequestDeleteService(svc.Name) })
			})
		})
	})

	ui.Segmented(tab, "基础配置", "端口与网络", "环境变量", "存储与依赖", "健康与资源", "标签与高级").Label("服务配置分类")
	ui.TabPanels(tab,
		func() { basicServicePanel(st, svc) },
		func() { portsNetworksPanel(st, proj, svc) },
		func() { environmentPanel(st, svc) },
		func() { storageDepsPanel(st, proj, svc) },
		func() { healthResourcesPanel(st, svc) },
		func() { labelsAdvancedPanel(st, svc) },
	)
}

func restartLabel(r string) string {
	if r == "" {
		return "默认重启策略"
	}
	return r
}

func withCurrent(opts []string, cur string) []string {
	if cur == "" {
		return opts
	}
	for _, o := range opts {
		if o == cur {
			return opts
		}
	}
	return append([]string{cur}, opts...)
}
