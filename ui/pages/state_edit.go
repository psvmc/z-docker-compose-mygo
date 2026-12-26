package pages

import (
	"path/filepath"
	"strings"

	"compose-studio/model"
	"compose-studio/service"
	"compose-studio/util"
)

// SelectService 切换当前编辑的服务并重置表单草稿。
func (st *State) SelectService(name string) {
	if st.SelectedService.Peek() != name {
		st.SelectedService.Set(name)
		st.FormVersion.Update(func(v int) int { return v + 1 })
	}
}

// GoService 选中服务并跳转到服务编排页。
func (st *State) GoService(name string) {
	st.SelectService(name)
	if st.Router.Path() != "/services" {
		st.Router.Push("/services")
	}
}

func (st *State) applyYAML(newYAML, okMsg string, selectSvc string) {
	prev := st.DocYAML.Peek()
	if newYAML == prev {
		if selectSvc != "" {
			st.SelectService(selectSvc)
		}
		if okMsg != "" {
			st.Notify("info", "配置没有变化")
		}
		return
	}
	st.pushUndo(prev)
	st.DocYAML.Set(newYAML)
	if st.YAMLDraft.Peek() == prev {
		st.YAMLDraft.Set(newYAML)
	}
	p := service.ParseCompose(newYAML)
	st.ProjectName.Set(util.ComposeProjectName(service.ProjectNames(p, st.projectDir())))
	if selectSvc != "" {
		st.SelectedService.Set(selectSvc)
	}
	st.FormVersion.Update(func(v int) int { return v + 1 })
	if okMsg != "" {
		st.Notify("ok", okMsg)
	}
}

func (st *State) mutateYAML(okMsg, selectSvc string, fn func(string) (string, error)) {
	next, err := fn(st.DocYAML.Peek())
	if err != nil {
		st.Notify("error", util.Message(err))
		return
	}
	st.applyYAML(next, okMsg, selectSvc)
}

// CreateService 从对话框草稿创建新服务。
func (st *State) CreateService() {
	name := strings.TrimSpace(st.NewSvcName.Peek())
	image := strings.TrimSpace(st.NewSvcImage.Peek())
	okMsg := "已添加服务 " + name
	next, err := service.AddService(st.DocYAML.Peek(), name, image)
	if err != nil {
		st.Notify("error", util.Message(err))
		return
	}
	st.NewServiceOpen.Set(false)
	st.NewSvcName.Set("")
	st.applyYAML(next, okMsg, name)
	st.Router.Push("/services")
}

// OpenDuplicateDialog 为当前选中的服务打开复制对话框。
func (st *State) OpenDuplicateDialog(name string) {
	p := service.ParseCompose(st.DocYAML.Peek())
	base := service.SuggestServiceName(p, name+"-copy")
	st.DuplicateName.Set(base)
	st.DuplicateOpen.Set(true)
}

// DuplicateSelected 复制指定服务。
func (st *State) DuplicateSelected(srcName string) {
	newName := strings.TrimSpace(st.DuplicateName.Peek())
	next, err := service.DuplicateService(st.DocYAML.Peek(), srcName, newName)
	if err != nil {
		st.Notify("error", util.Message(err))
		return
	}
	st.DuplicateOpen.Set(false)
	st.applyYAML(next, "已复制服务为 "+newName+"，请注意调整冲突端口", newName)
}

// RequestDeleteService 弹出确认后删除服务及其依赖引用。
func (st *State) RequestDeleteService(name string) {
	st.AskConfirm("删除服务“"+name+"”？",
		"将从 Compose 配置中移除该服务，并清理其他服务对它的 depends_on 引用。磁盘数据卷不会被删除。", func() {
			next, err := service.RemoveService(st.DocYAML.Peek(), name)
			if err != nil {
				st.Notify("error", util.Message(err))
				return
			}
			p := service.ParseCompose(next)
			sel := ""
			if len(p.Services) > 0 {
				sel = p.Services[0].Name
			}
			st.applyYAML(next, "已删除服务 "+name, sel)
		})
}

// SaveBasicDraft 保存基础信息表单。
func (st *State) SaveBasicDraft(srcName string, d model.BasicDraft) {
	d.NewName = strings.TrimSpace(d.NewName)
	target := srcName
	if d.NewName != "" {
		target = d.NewName
	}
	st.mutateYAML("服务基础配置已更新", target, func(src string) (string, error) {
		return service.UpdateBasic(src, srcName, d)
	})
}

func (st *State) SaveHealth(svcName string, hc model.Healthcheck) {
	st.mutateYAML("健康检查配置已更新", svcName, func(src string) (string, error) {
		return service.UpdateHealth(src, svcName, hc)
	})
}

func (st *State) SaveResources(svcName string, d model.ResourceDraft) {
	st.mutateYAML("部署资源与日志配置已更新", svcName, func(src string) (string, error) {
		return service.UpdateResources(src, svcName, d)
	})
}

func (st *State) SaveStringList(svcName, field string, items []string) error {
	next, err := service.SetServiceList(st.DocYAML.Peek(), svcName, field, items)
	if err != nil {
		return err
	}
	st.applyYAML(next, listFieldChinese(field)+"已保存", svcName)
	return nil
}

func (st *State) SaveKV(svcName, field string, items []model.KV) error {
	next, err := service.SetServiceKV(st.DocYAML.Peek(), svcName, field, items)
	if err != nil {
		return err
	}
	st.applyYAML(next, listFieldChinese(field)+"已保存", svcName)
	return nil
}

func listFieldChinese(field string) string {
	switch field {
	case "ports":
		return "端口映射"
	case "environment":
		return "环境变量"
	case "volumes":
		return "存储挂载"
	case "networks":
		return "网络配置"
	case "depends_on":
		return "服务依赖"
	case "labels":
		return "标签"
	case "expose":
		return "暴露端口"
	case "extra_hosts":
		return "Hosts 映射"
	default:
		return "配置项"
	}
}

// SaveProjectName 修改 Compose 顶层 name 字段。
func (st *State) SaveProjectName(raw string) {
	next, err := service.SetProjectName(st.DocYAML.Peek(), raw)
	if err != nil {
		st.Notify("error", util.Message(err))
		return
	}
	st.applyYAML(next, "项目名称已更新（将作为 Docker Compose 项目前缀）", "")
}

// SaveTopResource 保存顶层网络或数据卷。
func (st *State) SaveTopResource(kind, name, driver string, external, internal bool) {
	label := "数据卷"
	if kind == "networks" {
		label = "网络"
	}
	st.mutateYAML(label+"「"+strings.TrimSpace(name)+"」已保存", "", func(src string) (string, error) {
		return service.SetTopLevelResource(src, kind, name, driver, external, internal)
	})
}

// RemoveTopResource 删除顶层资源（引用未解除时显示中文原因）。
func (st *State) RemoveTopResource(kind, name string) {
	label := "数据卷"
	if kind == "networks" {
		label = "网络"
	}
	st.AskConfirm("删除"+label+"“"+name+"”？", "将删除顶层资源定义；若仍有服务引用它，系统会阻止本次删除以保护配置。", func() {
		st.mutateYAML(label+"已删除", "", func(src string) (string, error) {
			return service.RemoveTopLevelResource(src, kind, name)
		})
	})
}

// SaveEnvToDisk 保存 .env 文件到 Compose 文件所在目录。
func (st *State) SaveEnvToDisk() {
	dir := st.projectDir()
	if dir == "" {
		st.Notify("warning", "当前项目尚未保存到磁盘，请先点击「保存」选择 Compose 文件位置")
		return
	}
	envText := st.EnvContent.Peek()
	path := st.EnvPath.Peek()
	if path == "" {
		path = filepath.Join(dir, ".env")
	}
	go func() {
		err := service.WriteEnvAtomic(path, envText)
		st.post(func() {
			if err != nil {
				st.Notify("error", util.Message(err))
				return
			}
			st.SavedEnv.Set(envText)
			st.EnvPath.Set(path)
			st.Notify("ok", ".env 文件已保存，其中的变量将参与 ${VAR} 插值")
		})
	}()
}

// ApplyYAMLDraft 应用源码页编辑后的 YAML。
func (st *State) ApplyYAMLDraft() {
	draft := st.YAMLDraft.Peek()
	p := service.ParseCompose(draft)
	if p.ParseErr != "" {
		st.Notify("error", "YAML 解析失败："+p.ParseErr)
		return
	}
	st.mutateYAML("已应用 YAML 源码修改", st.SelectedService.Peek(), func(string) (string, error) {
		return service.FormatYAML(draft)
	})
}

// FormatYAMLDraft 格式化源码编辑区内容（不改变当前文档，需再点应用）。
func (st *State) FormatYAMLDraft() {
	formatted, err := service.FormatYAML(st.YAMLDraft.Peek())
	if err != nil {
		st.Notify("error", util.Message(err))
		return
	}
	st.YAMLDraft.Set(formatted)
	st.Notify("info", "源码已按两空格缩进规范化，点击「应用源码」生效")
}

// SyncYAMLDraft 将当前文档同步到源码编辑区。
func (st *State) SyncYAMLDraft() {
	st.YAMLDraft.Set(st.DocYAML.Peek())
	st.Notify("info", "已从当前图形配置刷新源码")
}

// CopyYAML 复制完整 YAML 到系统剪贴板。
func (st *State) CopyYAML() {
	if st.C != nil {
		st.C.WriteClipboard(st.DocYAML.Peek())
	}
	st.Notify("ok", "完整 YAML 配置已复制到剪贴板")
}
