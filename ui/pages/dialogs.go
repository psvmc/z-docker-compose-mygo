package pages

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"compose-studio/ui/components"
	"compose-studio/ui/styles"
)

func globalDialogs(st *State) {
	// 新建服务
	ui.Dialog(st.NewServiceOpen, func(panel ui.Element) {
		panel.Label("新建服务").Style(s.Width(480), s.MaxWidth(520), s.Padding(22)).Children(func() {
			ui.Column().Style(styles.Stack, s.Gap(14)).Children(func() {
				ui.Text("新建 Compose 服务").Style(styles.PageTitle).Style(s.FontSize(19))
				ui.Text("创建后会自动补充重启策略，并跳转到该服务的图形配置页。").Style(styles.Subtitle)
				components.TextField("服务名称（英文标识）", "例如 web、api、redis", st.NewSvcName)
				components.TextField("镜像地址", "例如 nginx:1.27-alpine", st.NewSvcImage)
				ui.Row().Style(styles.Row, s.Gap(6)).Children(func() {
					for _, preset := range []string{"nginx:1.27-alpine", "redis:7-alpine", "postgres:16-alpine", "mysql:8.4"} {
						preset := preset
						components.SecondaryBtn(preset, func() { st.NewSvcImage.Set(preset) }).Style(styles.BtnSmall)
					}
				})
				ui.Row().Style(styles.Row, s.Justify(s.End), s.Padding(6, 0, 0, 0)).Children(func() {
					components.SecondaryBtn("取消", func() { st.NewServiceOpen.Set(false) })
					components.PrimaryBtn("创建服务", st.CreateService)
				})
			})
		})
	})

	// 复制服务
	ui.Dialog(st.DuplicateOpen, func(panel ui.Element) {
		panel.Label("复制服务").Style(s.Width(420), s.Padding(22)).Children(func() {
			ui.Column().Style(styles.Stack, s.Gap(14)).Children(func() {
				ui.Text("复制服务配置").Style(styles.CardTitle)
				ui.Text("将克隆当前服务的全部配置字段，请注意调整重复的宿主机端口。").Style(styles.Subtitle)
				components.TextField("新服务名称", "例如 web-copy", st.DuplicateName)
				ui.Row().Style(styles.Row, s.Justify(s.End)).Children(func() {
					components.SecondaryBtn("取消", func() { st.DuplicateOpen.Set(false) })
					components.PrimaryBtn("复制服务", func() {
						st.DuplicateSelected(st.SelectedService.Peek())
					})
				})
			})
		})
	})

	// 新建快照
	ui.Dialog(st.SnapshotOpen, func(panel ui.Element) {
		panel.Label("创建版本快照").Style(s.Width(460), s.Padding(22)).Children(func() {
			ui.Column().Style(styles.Stack, s.Gap(14)).Children(func() {
				ui.Text("创建版本快照").Style(styles.CardTitle)
				ui.Text("快照保存在本地 SQLite 数据库中，包含当前 Compose YAML 与 .env 内容。").Style(styles.Subtitle)
				components.TextField("快照名称", "例如：上线前稳定版本", st.SnapshotLabel)
				components.Field("备注说明", "", func() {
					ui.TextArea(st.SnapshotNote).Lines(3, 5).Label("备注说明").Style(styles.Input)
				})
				ui.Row().Style(styles.Row, s.Justify(s.End)).Children(func() {
					components.SecondaryBtn("取消", func() { st.SnapshotOpen.Set(false) })
					components.PrimaryBtn("保存快照", st.SaveManualSnapshot)
				})
			})
		})
	})

	// 保存自定义模板
	ui.Dialog(st.TemplateSaveOpen, func(panel ui.Element) {
		panel.Label("保存为模板").Style(s.Width(460), s.Padding(22)).Children(func() {
			ui.Column().Style(styles.Stack, s.Gap(14)).Children(func() {
				ui.Text("将当前配置存为自定义模板").Style(styles.CardTitle)
				components.TextField("模板名称", "例如：公司内部标准 Web 架构", st.TplName)
				components.TextField("一句话描述", "描述适用场景与包含的服务", st.TplDesc)
				ui.Row().Style(styles.Row, s.Justify(s.End)).Children(func() {
					components.SecondaryBtn("取消", func() { st.TemplateSaveOpen.Set(false) })
					components.PrimaryBtn("保存模板", st.SaveCurrentAsTemplate)
				})
			})
		})
	})

	// 快照差异对比
	ui.Dialog(st.CompareOpen, func(panel ui.Element) {
		panel.Label("快照差异对比").Style(s.Width(680), s.MaxWidth(760), s.Padding(22)).Children(func() {
			ui.Column().Style(styles.Stack, s.Gap(12)).Children(func() {
				components.CardHeader("快照与当前配置对比", "显示行级增删摘要与代表性差异行", func() {
					components.GhostBtn("关闭", func() { st.CompareOpen.Set(false) })
				})
				ui.ScrollView().Style(s.MaxHeight(380), s.Width(s.Fill)).Children(func() {
					components.CodeBlock(st.CompareText)
				})
			})
		})
	})

	// 通用确认对话框：取消放在最后并成为默认焦点，避免回车误删。
	ui.AlertDialog(st.ConfirmOpen, st.ConfirmTitle, st.ConfirmMsg,
		ui.AlertButton{Label: "确认执行", OnClick: func() {
			if st.pendingConfirm != nil {
				fn := st.pendingConfirm
				st.pendingConfirm = nil
				fn()
			}
		}},
		ui.AlertButton{Label: "取消"},
	)
}
