package main

import (
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"compose-studio/model"
	"compose-studio/ui/pages"
)

func TestVersionMatchesConfig(t *testing.T) {
	data, err := os.ReadFile("mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Name    string `json:"name"`
		Version string `json:"version"`
		Out     string `json:"out"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Version != Version {
		t.Fatalf("version.go=%s 与 mygo.json=%s 不一致", Version, cfg.Version)
	}
	if cfg.Out != "dist" {
		t.Fatalf("mygo.json out 应为 dist，实际为 %s", cfg.Out)
	}
	if Title != AppName+" v"+Version {
		t.Fatalf("窗口标题格式错误：%q", Title)
	}
}

func TestAppShellRoutesAndAccessibility(t *testing.T) {
	st := pages.NewState(nil)
	tt := ui.NewTester(func() { pages.RootView(st, Title, nil) }, 1440, 900)
	tt.UseScreenReader()
	tt.Advance(500 * time.Millisecond)

	routes := []struct{ path, want string }{
		{"/overview", "服务总数"},
		{"/services", "基础与镜像"},
		{"/topology", "服务依赖拓扑"},
		{"/resources", "网络、数据卷与变量"},
		{"/yaml", "compose.yaml"},
		{"/validate", "静态配置诊断"},
		{"/templates", "模板中心"},
		{"/history", "创建手动快照"},
		{"/settings", "快捷键与效率技巧"},
	}
	for _, tc := range routes {
		st.Router.Push(tc.path)
		tt.Advance(time.Second)
		if !tt.HasText(tc.want) {
			t.Errorf("路由 %s 缺少预期文本 %q，当前文本片段: %v", tc.path, tc.want, firstN(tt.Texts(), 12))
		}
		if _, ok := tt.AccessByRole(ui.RoleStatus, ""); !ok {
			t.Errorf("路由 %s 下缺少无障碍 RoleStatus 状态播报节点", tc.path)
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("存在视图主体一次性读取的信号（UnTracked）: %v", u)
	}
	if s := tt.StaticEffects(); len(s) > 0 {
		t.Errorf("存在不读取信号的静态 Watch/Effect: %v", s)
	}

	// 深色模式切换不应产生 panic 或未追踪读取。
	tt.SetDark(true)
	tt.Advance(300 * time.Millisecond)
	st.Router.Replace("/overview")
	tt.Advance(time.Second)
	if !tt.HasText("服务总数") {
		t.Error("深色模式概览页渲染异常")
	}
}

func TestServiceEditorInteractiveFlow(t *testing.T) {
	st := pages.NewState(nil)
	tt := ui.NewTester(func() { pages.RootView(st, Title, nil) }, 1440, 900)
	st.Router.Replace("/services")
	tt.Advance(time.Second)

	if err := tt.Click("端口与网络"); err != nil {
		t.Fatalf("点击端口与网络标签失败: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("端口映射 ports") {
		t.Errorf("端口与网络面板未显示，当前文本: %v", firstN(tt.Texts(), 25))
	}

	if err := tt.Click("环境变量"); err != nil {
		t.Fatalf("点击环境变量标签失败: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("环境变量 environment") {
		t.Errorf("环境变量面板未显示")
	}

	before := st.ServiceCount.Peek()
	st.NewSvcName.Set("worker")
	st.NewSvcImage.Set("alpine:3.20")
	st.CreateService()
	tt.Advance(time.Second)
	if st.ServiceCount.Peek() != before+1 {
		t.Fatalf("新建服务后服务数应为 %d，实际 %d", before+1, st.ServiceCount.Peek())
	}
	st.Undo()
	if st.ServiceCount.Peek() != before {
		t.Fatalf("撤销后服务数应恢复为 %d，实际 %d", before, st.ServiceCount.Peek())
	}
	st.Redo()
	if st.ServiceCount.Peek() != before+1 {
		t.Fatalf("重做后服务数应为 %d，实际 %d", before+1, st.ServiceCount.Peek())
	}

	st.Router.Push("/yaml")
	tt.Advance(time.Second)
	if err := tt.Click("复制 YAML"); err != nil {
		t.Fatalf("点击复制 YAML 失败: %v", err)
	}
	if got := tt.Clipboard(); got == "" {
		t.Error("复制 YAML 后剪贴板为空")
	}
}

func TestRenderScreenshotsForQA(t *testing.T) {
	dir := os.Getenv("COMPOSE_STUDIO_SHOT_DIR")
	if dir == "" {
		t.Skip("未设置 COMPOSE_STUDIO_SHOT_DIR，跳过截图输出")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		path string
		dark bool
	}{
		{"overview-light", "/overview", false},
		{"overview-dark", "/overview", true},
		{"services-light", "/services", false},
		{"services-dark", "/services", true},
		{"topology-light", "/topology", false},
		{"templates-light", "/templates", false},
	}
	for _, tc := range cases {
		st := pages.NewState(nil)
		st.Router.Replace(tc.path)
		tt := ui.NewTesterWith(func() { pages.RootView(st, Title, nil) }, 1440, 900, ui.TesterOptions{Dark: tc.dark})
		tt.Advance(time.Second)
		f, err := os.Create(filepath.Join(dir, tc.name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			f.Close()
			t.Fatal(err)
		}
		f.Close()
	}
}

func TestRecentOpenDialogUI(t *testing.T) {
	tmpCompose := filepath.Join(t.TempDir(), "docker-compose.yml")
	if err := os.WriteFile(tmpCompose, []byte("services:\n  web:\n    image: nginx\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	st := pages.NewState(nil)
	st.Recents.Set([]model.RecentProject{
		{Path: tmpCompose, Name: "my-api-stack", ServiceCount: 4, LastOpened: time.Now()},
	})
	tt := ui.NewTester(func() { pages.RootView(st, Title, nil) }, 1440, 900)
	tt.Advance(time.Second)

	bOpen, ok1 := tt.Find("打开文件")
	bRecent, ok2 := tt.Find("最近打开")
	if !ok1 || !ok2 {
		t.Fatalf("未找到「打开文件」或「最近打开」按钮: ok1=%v ok2=%v", ok1, ok2)
	}
	if bRecent.X < bOpen.X+bOpen.W-1 || bRecent.Y-bOpen.Y > 4 || bOpen.Y-bRecent.Y > 4 {
		t.Errorf("「最近打开」按钮应紧挨「打开文件」右侧同一行: open=%+v recent=%+v", bOpen, bRecent)
	}

	if err := tt.Click("最近打开"); err != nil {
		t.Fatalf("点击最近打开按钮失败: %v", err)
	}
	tt.Advance(time.Second)
	if !st.RecentOpen.Peek() {
		t.Fatal("点击后最近打开模态框应处于打开状态")
	}
	info, ok := tt.AccessByRole(ui.RoleDialog, "最近打开的历史记录")
	if !ok {
		t.Fatalf("未找到居中模态对话框的无障碍 RoleDialog 节点")
	}
	if info.Bounds.W < 500 || info.Bounds.X < 200 || info.Bounds.X+info.Bounds.W > 1440 {
		t.Errorf("对话框应居中显示在窗口内: bounds=%+v", info.Bounds)
	}
	if !tt.HasText("my-api-stack") || !tt.HasText(tmpCompose) {
		t.Errorf("对话框中未完整显示历史记录信息，当前文本: %v", tt.Texts())
	}

	// 点击记录行应关闭模态框并进入异步加载流程
	if err := tt.Click("打开项目 my-api-stack"); err != nil {
		t.Fatalf("点击历史记录行失败: %v", err)
	}
	if st.RecentOpen.Peek() {
		t.Error("点击历史记录后模态框应立即关闭")
	}

	// 再次打开并按 Escape 关闭
	_ = tt.Click("最近打开")
	tt.Advance(500 * time.Millisecond)
	if !st.RecentOpen.Peek() {
		t.Fatal("再次点击最近打开应重新打开模态框")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if st.RecentOpen.Peek() {
		t.Error("按 Escape 后模态框应关闭")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("模态框存在未追踪读取: %v", u)
	}
}

func firstN(in []string, n int) []string {
	if len(in) <= n {
		return in
	}
	return in[:n]
}
