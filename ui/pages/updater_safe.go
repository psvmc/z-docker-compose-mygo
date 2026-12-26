package pages

import "github.com/egoist/mygo/plugins/updater"

// 以下包装确保在 updater 插件未初始化的环境（如 UI 单元测试）中调用安全无副作用。

func safeAutoCheckValue() (v bool) {
	defer func() {
		_ = recover()
	}()
	return updater.AutomaticChecks()
}

func safeSetAutoCheck(on bool) {
	defer func() {
		_ = recover()
	}()
	updater.SetAutomaticChecks(on)
}

func safeCheckUpdates(st *State) {
	defer func() {
		if recover() != nil && st != nil {
			st.Notify("info", "开发模式或未启用更新配置时，可在 GitHub Releases 页面获取最新安装包")
		}
	}()
	updater.CheckForUpdates()
}
