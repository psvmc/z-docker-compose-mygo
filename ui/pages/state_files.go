package pages

import (
	"context"
	"errors"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"compose-studio/model"
	"compose-studio/service"
	"compose-studio/util"
)

func yamlFilters() []mygo.FileFilter {
	return []mygo.FileFilter{
		{Name: "Docker Compose 文件 (*.yml, *.yaml)", Extensions: []string{"yml", "yaml"}},
		{Name: "所有文件", Extensions: []string{"*"}},
	}
}

// OpenDialog 弹出系统文件选择框，在 goroutine 中读取与解析。
func (st *State) OpenDialog() {
	st.skipStartupRestore = true
	st.ConfirmUnsavedThen(func() {
		go func() {
			paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
				Parent: st.Win, Title: "打开 Docker Compose 配置文件",
				ButtonLabel: "打开", Filters: yamlFilters(),
			})
			if err != nil {
				msg := util.Message(util.WrapError(err, "无法打开文件选择对话框"))
				st.post(func() { st.Notify("error", msg) })
				return
			}
			if len(paths) == 0 || strings.TrimSpace(paths[0]) == "" {
				return
			}
			path := paths[0]
			content, envText, err := readProjectFiles(path)
			if err != nil {
				msg := util.Message(err)
				st.post(func() { st.Notify("error", msg) })
				return
			}
			st.post(func() { st.applyLoaded(path, content, envText) })
		}()
	})
}

// LoadPathAsync 从最近记录或拖拽路径异步加载文件；记录对应文件已丢失时给出可操作的中文提示。
func (st *State) LoadPathAsync(path string) {
	st.skipStartupRestore = true
	st.ConfirmUnsavedThen(func() {
		go func() {
			content, envText, err := readProjectFiles(path)
			if err != nil {
				var biz *util.BizError
				if errors.As(err, &biz) && biz.Code == "FILE_NOT_FOUND" {
					st.post(func() {
						st.Notify("error", "文件不存在："+path)
						st.AskConfirm("找不到该 Compose 文件", "文件可能已被移动、重命名或删除：\n"+path+"\n\n是否同时从「最近打开」列表中移除这条记录？", func() {
							st.RemoveRecent(path)
						})
					})
					return
				}
				msg := util.Message(err)
				st.post(func() { st.Notify("error", msg) })
				return
			}
			st.post(func() { st.applyLoaded(path, content, envText) })
		}()
	})
}

func readProjectFiles(path string) (string, string, error) {
	content, err := readProjectYAML(path)
	if err != nil {
		return "", "", err
	}
	_, envText, _ := service.ReadEnvFile(filepath.Dir(path))
	return content, envText, nil
}

func readProjectYAML(path string) (string, error) {
	content, err := service.ReadComposeFile(path)
	if err != nil {
		return "", err
	}
	if p := service.ParseCompose(content); p.ParseErr != "" {
		return "", util.NewError("YAML_SYNTAX", "无法解析文件："+p.ParseErr, nil)
	}
	return content, nil
}

// ReloadFile reads the current project's configuration from disk.
func (st *State) ReloadFile() {
	path := st.FilePath.Peek()
	if path == "" || st.ReloadingFile.Peek() {
		return
	}
	reload := func() {
		if st.FilePath.Peek() != path {
			return
		}
		currentYAML, currentEnv, draft := st.DocYAML.Peek(), st.EnvContent.Peek(), st.YAMLDraft.Peek()
		savedYAML, savedEnv := st.SavedYAML.Peek(), st.SavedEnv.Peek()
		st.ReloadingFile.Set(true)
		go func() {
			content, err := readProjectYAML(path)
			var envText string
			if err == nil {
				_, envText, err = service.ReadEnvFile(filepath.Dir(path))
			}
			st.post(func() {
				st.ReloadingFile.Set(false)
				if st.FilePath.Peek() != path {
					return
				}
				if err != nil {
					st.Notify("error", "刷新失败："+util.Message(err))
					return
				}
				if st.DocYAML.Peek() != currentYAML || st.EnvContent.Peek() != currentEnv || st.YAMLDraft.Peek() != draft ||
					st.SavedYAML.Peek() != savedYAML || st.SavedEnv.Peek() != savedEnv {
					st.Notify("info", "刷新期间编辑内容已变化，请重新刷新")
					return
				}
				if content != currentYAML || envText != currentEnv || draft != content || st.Dirty.Peek() {
					st.setProjectFiles(path, content, envText, st.SelectedService.Peek())
				}
				st.Notify("ok", "已重新加载 "+filepath.Base(path))
			})
		}()
	}
	if st.YAMLDraft.Peek() != st.DocYAML.Peek() {
		st.AskConfirm("重新加载本地文件？", "刷新会丢弃未保存的编辑和未应用的 YAML 源码草稿。", reload)
		return
	}
	st.ConfirmUnsavedThen(reload)
}

func (st *State) reopenLastProject() {
	if st.Store == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		path, err := st.Store.LastOpenedPath(ctx)
		if err != nil || path == "" {
			return
		}
		content, envText, err := readProjectFiles(path)
		st.post(func() {
			if st.skipStartupRestore || st.FilePath.Peek() != "" || st.Dirty.Peek() || st.YAMLDraft.Peek() != st.DocYAML.Peek() {
				return
			}
			if err != nil {
				st.Notify("warning", "无法恢复上次打开的文件 "+filepath.Base(path)+"："+util.Message(err))
				return
			}
			st.applyLoaded(path, content, envText)
		})
	}()
}

func (st *State) applyLoaded(path, content, envText string) {
	count := st.setProjectFiles(path, content, envText, "")
	st.Router.Replace("/overview")
	st.Notify("ok", "已打开 "+filepath.Base(path)+"，共加载 "+itoa(count)+" 个服务")
	st.persistTouchRecent()
	st.RefreshSnapshots()
}

func (st *State) setProjectFiles(path, content, envText, selection string) int {
	st.FilePath.Set(path)
	st.DocYAML.Set(content)
	st.SavedYAML.Set(content)
	st.EnvContent.Set(envText)
	st.SavedEnv.Set(envText)
	st.EnvPath.Set(filepath.Join(filepath.Dir(path), ".env"))
	st.YAMLDraft.Set(content)
	st.undoStack = nil
	st.redoStack = nil
	st.syncUndoFlags()
	p := service.ParseCompose(content)
	name := p.Name
	if name == "" {
		name = strings.TrimSuffix(strings.TrimSuffix(filepath.Base(path), ".yaml"), ".yml")
	}
	st.ProjectName.Set(util.ComposeProjectName(name))
	if _, ok := service.FindService(p, selection); !ok {
		selection = ""
		if len(p.Services) > 0 {
			selection = p.Services[0].Name
		}
	}
	st.SelectedService.Set(selection)
	st.FormVersion.Update(func(v int) int { return v + 1 })
	return len(p.Services)
}

// Save 保存当前配置；未命名项目自动弹出另存对话框。
func (st *State) Save() { st.save(false) }

// SaveAs 弹出另存为对话框保存配置。
func (st *State) SaveAs() { st.save(true) }

func (st *State) save(pickPath bool) {
	st.skipStartupRestore = true
	go func() {
		path := st.FilePath.Peek()
		if path == "" || pickPath {
			defaultName := st.ProjectName.Peek()
			if defaultName == "" {
				defaultName = "compose"
			}
			picked, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
				Parent: st.Win, Title: "保存 Compose 配置文件",
				ButtonLabel: "保存", DefaultPath: filepath.Join(st.projectDir(), defaultName+".yml"),
				Filters: yamlFilters(),
			})
			if err != nil {
				msg := util.Message(util.WrapError(err, "无法打开保存对话框"))
				st.post(func() { st.Notify("error", msg) })
				return
			}
			if picked == "" {
				return
			}
			path = picked
			ext := strings.ToLower(filepath.Ext(path))
			if ext != ".yml" && ext != ".yaml" {
				path += ".yaml"
			}
		}
		yamlText := st.DocYAML.Peek()
		envText := st.EnvContent.Peek()
		p := service.ParseCompose(yamlText)
		if p.ParseErr != "" {
			msg := "YAML 存在语法错误，无法保存：" + p.ParseErr
			st.post(func() { st.Notify("error", msg) })
			return
		}
		if err := service.WriteComposeAtomic(path, yamlText); err != nil {
			msg := util.Message(err)
			st.post(func() { st.Notify("error", msg) })
			return
		}
		if strings.TrimSpace(envText) != "" || st.SavedEnv.Peek() != "" {
			if err := service.WriteEnvAtomic(filepath.Join(filepath.Dir(path), ".env"), envText); err != nil {
				msg := "配置文件已保存，但 .env 写入失败：" + util.Message(err)
				st.post(func() { st.Notify("warning", msg) })
			}
		}
		name := st.ProjectName.Peek()
		if name == "" {
			name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if st.Store != nil {
			if st.AutoSnapshot.Peek() {
				_ = st.Store.SaveSnapshotWithRecent(ctx, model.Snapshot{
					ProjectKey: util.ProjectKey(path, name), Label: "保存快照", Note: "保存到磁盘时自动记录",
					YAML: yamlText, Env: envText, ServiceCount: len(p.Services),
				}, path, filepath.Base(path))
			} else {
				_ = st.Store.TouchRecent(ctx, path, filepath.Base(path), len(p.Services))
			}
		}
		st.post(func() {
			st.FilePath.Set(path)
			st.SavedYAML.Set(yamlText)
			st.SavedEnv.Set(envText)
			st.EnvPath.Set(filepath.Join(filepath.Dir(path), ".env"))
			st.Notify("ok", "配置已安全保存到 "+filepath.Base(path)+"（覆盖前自动生成 .bak 备份）")
			st.RefreshRecents()
			st.RefreshSnapshots()
		})
	}()
}

// NewBlankProject 新建空白 Compose 项目。
func (st *State) NewBlankProject() {
	st.ConfirmUnsavedThen(func() {
		content := "name: my-project\n\nservices:\n  web:\n    image: nginx:1.27-alpine\n    restart: unless-stopped\n    ports:\n      - \"80:80\"\n"
		st.loadUntitled(content, "", "已新建空白 Compose 项目，保存后选择存储位置")
	})
}

// NewFromTemplate 使用模板创建新项目。
func (st *State) NewFromTemplate(t model.Template) {
	st.ConfirmUnsavedThen(func() {
		p := service.ParseCompose(t.YAML)
		st.loadUntitled(t.YAML, "", "已从模板「"+t.Name+"」创建项目，共 "+itoa(len(p.Services))+" 个服务，请保存到目标目录")
	})
}

func (st *State) loadUntitled(content, envText, msg string) {
	p := service.ParseCompose(content)
	name := p.Name
	if name == "" {
		name = "my-project"
	}
	st.FilePath.Set("")
	st.DocYAML.Set(content)
	st.SavedYAML.Set("") // 新模板尚未落盘，标记为未保存
	st.EnvContent.Set(envText)
	st.SavedEnv.Set(envText)
	st.EnvPath.Set("")
	st.YAMLDraft.Set(content)
	st.ProjectName.Set(util.ComposeProjectName(name))
	st.undoStack = nil
	st.redoStack = nil
	st.syncUndoFlags()
	if len(p.Services) > 0 {
		st.SelectedService.Set(p.Services[0].Name)
	} else {
		st.SelectedService.Set("")
	}
	st.FormVersion.Update(func(v int) int { return v + 1 })
	st.Router.Push("/overview")
	st.Notify("info", msg)
}

// HandleDroppedFiles 处理从系统拖入的 Compose 文件。
func (st *State) HandleDroppedFiles(files []string) {
	for _, f := range files {
		ext := strings.ToLower(filepath.Ext(f))
		if ext == ".yml" || ext == ".yaml" {
			st.LoadPathAsync(f)
			return
		}
	}
	if len(files) > 0 {
		st.Notify("warning", "请拖入 .yml 或 .yaml 格式的 Compose 文件")
	}
}

func (st *State) syncUndoFlags() {
	st.CanUndo.Set(len(st.undoStack) > 0)
	st.CanRedo.Set(len(st.redoStack) > 0)
}

func (st *State) pushUndo(prev string) {
	if len(st.undoStack) == 0 || st.undoStack[len(st.undoStack)-1] != prev {
		st.undoStack = append(st.undoStack, prev)
		if len(st.undoStack) > 60 {
			st.undoStack = st.undoStack[1:]
		}
	}
	st.redoStack = nil
	st.syncUndoFlags()
}

// Undo 撤销上一次已应用的修改。
func (st *State) Undo() {
	if len(st.undoStack) == 0 {
		return
	}
	n := len(st.undoStack) - 1
	prev := st.undoStack[n]
	st.undoStack = st.undoStack[:n]
	st.redoStack = append(st.redoStack, st.DocYAML.Peek())
	st.setYAMLAfterHistory(prev)
	st.Notify("info", "已撤销上一步修改")
}

// Redo 重做已撤销的修改。
func (st *State) Redo() {
	if len(st.redoStack) == 0 {
		return
	}
	n := len(st.redoStack) - 1
	next := st.redoStack[n]
	st.redoStack = st.redoStack[:n]
	st.undoStack = append(st.undoStack, st.DocYAML.Peek())
	st.setYAMLAfterHistory(next)
	st.Notify("info", "已重做修改")
}

func (st *State) setYAMLAfterHistory(y string) {
	st.DocYAML.Set(y)
	st.YAMLDraft.Set(y)
	p := service.ParseCompose(y)
	st.ProjectName.Set(util.ComposeProjectName(service.ProjectNames(p, st.projectDir())))
	found := false
	for _, s := range p.Services {
		if s.Name == st.SelectedService.Peek() {
			found = true
			break
		}
	}
	if !found {
		if len(p.Services) > 0 {
			st.SelectedService.Set(p.Services[0].Name)
		} else {
			st.SelectedService.Set("")
		}
	}
	st.FormVersion.Update(func(v int) int { return v + 1 })
	st.syncUndoFlags()
}

func itoa(n int) string { return strconv.Itoa(n) }
