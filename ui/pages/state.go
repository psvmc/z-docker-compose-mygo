// Package pages 实现 ZCompose 的页面视图与响应式状态管理。
package pages

import (
	"context"
	"path/filepath"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"compose-studio/model"
	"compose-studio/repository"
	"compose-studio/service"
	"compose-studio/util"
)

const starterYAML = `name: demo-workspace

services:
  gateway:
    image: nginx:1.27-alpine
    restart: unless-stopped
    ports:
      - "8080:80"
    depends_on:
      api:
        condition: service_started
    networks: [app-net]

  api:
    image: ghcr.io/example/api:latest
    restart: unless-stopped
    environment:
      APP_ENV: production
      DATABASE_URL: postgresql://postgres:${DB_PASSWORD:-secret}@db:5432/appdb
      REDIS_URL: redis://redis:6379/0
    ports:
      - "3000:3000"
    depends_on:
      - db
      - redis
    networks: [app-net]

  db:
    image: postgres:16-alpine
    restart: unless-stopped
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: ${DB_PASSWORD:-secret}
      POSTGRES_DB: appdb
    volumes:
      - pgdata:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 10s
      timeout: 5s
      retries: 5
    networks: [app-net]

  redis:
    image: redis:7-alpine
    restart: unless-stopped
    volumes:
      - redisdata:/data
    networks: [app-net]

networks:
  app-net:
    driver: bridge

volumes:
  pgdata:
  redisdata:
`

// State 保存跨页面共享的信号、路由、撤销栈与本地服务入口。
type State struct {
	Store *repository.Store
	Win   *mygo.Window
	C     *ui.Context

	Router *ui.Router

	DocYAML       *ui.Signal[string]
	SavedYAML     *ui.Signal[string]
	EnvContent    *ui.Signal[string]
	SavedEnv      *ui.Signal[string]
	EnvPath       *ui.Signal[string]
	FilePath      *ui.Signal[string]
	ReloadingFile *ui.Signal[bool]
	ProjectName   *ui.Signal[string]
	YAMLDraft     *ui.Signal[string]
	FormVersion   *ui.Signal[int]

	SelectedService *ui.Signal[string]
	ServiceSearch   *ui.Signal[string]
	ViewMode        *ui.Signal[int]

	Message *ui.Signal[string]
	Tone    *ui.Signal[string]

	Recents         *ui.Signal[[]model.RecentProject]
	Snapshots       *ui.Signal[[]model.Snapshot]
	CustomTemplates *ui.Signal[[]model.CustomTemplate]

	AutoSnapshot   *ui.Signal[bool]
	ConfirmDown    *ui.Signal[bool]
	DefaultRestart *ui.Signal[string]

	// 对话框开关与草稿
	NewServiceOpen   *ui.Signal[bool]
	NewSvcName       *ui.Signal[string]
	NewSvcImage      *ui.Signal[string]
	DuplicateOpen    *ui.Signal[bool]
	DuplicateName    *ui.Signal[string]
	SnapshotOpen     *ui.Signal[bool]
	SnapshotLabel    *ui.Signal[string]
	SnapshotNote     *ui.Signal[string]
	TemplateSaveOpen *ui.Signal[bool]
	TplName          *ui.Signal[string]
	TplDesc          *ui.Signal[string]
	PreviewTemplate  *ui.Signal[*model.Template]
	ConfirmOpen      *ui.Signal[bool]
	ConfirmTitle     *ui.Signal[string]
	ConfirmMsg       *ui.Signal[string]
	CompareOpen      *ui.Signal[bool]
	CompareText      *ui.Signal[string]
	DropHover        *ui.Signal[bool]
	RecentOpen       *ui.Signal[bool]
	RecentFilter     *ui.Signal[string]

	// Docker 运维状态
	DockerEnv     *ui.Signal[service.DockerEnv]
	DockerRunning *ui.Signal[bool]
	DockerAction  *ui.Signal[string]
	DockerOutput  *ui.Signal[string]

	// 派生缓存（在 RootView 中惰性创建一次）
	Project      *ui.Memo[model.Project]
	Diagnostics  *ui.Memo[[]model.Diagnostic]
	ErrorCount   *ui.Memo[int]
	WarnCount    *ui.Memo[int]
	ServiceCount *ui.Memo[int]
	PortCount    *ui.Memo[int]
	VolumeCount  *ui.Memo[int]
	DepCount     *ui.Memo[int]
	Dirty        *ui.Memo[bool]
	FileTitle    *ui.Memo[string]

	undoStack []string
	redoStack []string
	CanUndo   *ui.Signal[bool]
	CanRedo   *ui.Signal[bool]

	pendingConfirm     func()
	skipStartupRestore bool
	allowClose         bool
	confirmDestructive bool
	dockerCancel       context.CancelFunc
	memoOnce           sync.Once
}

// NewState 创建初始应用状态；初始加载一份可编辑的四服务演示草稿。
func NewState(store *repository.Store) *State {
	return &State{
		Store:            store,
		Router:           ui.NewRouter("/overview"),
		DocYAML:          ui.NewSignal(starterYAML),
		SavedYAML:        ui.NewSignal(starterYAML),
		EnvContent:       ui.NewSignal("DB_PASSWORD=local_dev_password\n"),
		SavedEnv:         ui.NewSignal("DB_PASSWORD=local_dev_password\n"),
		EnvPath:          ui.NewSignal(""),
		FilePath:         ui.NewSignal(""),
		ReloadingFile:    ui.NewSignal(false),
		ProjectName:      ui.NewSignal("demo-workspace"),
		YAMLDraft:        ui.NewSignal(starterYAML),
		FormVersion:      ui.NewSignal(0),
		SelectedService:  ui.NewSignal("gateway"),
		ServiceSearch:    ui.NewSignal(""),
		ViewMode:         ui.NewSignal(0),
		Message:          ui.NewSignal(""),
		Tone:             ui.NewSignal("info"),
		Recents:          ui.NewSignalFunc([]model.RecentProject{}, nil),
		Snapshots:        ui.NewSignalFunc([]model.Snapshot{}, nil),
		CustomTemplates:  ui.NewSignalFunc([]model.CustomTemplate{}, nil),
		AutoSnapshot:     ui.NewSignal(true),
		ConfirmDown:      ui.NewSignal(true),
		DefaultRestart:   ui.NewSignal("unless-stopped"),
		NewServiceOpen:   ui.NewSignal(false),
		NewSvcName:       ui.NewSignal(""),
		NewSvcImage:      ui.NewSignal("nginx:1.27-alpine"),
		DuplicateOpen:    ui.NewSignal(false),
		DuplicateName:    ui.NewSignal(""),
		SnapshotOpen:     ui.NewSignal(false),
		SnapshotLabel:    ui.NewSignal(""),
		SnapshotNote:     ui.NewSignal(""),
		TemplateSaveOpen: ui.NewSignal(false),
		TplName:          ui.NewSignal(""),
		TplDesc:          ui.NewSignal(""),
		PreviewTemplate:  ui.NewSignal[*model.Template](nil),
		ConfirmOpen:      ui.NewSignal(false),
		ConfirmTitle:     ui.NewSignal(""),
		ConfirmMsg:       ui.NewSignal(""),
		CompareOpen:      ui.NewSignal(false),
		CompareText:      ui.NewSignal(""),
		DropHover:        ui.NewSignal(false),
		RecentOpen:       ui.NewSignal(false),
		RecentFilter:     ui.NewSignal(""),
		DockerEnv:        ui.NewSignal(service.DockerEnv{}),
		DockerRunning:    ui.NewSignal(false),
		DockerAction:     ui.NewSignal(""),
		DockerOutput:     ui.NewSignal("准备就绪。执行 Docker Compose 操作后，实时输出会显示在这里。"),
		CanUndo:          ui.NewSignal(false),
		CanRedo:          ui.NewSignal(false),
	}
}

func (st *State) initDerived() {
	st.memoOnce.Do(func() {
		st.Project = ui.NewMemoFunc(func() model.Project { return service.ParseCompose(st.DocYAML.Get()) }, nil)
		st.Diagnostics = ui.NewMemoFunc(func() []model.Diagnostic {
			_, d := service.ValidateComposeWithEnv(st.DocYAML.Get(), service.ParseEnv(st.EnvContent.Get()))
			return d
		}, nil)
		st.ErrorCount = ui.NewMemo(func() int { return countSeverity(st.Diagnostics.Get(), "error") })
		st.WarnCount = ui.NewMemo(func() int { return countSeverity(st.Diagnostics.Get(), "warning") })
		st.ServiceCount = ui.NewMemo(func() int { return len(st.Project.Get().Services) })
		st.PortCount = ui.NewMemo(func() int {
			n := 0
			for _, s := range st.Project.Get().Services {
				n += len(s.Ports)
			}
			return n
		})
		st.VolumeCount = ui.NewMemo(func() int {
			n := 0
			for _, s := range st.Project.Get().Services {
				n += len(s.Volumes)
			}
			return n
		})
		st.DepCount = ui.NewMemo(func() int {
			n := 0
			for _, s := range st.Project.Get().Services {
				n += len(s.DependsOn)
			}
			return n
		})
		st.Dirty = ui.NewMemo(func() bool {
			return st.DocYAML.Get() != st.SavedYAML.Get() || st.EnvContent.Get() != st.SavedEnv.Get()
		})
		st.FileTitle = ui.NewMemo(func() string {
			if p := st.FilePath.Get(); p != "" {
				return filepath.Base(p)
			}
			if name := st.ProjectName.Get(); name != "" {
				return name + "（未保存文件）"
			}
			return "未命名项目"
		})
	})
}

func countSeverity(list []model.Diagnostic, sev string) int {
	n := 0
	for _, d := range list {
		if d.Severity == sev {
			n++
		}
	}
	return n
}

// Init 在界面创建后绑定上下文与窗口，并异步读取本地数据。
func (st *State) Init(c *ui.Context, win *mygo.Window) {
	st.C = c
	st.Win = win
	st.BindWindowCloseGuard()
	st.RefreshLocalData()
	st.reopenLastProject()
	st.CheckDockerAsync()
}

func (st *State) BindWindowCloseGuard() {
	if st.Win == nil {
		return
	}
	st.Win.OnClose(func(e *mygo.CloseEvent) {
		if st.allowClose || st.Dirty == nil || !st.Dirty.Peek() {
			return
		}
		e.PreventDefault()
		st.AskConfirm("退出前放弃未保存更改？", "当前配置尚未保存到磁盘，直接退出会丢失这些修改。", func() {
			st.allowClose = true
			if st.Win != nil {
				st.Win.Close()
			}
		})
	})
}

// Notify 在主线程显示中文提示、写入状态条并通过 Toast 播报。
func (st *State) Notify(tone, text string) {
	if text == "" {
		return
	}
	st.Tone.Set(tone)
	st.Message.Set(text)
	if st.C != nil {
		st.C.Toast(text)
		st.C.After(6*time.Second, func() {
			if st.Message.Peek() == text {
				st.Message.Set("")
			}
		})
	}
}

func (st *State) post(fn func()) {
	if st.C != nil {
		st.C.Post(fn)
	}
}

// AskConfirm 打开可复用的确认对话框（默认焦点在“取消”，防误触）。
func (st *State) AskConfirm(title, message string, action func()) {
	st.ConfirmTitle.Set(title)
	st.ConfirmMsg.Set(message)
	st.pendingConfirm = action
	st.ConfirmOpen.Set(true)
}

// ConfirmUnsavedThen 在存在未保存修改时先请求确认，再执行后续操作。
func (st *State) ConfirmUnsavedThen(next func()) {
	if st.Dirty == nil || !st.Dirty.Peek() {
		next()
		return
	}
	st.AskConfirm("当前有未保存的更改", "继续此操作将丢弃当前未保存的编辑内容，建议先点击“保存”。", next)
}

func (st *State) projectKey() string {
	name := ""
	if st.Project != nil {
		name = st.Project.Peek().Name
	} else {
		name = st.ProjectName.Peek()
	}
	return util.ProjectKey(st.FilePath.Peek(), name)
}

func (st *State) projectDir() string {
	if p := st.FilePath.Peek(); p != "" {
		return filepath.Dir(p)
	}
	return ""
}
