package pages

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"compose-studio/ui/components"
	"compose-studio/ui/styles"
)

// SettingsPage 提供偏好设置、快捷键说明、数据说明与自动更新入口。
func SettingsPage(st *State, appTitle string) {
	autoCheck := ui.NewSignal(safeAutoCheckValue())

	PageScroll(func() {
		ui.Column().Style(styles.PageNarrow).Children(func() {
			components.SectionHeader("设置与关于", "所有偏好与业务数据保存在本机用户目录，无需账号登录，配置内容不上传云端。")

			components.Card(func() {
				components.CardHeader("编辑与运维偏好", "修改后点击下方保存按钮写入本地 SQLite 数据库", func() {
					components.PrimaryIcon(components.Save, "保存偏好设置", st.SavePreferences)
				})
				components.SwitchRow("保存配置时自动创建版本快照", "开启后每次成功写入磁盘都会留存一份历史版本，最多每项目保留 80 份", st.AutoSnapshot)
				components.SwitchRow("执行 stop / down 前二次确认", "防止误触停止生产或本地运行中的容器服务", st.ConfirmDown)
				components.Field("新建服务默认重启策略参考", "该值保存到偏好中；当前新建服务使用 unless-stopped", func() {
					ui.SelectNamed(st.DefaultRestart, []string{"unless-stopped", "always", "no", "on-failure"}, restartOptionName).
						Label("默认重启策略").Style(s.MaxWidth(360))
				})
			})

			dockerEnvCard(st)

			components.Card(func() {
				components.CardHeader("快捷键与效率技巧", "支持系统标准的无障碍键盘导航（Tab / Shift+Tab / Enter / Space）", nil)
				shortcutRow("保存当前 Compose 配置到磁盘", ui.ShortcutText(ui.Cmd, ui.KeyS))
				shortcutRow("撤销上一次图形或源码修改", ui.ShortcutText(ui.Cmd, ui.KeyZ))
				shortcutRow("重做已撤销的修改", ui.ShortcutText(ui.Cmd|ui.Shift, ui.KeyZ))
				shortcutRow("路由后退 / 前进", "Alt + ← / Alt + →（macOS 为 Cmd + [ / ]）")
				shortcutRow("直接拖入 compose.yml / compose.yaml 文件", "拖入窗口任意位置即可解析")
			})

			components.Card(func() {
				components.CardHeader("自动更新与关于", "应用通过 MyGo 内置 Updater 与 GitHub Releases 签名更新包完成版本升级", func() {
					components.PrimaryBtn("立即检查更新", func() { safeCheckUpdates(st) })
				})
				components.SwitchRow("启动后在后台自动检查新版本", "点击右侧开关立即生效并记住选择", autoCheck)
				ui.Watch(autoCheck.Get, func(v, prev bool) {
					if v != prev {
						safeSetAutoCheck(v)
					}
				})
				ui.Text(appTitle+" · 商业级 Docker Compose 可视化工作台").Style(styles.Body, s.FontWeight(s.Semibold))
				ui.Text("纯 Go 原生 GPU 界面（MyGo ui），不使用 WebView / HTML / JavaScript；SQLite 使用 MyGo 官方 Zig 预编译模块，全程无需 cgo 与 C 编译器。").Style(styles.Subtitle)
				ui.Row().Style(styles.Row, s.Gap(6)).Children(func() {
					components.Chip("MyGo Native UI")
					components.Chip("官方 SQLite 插件")
					components.Chip("参数化 SQL")
					components.Chip("NSIS 当前用户安装")
					components.Chip("YAML AST 保序编辑")
				})
				ui.Text("数据与安装说明：应用数据库位于系统用户数据目录（mygo.PathUserData）；Windows 安装包默认安装在 %LOCALAPPDATA%\\Programs\\ComposeStudio，无需管理员权限，升级自动沿用原安装路径。").Style(styles.Caption)
			})
		})
	})
}

func shortcutRow(label, key string) ui.Element {
	return ui.Row().Style(styles.ListRow).Children(func() {
		ui.Text(label).Style(styles.Body)
		ui.Text(key).Style(styles.PortChip)
	})
}
