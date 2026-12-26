package pages

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"compose-studio/model"
	"compose-studio/ui/components"
	"compose-studio/ui/styles"
	"compose-studio/util"
)

// HistoryPage 展示保存在 SQLite 中的自动与手动版本快照，支持对比、恢复与清理。
func HistoryPage(st *State) {
	onlyCurrent := ui.NewSignal(false)
	shown := ui.NewMemoFunc(func() []model.Snapshot {
		all := st.Snapshots.Get()
		if !onlyCurrent.Get() {
			return all
		}
		key := util.ProjectKey(st.FilePath.Get(), st.Project.Get().Name)
		out := []model.Snapshot{}
		for _, s := range all {
			if s.ProjectKey == key {
				out = append(out, s)
			}
		}
		return out
	}, nil)

	PageScroll(func() {
		ui.Column().Style(styles.PageNarrow).Children(func() {
			components.SectionHeader("版本快照", "快照保存在本地 SQLite 数据库中；每次保存配置时也会自动记录快照（可在设置中关闭）。", func() {
				components.PrimaryIcon(components.History, "创建手动快照", st.OpenManualSnapshotDialog)
			})

			ui.Row().Style(styles.ToolbarCard).Children(func() {
				ui.Text(func() string { return "共显示 " + itoa(len(shown.Get())) + " 份快照" }).Style(styles.Subtitle)
				ui.Checkbox(onlyCurrent, "只看当前项目的快照").Style(styles.Body)
			})

			components.Card(func() {
				ui.Show(func() bool { return len(shown.Get()) == 0 }, func() {
					components.EmptyState(components.History, "还没有保存过快照", "点击右上角「创建手动快照」，或保存一次配置文件自动生成。", func() {
						components.PrimaryBtn("立即创建快照", st.OpenManualSnapshotDialog)
					})
				})
				ui.For(shown, func(s model.Snapshot) int64 { return s.ID }, func(s model.Snapshot) {
					snapshotRow(st, s)
				})
			})
		})
	})
}

func snapshotRow(st *State, snap model.Snapshot) {
	ui.Row().Style(styles.ListRow, s.Align(s.Start)).Children(func() {
		components.IconTile(components.History, "accent")
		ui.Column().Style(s.Gap(4), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Row().Style(styles.Row, s.Gap(8)).Children(func() {
				ui.Text(snap.Label).Style(styles.Body, s.FontWeight(s.Semibold))
				components.Chip(itoa(snap.ServiceCount) + " 个服务")
				ui.Text(util.TimeLabel(snap.CreatedAt)).Style(styles.Caption)
			})
			if snap.Note != "" {
				ui.Text(snap.Note).Style(styles.Subtitle)
			}
			ui.Text(func() string {
				if snap.Env != "" {
					return "包含 .env 配置 · 共 " + itoa(len(snap.YAML)) + " 字节"
				}
				return "仅 YAML 配置 · 共 " + itoa(len(snap.YAML)) + " 字节"
			}).Style(styles.Caption)
		})
		ui.Row().Style(styles.Row, s.Gap(6)).Children(func() {
			components.SecondaryBtn("对比当前", func() { st.CompareSnapshot(snap) })
			components.SecondaryBtn("恢复", func() { st.RestoreSnapshot(snap) })
			components.IconBtn(components.Trash, "删除快照", "删除此快照", func() { st.DeleteSnapshot(snap.ID, snap.Label) })
		})
	})
}
