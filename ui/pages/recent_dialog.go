package pages

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"compose-studio/model"
	"compose-studio/ui/components"
	"compose-studio/ui/styles"
	"compose-studio/util"
)

// recentOpenButton 在「打开文件」右侧挂载“最近打开”按钮，点击弹出居中遮罩模态框。
func recentOpenButton(st *State) {
	ui.Button("").Label("最近打开").Tooltip("查看并选择最近打开的历史配置").
		Style(styles.BtnSecondary).OnClick(func() {
		st.RecentFilter.Set("")
		st.RecentOpen.Set(true)
	}).Children(func() {
		ui.Icon(components.Clock).Style(s.Width(14), s.Height(14))
		ui.Text("最近打开").Style(s.NoWrap(true))
	})

	ui.Dialog(st.RecentOpen, func(panel ui.Element) {
		panel.Label("最近打开的历史记录").Style(s.Width(640), s.MaxWidth(680), s.Padding(24, 24), s.Radius(16)).
			Children(func() { recentDialogContent(st) })
	})
}

func recentDialogContent(st *State) {
	filtered := ui.NewMemoFunc(func() []model.RecentProject {
		all := st.Recents.Get()
		q := strings.ToLower(strings.TrimSpace(st.RecentFilter.Get()))
		if q == "" {
			return all
		}
		out := make([]model.RecentProject, 0, len(all))
		for _, r := range all {
			if strings.Contains(strings.ToLower(r.Name+" "+r.Path), q) {
				out = append(out, r)
			}
		}
		return out
	}, nil)

	ui.Column().Style(styles.Stack, s.Gap(14)).Children(func() {
		ui.Row().Style(styles.PanelRow, s.Wrap(false)).Children(func() {
			ui.Column().Style(s.Gap(3)).Children(func() {
				ui.Text("最近打开").Style(styles.PageTitle).Style(s.FontSize(20)).Role(ui.RoleHeading).Level(1)
				ui.Text(func() string {
					return "共 " + itoa(len(st.Recents.Get())) + " 条历史记录，点击记录或右侧「打开」按钮即可载入"
				}).Style(styles.Subtitle)
			})
			components.GhostBtn("关闭", func() { st.RecentOpen.Set(false) })
		})
		components.Divider()

		ui.Show(func() bool { return len(st.Recents.Get()) >= 3 }, func() {
			ui.TextInput(st.RecentFilter).Search().Placeholder("搜索历史记录名称或文件路径…").Label("搜索最近打开记录").
				Style(styles.Input)
		})

		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(380), s.MinHeight(110)).Children(func() {
			ui.Column().Style(s.Gap(8), s.Width(s.Fill), s.Padding(2, 2, 6, 2)).Children(func() {
				ui.Show(func() bool { return len(st.Recents.Get()) == 0 }, func() {
					components.EmptyState(components.Clock, "暂无最近打开记录", "打开或保存本地 Compose 文件后会自动记录在这里。", func() {
						components.PrimaryBtn("打开 Compose 文件", func() {
							st.RecentOpen.Set(false)
							st.OpenDialog()
						})
					})
				})
				ui.Show(func() bool { return len(st.Recents.Get()) > 0 && len(filtered.Get()) == 0 }, func() {
					ui.Column().Style(s.Align(s.Center), s.Gap(8), s.Padding(20, 8)).Children(func() {
						ui.Text("没有匹配的历史记录").Style(styles.Subtitle)
						components.SecondaryBtn("清除筛选条件", func() { st.RecentFilter.Set("") })
					})
				})
				ui.For(filtered, func(r model.RecentProject) string { return r.Path + "#" + itoa(r.ServiceCount) }, func(r model.RecentProject) {
					recentDialogRow(st, r)
				})
			})
		})

		components.Divider()
		ui.Row().Style(styles.PanelRow, s.Wrap(false)).Children(func() {
			ui.Row().Style(styles.Row, s.Gap(8)).Children(func() {
				components.SecondaryIcon(components.Folder, "打开其他文件…", func() {
					st.RecentOpen.Set(false)
					st.OpenDialog()
				})
				components.DangerBtn("清空历史记录", func() {
					st.RecentOpen.Set(false)
					st.ClearRecents()
				}).Disabled(func() bool { return len(st.Recents.Get()) == 0 })
			})
			ui.Text("置顶项目始终排在最前").Style(styles.Caption)
		})
	})
}

func recentDialogRow(st *State, r model.RecentProject) {
	isPinned := func() bool {
		for _, item := range st.Recents.Get() {
			if item.Path == r.Path {
				return item.Pinned
			}
		}
		return false
	}
	open := func() {
		st.RecentOpen.Set(false)
		st.LoadPathAsync(r.Path)
	}
	ui.Row().Style(styles.RecentItem).Focusable().Label("打开项目 " + r.Name).
		Tooltip("点击打开 " + r.Path).OnClick(open).Children(func() {
		components.IconTile(components.FileCode, "accent")
		ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Row().Style(styles.RowNoWrap, s.Gap(8)).Children(func() {
				ui.Text(r.Name).Style(styles.Body, s.FontWeight(s.Semibold), s.NoWrap(true))
				ui.Show(isPinned, func() {
					components.StatusPill("置顶", "accent")
				})
			})
			ui.Text(r.Path).Style(styles.Caption, s.SingleLine(true)).Tooltip(r.Path)
			ui.Text(func() string {
				return itoa(r.ServiceCount) + " 个服务 · 最近打开：" + util.RelativeTime(r.LastOpened)
			}).Style(styles.Caption)
		})
		ui.Row().Style(styles.RowNoWrap, s.Gap(6), s.NoShrink(true)).Children(func() {
			components.IconBtn(components.Heart, "切换置顶 "+r.Name, "收藏置顶 / 取消置顶", func() { st.TogglePinRecent(r) })
			components.IconBtn(components.Trash, "移除记录 "+r.Name, "仅从列表移除该记录", func() { st.RemoveRecent(r.Path) })
			components.PrimaryBtn("打开", open).Style(s.Padding(7, 14))
		})
	})
}
