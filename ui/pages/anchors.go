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

func AnchorsPage(st *State) {
	selected := ui.NewSignal(0)
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Gap(14),
		s.Padding(18, styles.PageSidePadding, 0, styles.PageSidePadding)).Children(func() {
		components.SectionHeader("YAML 锚点", "修改共享配置后，引用该锚点的服务会同步更新。")
		ui.Dynamic(func() {
			anchors := st.Project.Get().Anchors
			if len(anchors) == 0 {
				components.Card(func() {
					components.EmptyState(components.Code, "当前配置没有 YAML 锚点", "可以在 YAML 源码中使用 &名称 定义锚点。", func() {
						components.SecondaryBtn("打开 YAML 源码", func() { st.Router.Push("/yaml") })
					})
				})
				return
			}
			ui.Row().Style(styles.ServicesWorkspace).Children(func() {
				ui.Column().Style(styles.ServiceListPane).Children(func() {
					ui.Row().Style(styles.ServiceListHeader).Children(func() {
						ui.Row().Style(styles.RowNoWrap).Children(func() {
							ui.Icon(components.Code).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.TextMuted))
							ui.Text("锚点定义").Style(styles.Subtitle, s.FontWeight(s.Semibold)).Role(ui.RoleHeading).Level(2)
						})
						components.Chip(itoa(len(anchors)) + " 项")
					})
					components.Divider()
					ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
						ui.Column().Style(styles.ServiceListGroup).Children(func() {
							for i, anchor := range anchors {
								ui.Button("").Label("选择锚点 "+anchor.Name).
									Style(styles.CardTight, styles.CardHover, s.Width(s.Fill), s.MinWidth(0),
										s.Justify(s.Start), s.Align(s.Stretch), s.TextAlign(s.Start),
										s.When(func() bool { return min(selected.Get(), len(anchors)-1) == i }, styles.SelectedCard)).
									OnClick(func() { selected.Set(i) }).Children(func() {
									ui.Text("&"+anchor.Name).Style(styles.Body, styles.Mono, s.FontWeight(s.Semibold), styles.CompactText).TooltipTruncated()
									ui.Text(sourceLocation(anchor.Path, anchor.Line)).Style(styles.Caption, styles.CompactText).TruncateMiddle().TooltipTruncated()
								})
							}
						})
					})
				})
				ui.ScrollView().Style(styles.ServiceDetailScroll).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(14), s.Padding(0, 2, 24, 2)).Children(func() {
						ui.Dynamic(func() {
							anchorEditor(st, anchors[min(selected.Get(), len(anchors)-1)])
						})
					})
				})
			})
		})
	})
}

func anchorEditor(st *State, anchor model.YAMLAnchor) {
	draft := ui.NewSignal(anchor.Definition)
	problem := ui.NewSignal("")
	components.Card(func() {
		ui.Row().Style(styles.PanelRow, s.Wrap(false)).Children(func() {
			ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text("&"+anchor.Name).Style(styles.CardTitle, styles.CompactText).Role(ui.RoleHeading).Level(2).TooltipTruncated()
				ui.Text(sourceLocation(anchor.Path, anchor.Line)).Style(styles.Subtitle, styles.CompactText).TruncateMiddle().TooltipTruncated()
			})
			ui.Row().Style(styles.RowNoWrap, s.NoShrink(true)).Children(func() {
				components.GhostBtn("撤回编辑", func() {
					draft.Set(anchor.Definition)
					problem.Set("")
				}).Disabled(func() bool { return draft.Get() == anchor.Definition })
				components.PrimaryIcon(components.Check, "应用锚点", func() {
					next, err := service.UpdateYAMLAnchor(st.DocYAML.Peek(), anchor, draft.Peek())
					if err != nil {
						problem.Set(err.Error())
						return
					}
					problem.Set("")
					st.applyYAML(next, "已更新锚点 &"+anchor.Name, "")
				}).Disabled(func() bool { return draft.Get() == anchor.Definition })
			})
		})
		ui.TextArea(draft).Lines(10, 22).Label("锚点内容").Style(styles.Input, styles.Mono, s.Width(s.Fill), s.MinHeight(230))
		ui.Show(func() bool { return problem.Get() != "" }, func() {
			ui.Text(problem).Style(styles.Body, s.MinWidth(0), s.BreakAll(true), s.TextColor(s.Palette.Danger)).Role(ui.RoleStatus)
		})
	})
	components.Card(func() {
		components.CardHeader("引用位置", itoa(len(anchor.References))+" 处引用", nil)
		for _, ref := range anchor.References {
			ui.Text(sourceLocation(ref.Path, ref.Line)).Style(styles.Body, styles.Mono, s.MinWidth(0), s.BreakAll(true))
		}
	})
}

func serviceAnchorReferences(proj model.Project, service string) {
	prefix := "services." + service
	var items []string
	for _, anchor := range proj.Anchors {
		for _, ref := range anchor.References {
			if ref.Service == service {
				field := strings.TrimPrefix(ref.Path, prefix+".")
				if ref.Path == prefix {
					field = "服务配置"
				}
				items = append(items, field+" → *"+anchor.Name)
			}
		}
	}
	if len(items) == 0 {
		return
	}
	components.CardTight(func() {
		components.CardHeader("YAML 锚点引用", "", nil)
		ui.Row().Style(styles.Row, s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			for _, item := range items {
				components.Chip(item)
			}
		})
	})
}

func sourceLocation(path string, line int) string {
	if path == "" {
		path = "文档根节点"
	}
	return path + " · 第 " + itoa(line) + " 行"
}
