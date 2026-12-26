package pages

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"compose-studio/model"
	"compose-studio/service"
	"compose-studio/ui/components"
	"compose-studio/ui/styles"
)

// TemplatesPage 展示内置商业场景模板与用户保存在 SQLite 中的自定义模板。
func TemplatesPage(st *State) {
	cats := []string{"全部", "全栈开发", "内容站点", "数据存储", "网关运维", "可观测性", "自定义模板"}
	cat := ui.NewSignal("全部")

	all := ui.NewMemoFunc(func() []model.Template {
		out := service.BuiltInTemplates()
		for _, ct := range st.CustomTemplates.Get() {
			out = append(out, model.Template{
				ID: "custom", CustomID: ct.ID, Name: ct.Name, Category: "自定义模板",
				Description: ct.Description, Highlights: []string{"来自本地团队模板库"}, YAML: ct.YAML,
			})
		}
		return out
	}, nil)
	filtered := ui.NewMemoFunc(func() []model.Template {
		c := cat.Get()
		out := []model.Template{}
		for _, t := range all.Get() {
			if c == "全部" || t.Category == c {
				out = append(out, t)
			}
		}
		return out
	}, nil)

	PageScroll(func() {
		ui.Column().Style(styles.Page).Children(func() {
			components.SectionHeader("模板中心", "从经过验证的生产级编排模板起步，或将当前项目固化为团队专属模板。", func() {
				components.SecondaryIcon(components.Plus, "保存当前为模板", func() { st.TemplateSaveOpen.Set(true) })
			})
			ui.Row().Style(styles.ToolbarCard).Children(func() {
				ui.Select(cat, cats).Label("模板分类筛选").Style(s.MinWidth(180))
				ui.Text(func() string { return itoa(len(filtered.Get())) + " 个可用模板" }).Style(styles.Subtitle)
			})

			ui.Column().Style(styles.TemplateGrid).Children(func() {
				ui.For(filtered, func(t model.Template) string {
					if t.CustomID > 0 {
						return "custom-" + itoa(int(t.CustomID))
					}
					return t.ID
				}, func(t model.Template) {
					templateCard(st, t)
				})
			})
		})
	})

	ui.DialogFor(st.PreviewTemplate, func(t *model.Template, panel ui.Element) {
		panel.Label("模板预览："+t.Name).Style(s.Width(760), s.MaxWidth(820), s.Padding(22)).Children(func() {
			ui.Column().Style(styles.Stack, s.Gap(12)).Children(func() {
				ui.Row().Style(styles.PanelRow).Children(func() {
					ui.Column().Style(s.Gap(4)).Children(func() {
						ui.Text(t.Name).Style(styles.PageTitle).Style(s.FontSize(19))
						ui.Text(t.Description).Style(styles.Subtitle)
					})
					components.GhostBtn("关闭", func() { st.PreviewTemplate.Set(nil) })
				})
				ui.Row().Style(styles.Row, s.Gap(6)).Children(func() {
					for _, h := range t.Highlights {
						components.Chip(h)
					}
				})
				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(360)).Children(func() {
					components.CodeBlock(t.YAML)
				})
				ui.Row().Style(styles.Row, s.Justify(s.End)).Children(func() {
					components.PrimaryBtn("使用此模板创建项目", func() {
						tpl := *t
						st.PreviewTemplate.Set(nil)
						st.NewFromTemplate(tpl)
					})
				})
			})
		})
	})
}

func templateCard(st *State, t model.Template) {
	components.Card(func() {
		ui.Row().Style(styles.PanelRow, s.Wrap(false)).Children(func() {
			components.StatusPill(t.Category, "accent")
			if t.CustomID > 0 {
				components.IconBtn(components.Trash, "删除自定义模板", "删除此自定义模板", func() {
					st.DeleteCustomTemplate(t.CustomID, t.Name)
				})
			} else {
				ui.Icon(components.Sparkles).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
			}
		})
		ui.Text(t.Name).Style(styles.CardTitle).Role(ui.RoleHeading).Level(2)
		ui.Text(t.Description).Style(styles.Subtitle, s.MaxLines(3))
		ui.Row().Style(styles.Row, s.Gap(5)).Children(func() {
			for i, h := range t.Highlights {
				if i >= 3 {
					break
				}
				components.Chip(h)
			}
		})
		ui.Row().Style(styles.Row, s.Justify(s.End), s.Padding(4, 0, 0, 0)).Children(func() {
			components.SecondaryBtn("预览 YAML", func() {
				cp := t
				st.PreviewTemplate.Set(&cp)
			})
			components.PrimaryBtn("使用模板", func() { st.NewFromTemplate(t) })
		})
	})
}
