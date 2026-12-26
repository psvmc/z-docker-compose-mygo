package pages

import (
	"context"
	"time"

	"compose-studio/model"
	"compose-studio/service"
	"compose-studio/util"
)

// RefreshLocalData 异步加载本地数据库中的记录、快照、模板和偏好设置。
func (st *State) RefreshLocalData() {
	if st.Store == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		recents, _ := st.Store.ListRecent(ctx, 30)
		snaps, _ := st.Store.ListSnapshots(ctx, "", 80)
		tpls, _ := st.Store.ListCustomTemplates(ctx)
		autoSnap, _ := st.Store.GetSetting(ctx, "auto_snapshot")
		confirmDown, _ := st.Store.GetSetting(ctx, "confirm_down")
		defaultRestart, _ := st.Store.GetSetting(ctx, "default_restart")
		st.post(func() {
			st.Recents.Set(recents)
			st.Snapshots.Set(snaps)
			st.CustomTemplates.Set(tpls)
			if autoSnap == "false" {
				st.AutoSnapshot.Set(false)
			}
			if confirmDown == "false" {
				st.ConfirmDown.Set(false)
			}
			if defaultRestart != "" {
				st.DefaultRestart.Set(defaultRestart)
			}
		})
	}()
}

func (st *State) RefreshRecents() {
	if st.Store == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		items, err := st.Store.ListRecent(ctx, 30)
		if err == nil {
			st.post(func() { st.Recents.Set(items) })
		}
	}()
}

func (st *State) RefreshSnapshots() {
	if st.Store == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		items, err := st.Store.ListSnapshots(ctx, "", 80)
		if err == nil {
			st.post(func() { st.Snapshots.Set(items) })
		}
	}()
}

func (st *State) persistTouchRecent() {
	if st.Store == nil || st.FilePath.Peek() == "" {
		return
	}
	path := st.FilePath.Peek()
	count := 0
	if st.Project != nil {
		count = len(st.Project.Peek().Services)
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		_ = st.Store.TouchRecent(ctx, path, pathBase(path), count)
		st.RefreshRecents()
	}()
}

func pathBase(p string) string {
	name := p
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' || p[i] == '\\' {
			return p[i+1:]
		}
	}
	return name
}

func (st *State) TogglePinRecent(r model.RecentProject) {
	if st.Store == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		_ = st.Store.TogglePinRecent(ctx, r.Path, !r.Pinned)
		st.RefreshRecents()
	}()
}

func (st *State) RemoveRecent(path string) {
	if st.Store == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		_ = st.Store.RemoveRecent(ctx, path)
		st.RefreshRecents()
	}()
}

func (st *State) ClearRecents() {
	if st.Store == nil {
		return
	}
	st.AskConfirm("清空最近打开记录？", "只会清空列表记录，不会删除任何磁盘上的配置文件。", func() {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			_ = st.Store.ClearRecent(ctx)
			st.RefreshRecents()
		}()
		st.Notify("ok", "最近打开记录已清空")
	})
}

// OpenManualSnapshotDialog 打开新建快照对话框。
func (st *State) OpenManualSnapshotDialog() {
	st.SnapshotLabel.Set("手动备份 " + time.Now().Format("01-02 15:04"))
	st.SnapshotNote.Set("")
	st.SnapshotOpen.Set(true)
}

// SaveManualSnapshot 将当前 YAML 与 .env 写入快照库。
func (st *State) SaveManualSnapshot() {
	label := st.SnapshotLabel.Peek()
	if label == "" {
		st.Notify("warning", "请填写快照名称")
		return
	}
	snap := model.Snapshot{
		ProjectKey: st.projectKey(), Label: label, Note: st.SnapshotNote.Peek(),
		YAML: st.DocYAML.Peek(), Env: st.EnvContent.Peek(),
	}
	p := st.Project.Peek()
	snap.ServiceCount = len(p.Services)
	st.SnapshotOpen.Set(false)
	if st.Store == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, err := st.Store.SaveSnapshot(ctx, snap)
		st.post(func() {
			if err != nil {
				st.Notify("error", util.Message(err))
				return
			}
			st.Notify("ok", "版本快照「"+label+"」已保存到本地数据库")
			st.RefreshSnapshots()
		})
	}()
}

// RestoreSnapshot 将快照载入编辑器（不自动覆盖磁盘，需用户确认保存）。
func (st *State) RestoreSnapshot(s model.Snapshot) {
	st.AskConfirm("恢复到快照「"+s.Label+"」？", "快照内容会载入当前编辑器并标记为未保存；核对无误后点击「保存」才会写入磁盘。", func() {
		st.pushUndo(st.DocYAML.Peek())
		st.DocYAML.Set(s.YAML)
		st.EnvContent.Set(s.Env)
		st.YAMLDraft.Set(s.YAML)
		parsed := service.ParseCompose(s.YAML)
		if len(parsed.Services) > 0 {
			st.SelectedService.Set(parsed.Services[0].Name)
		}
		st.FormVersion.Update(func(v int) int { return v + 1 })
		st.Notify("ok", "已载入快照「"+s.Label+"」到编辑器，确认后请点击保存")
	})
}

// CompareSnapshot 比较快照与当前编辑器 YAML 的差异摘要。
func (st *State) CompareSnapshot(s model.Snapshot) {
	diff := util.DiffSummary(s.YAML, st.DocYAML.Peek())
	st.CompareText.Set("快照：" + s.Label + "（" + util.TimeLabel(s.CreatedAt) + "）\n与当前编辑器内容对比：\n\n" + diff)
	st.CompareOpen.Set(true)
}

func (st *State) DeleteSnapshot(id int64, label string) {
	if st.Store == nil {
		return
	}
	st.AskConfirm("删除快照「"+label+"」？", "此操作不可撤销，但不会修改任何磁盘配置文件。", func() {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			_ = st.Store.DeleteSnapshot(ctx, id)
			st.RefreshSnapshots()
		}()
		st.Notify("ok", "快照已删除")
	})
}

// SaveCurrentAsTemplate 将当前项目 YAML 保存为自定义模板。
func (st *State) SaveCurrentAsTemplate() {
	name := st.TplName.Peek()
	if name == "" {
		st.Notify("warning", "请填写模板名称")
		return
	}
	t := model.CustomTemplate{Name: name, Description: st.TplDesc.Peek(), Category: "自定义模板", YAML: st.DocYAML.Peek()}
	if st.Store == nil {
		return
	}
	st.TemplateSaveOpen.Set(false)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, err := st.Store.SaveCustomTemplate(ctx, t)
		st.post(func() {
			if err != nil {
				st.Notify("error", util.Message(err))
				return
			}
			st.TplName.Set("")
			st.TplDesc.Set("")
			st.Notify("ok", "自定义模板「"+name+"」已保存")
			st.RefreshCustomTemplates()
		})
	}()
}

func (st *State) RefreshCustomTemplates() {
	if st.Store == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		tpls, err := st.Store.ListCustomTemplates(ctx)
		if err == nil {
			st.post(func() { st.CustomTemplates.Set(tpls) })
		}
	}()
}

func (st *State) DeleteCustomTemplate(id int64, name string) {
	if st.Store == nil {
		return
	}
	st.AskConfirm("删除自定义模板「"+name+"」？", "删除后不可恢复，已创建的项目不受影响。", func() {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			_ = st.Store.DeleteCustomTemplate(ctx, id)
			st.RefreshCustomTemplates()
		}()
		st.Notify("ok", "自定义模板已删除")
	})
}

// SavePreferences 将设置页选项持久化到本地数据库。
func (st *State) SavePreferences() {
	autoSnap := "true"
	if !st.AutoSnapshot.Peek() {
		autoSnap = "false"
	}
	confirmDown := "true"
	if !st.ConfirmDown.Peek() {
		confirmDown = "false"
	}
	dr := st.DefaultRestart.Peek()
	if st.Store != nil {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			_ = st.Store.SetSetting(ctx, "auto_snapshot", autoSnap)
			_ = st.Store.SetSetting(ctx, "confirm_down", confirmDown)
			_ = st.Store.SetSetting(ctx, "default_restart", dr)
		}()
	}
	st.Notify("ok", "偏好设置已保存")
}
