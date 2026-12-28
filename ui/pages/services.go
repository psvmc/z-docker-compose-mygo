package pages

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"compose-studio/model"
	"compose-studio/service"
	"compose-studio/ui/components"
	"compose-studio/ui/styles"
)

// ServicesPage 是服务编排工作台：左右两栏各自内部滚动，不使用页面整体滚动。
func ServicesPage(st *State) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Direction(s.Vertical), s.Gap(14),
		s.Padding(18, styles.PageSidePadding, 0, styles.PageSidePadding)).Children(func() {
		components.SectionHeader("服务编排", "通过表单维护镜像、端口、环境变量、挂载、依赖与健康检查，修改自动汇总为合规 YAML。", func() {
			components.SecondaryIcon(components.Topology, "依赖拓扑", func() { st.Router.Push("/topology") })
			components.PrimaryIcon(components.Plus, "新建服务", func() {
				st.NewSvcName.Set("")
				st.NewSvcImage.Set("nginx:1.27-alpine")
				st.NewServiceOpen.Set(true)
			})
		})

		ui.Row().Style(styles.ServicesWorkspace).Children(func() {
			// 左侧：固定宽度、独立滚动的服务列表
			ui.Column().Style(styles.ServiceListPane).Children(func() {
				ui.Row().Style(styles.ServiceListHeader).Children(func() {
					ui.Row().Style(styles.RowNoWrap).Children(func() {
						ui.Icon(components.Boxes).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.TextMuted))
						ui.Text("服务列表").Style(styles.Subtitle, s.FontWeight(s.Semibold))
					})
					components.ChipFunc(func() string { return itoa(st.ServiceCount.Get()) + " 项" })
				})
				components.Divider()
				ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
					ui.Column().Style(styles.ServiceListGroup).Children(func() {
						ui.For(func() []model.Service { return st.Project.Get().Services }, func(s model.Service) string { return s.Name }, func(svc model.Service) {
							serviceListItem(st, svc)
						})
					})
				})
			})

			// 右侧：独立滚动的服务配置详情
			ui.ScrollView().Style(styles.ServiceDetailScroll).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(0, 2, 24, 2)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.MaxWidth(1120), s.Gap(14)).Children(func() {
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
	})
}

func serviceListItem(st *State, svc model.Service) {
	ui.Column().Style(styles.CardTight, styles.CardHover, s.Radius(10), s.Cursor(s.CursorPointer),
		s.When(func() bool { return st.SelectedService.Get() == svc.Name }, styles.SelectedCard)).
		OnClick(func() { st.SelectService(svc.Name) }).Children(func() {
		ui.Row().Style(styles.RowNoWrap, s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text(svc.Name).Style(styles.Body, s.FontWeight(s.Semibold), styles.CompactText).TooltipTruncated()
			ui.Icon(components.ChevronRight).Style(s.Width(14), s.Height(14), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
		})
		ui.Text(imageOrBuild(svc)).Style(styles.Caption, styles.CompactText).TooltipTruncated()
		if len(svc.Ports) > 0 {
			ui.Row().Style(styles.Row, s.Width(s.Fill), s.MinWidth(0), s.Gap(4)).Children(func() {
				for i, p := range svc.Ports {
					if i >= 2 {
						break
					}
					components.PortChip(p)
				}
			})
		}
	})
}

func renderServiceDetail(st *State, proj model.Project, svc model.Service) {
	tab := ui.NewSignal(0)
	components.CardTight(func() {
		ui.Row().Style(styles.PanelRow, s.Wrap(false)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(12), s.Grow(1), s.MinWidth(0)).Children(func() {
				components.IconTile(components.Boxes, "accent")
				ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Row().Style(styles.Row, s.Width(s.Fill)).Children(func() {
						ui.Text(svc.Name).Style(styles.PageTitle, s.FontSize(19), styles.CompactText).TooltipTruncated()
						components.StatusPill(restartLabel(svc.Restart), "accent").Style(s.MaxWidth(s.Fill), s.MinWidth(0))
					})
					ui.Text(imageOrBuild(svc)).Style(styles.Subtitle, styles.CompactText).TooltipTruncated()
				})
			})
			ui.Row().Style(styles.RowNoWrap, s.Gap(6), s.NoShrink(true)).Children(func() {
				components.SecondaryIcon(components.Copy, "复制", func() { st.OpenDuplicateDialog(svc.Name) })
				components.SecondaryIcon(components.FileCode, "YAML", func() {
					st.SyncYAMLDraft()
					st.Router.Push("/yaml")
				})
				components.DangerBtn("删除服务", func() { st.RequestDeleteService(svc.Name) })
			})
		})
	})

	serviceAnchorReferences(proj, svc.Name)

	seg := ui.Segmented(tab, "基础配置", "端口与网络", "环境变量", "存储与依赖", "健康与资源", "标签与高级")
	seg.Style(styles.TabTrack).Label("服务配置分类")
	for i := 0; i < 6; i++ {
		seg.Choice(i).Style(styles.TabItem)
	}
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
