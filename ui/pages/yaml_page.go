package pages

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"compose-studio/service"
	"compose-studio/ui/components"
	"compose-studio/ui/styles"
)

// YAMLEditorPage 提供源码级编辑、格式化、应用与 .env 变量插值预览。
func YAMLEditorPage(st *State) {
	showInterp := ui.NewSignal(false)
	PageScroll(func() {
		ui.Column().Style(styles.Page).Children(func() {
			components.SectionHeader("YAML 源码", "直接编辑 Compose 源码（保留注释与未知扩展字段），点击「应用源码」同步回所有图形表单。", func() {
				components.SecondaryBtn("复制 YAML", st.CopyYAML)
				components.PrimaryIcon(components.Check, "应用源码", st.ApplyYAMLDraft)
			})

			components.CardTight(func() {
				ui.Row().Style(styles.PanelRow).Children(func() {
					components.StatusPillFunc(func() string {
						if st.YAMLDraft.Get() != st.DocYAML.Get() {
							return "源码草稿有未应用修改"
						}
						return "源码与图形配置一致"
					}, func() string {
						if st.YAMLDraft.Get() != st.DocYAML.Get() {
							return "warn"
						}
						return "ok"
					})
					ui.Row().Style(styles.Row, s.Gap(6)).Children(func() {
						components.SecondaryBtn("从图形配置刷新", st.SyncYAMLDraft)
						components.SecondaryBtn("规范缩进格式", st.FormatYAMLDraft)
						components.SecondaryBtn("保存到磁盘", st.Save)
					})
				})
			})

			components.Card(func() {
				ui.Row().Style(styles.PanelRow).Children(func() {
					ui.Text("compose.yaml").Style(styles.CardTitle).Role(ui.RoleHeading).Level(2)
					ui.Text(func() string {
						t := st.YAMLDraft.Get()
						return "行数 " + itoa(strings.Count(t, "\n")+1) + " · 字符数 " + itoa(len([]rune(t)))
					}).Style(styles.Caption)
				})
				ui.TextArea(st.YAMLDraft).Lines(26, 46).
					Placeholder("services:\n  web:\n    image: nginx:alpine").Label("Compose YAML 源码编辑器").
					Style(styles.Input, styles.Mono, s.MinHeight(540))
				ui.Text("提示：端口与含冒号的字符串建议加英文双引号；缩进使用 2 个空格，不要使用 Tab。").Style(styles.Caption)
			})

			components.Card(func() {
				components.CardHeader("变量插值预览", "使用当前 .env 与系统环境变量解析 ${VAR}、${VAR:-默认值} 后的真实结果（仅预览，不修改源码）", func() {
					components.SecondaryBtn("展开 / 收起预览", func() { showInterp.Update(func(b bool) bool { return !b }) })
				})
				ui.Show(showInterp, func() {
					components.CodeBlock(func() string {
						envMap := service.EffectiveEnv(service.ParseEnv(st.EnvContent.Get()))
						return service.Interpolate(st.YAMLDraft.Get(), envMap)
					})
				})
			})
		})
	})
}
