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

// recentOpenButton 在「打开文件」右侧挂载“最近打开”下拉浮层按钮。
// 必须在父容器 Children 闭包内调用，与锚点按钮保持同级。
func recentOpenButton(st *State) {
	anchor := ui.Button("").Label("最近打开").Tooltip("查看并选择最近打开的历史配置").
		Style(styles.BtnSecondary).OnClick(func() {
		st.RecentFilter.Set("")
		st.RecentOpen.Set(!st.RecentOpen.Peek())
	}).Children(func() {
		ui.Icon(components.Clock).Style(s.Width(14), s.Height(14))
		ui.Text("最近打开").Style(s.NoWrap(true))
		ui.Icon(components.ChevronDown).Style(s.Width(13), s.Height(13), s.Opacity(0.7))
	})

	ui.Popover(anchor, st.RecentOpen, func(panel ui.Element) {
		panel.Label("最近打开的历史记录").Style(s.Width(540), s.MaxWidth(560), s.Padding(16, 16), s.Gap(10), s.Radius(14)).
			Children(func() { recentPopoverContent(st) })
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 6, EdgeMargin: 12})
}

func recentPopoverContent(st *State) {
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

	ui.Row().Style(styles.PanelRow, s.Wrap(false)).Children(func() {
		ui.Column().Style(s.Gap(2)).Children(func() {
			ui.Text("最近打开").Style(styles.CardTitle).Role(ui.RoleHeading).Level(2)
			ui.Text(func() string { return "共 " + itoa(len(st.Recents.Get())) + " 条本地历史记录" }).Style(styles.Caption)
		})
		ui.Row().Style(styles.RowNoWrap, s.Gap(4)).Children(func() {
			components.IconBtn(components.Refresh, "刷新记录", "从本地数据库刷新列表", st.RefreshRecents)
			ui.Button("清空").Style(styles.BtnGhost, s.TextColor(s.Palette.Danger), s.FontSize(12)).Label("清空最近记录").
				Disabled(func() bool { return len(st.Recents.Get()) == 0 }).OnClick(func() {
				st.RecentOpen.Set(false)
				st.ClearRecents()
			})
		})
	})

	ui.Show(func() bool { return len(st.Recents.Get()) >= 4 }, func() {
		ui.TextInput(st.RecentFilter).Search().Placeholder("筛选名称或文件路径…").Label("筛选最近打开记录").
			Style(styles.Input)
	})

	ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(360), s.MinHeight(80)).Children(func() {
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
				ui.Column().Style(s.Align(s.Center), s.Gap(6), s.Padding(18, 8)).Children(func() {
					ui.Text("没有匹配的历史记录").Style(styles.Subtitle)
					components.GhostBtn("清除筛选条件", func() { st.RecentFilter.Set("") })
				})
			})
			ui.For(filtered, func(r model.RecentProject) string { return r.Path + "#" + itoa(r.ServiceCount) }, func(r model.RecentProject) {
				recentHistoryRow(st, r)
			})
		})
	})

	components.Divider()
	ui.Text("点击记录即可打开文件；置顶项目始终排在列表最前，记录保存在本机 SQLite 中。").Style(styles.Caption)
}

func recentHistoryRow(st *State, r model.RecentProject) {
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
		ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Row().Style(styles.RowNoWrap, s.Gap(6)).Children(func() {
				ui.Text(r.Name).Style(styles.Body, s.FontWeight(s.Semibold), s.NoWrap(true))
				ui.Show(isPinned, func() {
					components.StatusPill("置顶", "accent")
				})
			})
			ui.Text(r.Path).Style(styles.Caption, s.SingleLine(true)).Tooltip(r.Path)
			ui.Text(func() string {
				return itoa(r.ServiceCount) + " 个服务 · " + util.RelativeTime(r.LastOpened)
			}).Style(styles.Caption)
		})
		ui.Row().Style(styles.RowNoWrap, s.Gap(2), s.NoShrink(true)).Children(func() {
			ui.Button("").Label("切换置顶 " + r.Name).Tooltip("收藏置顶 / 取消置顶").Style(styles.BtnIcon).
				OnClick(func() { st.TogglePinRecent(r) }).Children(func() {
				ui.Icon(components.Heart).Style(s.Width(14), s.Height(14), s.Dynamic(func() s.Attr {
					if isPinned() {
						return s.TextColor(s.Hex("#EF4444"))
					}
					return s.TextColor(s.Palette.TextMuted)
				}))
			})
			ui.Button("").Label("移除记录 " + r.Name).Tooltip("仅从最近记录中移除").Style(styles.BtnIcon).
				OnClick(func() { st.RemoveRecent(r.Path) }).Children(func() {
				ui.Icon(components.Trash).Style(s.Width(14), s.Height(14))
			})
		})
	})
}
