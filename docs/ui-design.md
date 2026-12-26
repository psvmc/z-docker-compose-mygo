# ZCompose UI 与工程设计规范

本文档定义 **ZCompose**（Docker Compose 可视化编排桌面客户端）在视觉设计、交互、无障碍、响应式状态与代码组织上必须遵守的规范。新增页面、组件或修改现有界面时均应遵循本文档，并通过 `go tool mygo vet` 与 UI 自动化测试验证。

## 1. 技术底座硬约束

- **原生 GPU 界面**：只使用 MyGo 原生 UI（`github.com/egoist/mygo/ui`）与样式包（`github.com/egoist/mygo/style`，统一别名导入为 `s`），视图全部用纯 Go 编写，由 GPU 绘制。
- **禁止 Web 前端技术栈**：不使用 WebView，不生成 HTML / CSS / JavaScript / TypeScript，不引入 Node.js / Bun / Vite 依赖。`mygo.json` 的 `linux.webview` 固定为 `false`。
- **Go 与 cgo 约束**：Go 版本 `>= 1.27`；桌面端不使用 cgo，不依赖 C/C++ 编译工具链。
- **本地数据库**：只使用 MyGo 官方 SQLite 插件（`github.com/egoist/mygo/plugins/sqlite`，预编译原生模块），所有 SQL 使用参数化 `?` 绑定，多步写入放在 `TransactionFunc` 事务内。
- **中文日志**：Windows 启动时必须调用 `util.InitConsole()` 将控制台代码页切换为 UTF-8（CP 65001），脚本执行 `chcp 65001`，杜绝中文日志乱码。

## 2. 视觉风格定位与色彩

- **风格关键词**：小清新、清爽通透、商业级客户端品质、薄荷青（Teal）主色、柔和冷灰底色、细描边与轻阴影，避免重边框与高饱和大面积色块。
- **主题模式**：必须跟随系统浅色/深色模式，在根视图通过 `c.SetThemes(styles.LightTheme(), styles.DarkTheme())` 设置，自定义颜色优先使用 `s.LightDark(lightColor, darkColor)` 或 `s.Palette.*`，确保深色模式下对比度与可读性。

### 核心 Token（集中在 `ui/styles/styles.go`）

| Token | 浅色值 | 深色值 | 用途 |
| --- | --- | --- | --- |
| 主色 `Accent` | `#0D9488` | `#2DD4BF` | 主按钮、选中态 Tab 背景、焦点环 |
| 窗口背景 `Background` | `#F3F7F6` | `#0D1618` | 主内容区底色 |
| 表面色 `Surface` | `#FFFFFF` | `#142124` | 卡片、输入框、列表项背景 |
| 主文字 `Text` | `#132B29` | `#E5F3F1` | 标题与正文 |
| 次文字 `TextMuted` | `#647E7B` | `#8DA9A5` | 辅助说明、未选中项文字 |
| 描边 `Border` | `#E1EBE8` | `#24373B` | 卡片与输入框细边框 |

### 圆角、间距与阴影

- 卡片圆角统一 `14`（紧凑卡片内部元素 `9~11`），卡片内边距 `18`、卡片内元素间距 `14`。
- **所有页面主体与顶栏统一左右内边距 `styles.PageSidePadding = 28px`**（避免详情页出现重复叠加边距导致左右过宽，也不出现左右不对称）；窄内容页（网络与变量、版本快照、设置）同样使用该边距与统一最大宽度，不因 `MaxWidth` 居中产生额外侧边空白；页面顶部/底部外边距 `18~32`，模块之间垂直间距 `16~20`。
- **列表项之间必须留出间距**（标准 `8px`），不得紧挨粘连；独立列表项使用细描边卡片样式 `styles.RecentItem` 或 `styles.CardTight` 配合间距容器。
- 卡片阴影统一使用轻投影 `styles.ShadowSoft`（`Y:1, Blur:4, Alpha:0.05`），避免生硬深阴影。

## 3. Tab / Segmented 标签规范（各页面统一）

项目中所有分段切换标签（包括服务编排分组标签、诊断级别筛选，以及后续新增页面的同类控件）**必须使用统一样式 `styles.TabTrack` 与 `styles.TabItem`**，不允许各自使用默认样式或另起不同配色。

设计要求：

1. **选中项背景色使用主色**（`s.Palette.Accent`），**文字使用纯白色**（`s.Hex("#FFFFFF")`）并加粗（`s.Semibold`）；浅色、深色主题下选中文字均保持白色。
2. 选中项带柔和主色投影与 `9px` 圆角；未选中项使用次文字色 `TextMuted`，悬停时显示浅底色，但**悬停样式优先级必须低于选中态**（在 `s.Of` 中 `s.Hover(...)` 写在 `s.Checked(...)` 之前，避免悬停覆盖选中文字颜色）。
3. 外层轨道使用 `5px` 内边距、`6px` 间距、`12px` 圆角与细描边。

标准用法（注意先保留 `*ui.ChoiceElement` 变量再设置 `.Label`，避免链式返回 `ui.Element` 丢失 `.Choice` 方法）：

```go
seg := ui.Segmented(selected, "标签一", "标签二", "标签三")
seg.Style(styles.TabTrack).Label("分组切换") // Label 为无障碍名称，必填
for i := 0; i < 3; i++ {
    seg.Choice(i).Style(styles.TabItem)
}
ui.TabPanels(selected, panel1, panel2, panel3)
```

## 4. 布局、公共组件与页面结构

- 布局使用 `ui.Row`、`ui.Column`、flexbox（`s.Grow`、`s.NoShrink`、`s.Justify`、`s.Align`）和网格（`s.Columns` / `s.Tracks`）。给 `ui.Row` 叠加卡片样式时必须保证 `s.Direction(s.Horizontal)` 不被纵向样式覆盖（使用 `styles.ToolbarCard`）。
- **密集工作台页面采用左右分栏各自独立滚动**：页面根容器固定高度并移除整页 `ScrollView`，左栏（服务列表）与右栏（配置详情）各自持有 `ScrollView` + `s.Grow(1)` + `s.MinHeight(0)`；避免冗余搜索工具栏，把必要的视图入口（如「依赖拓扑」）收拢到页面标题右侧操作区。
- **公共组件必须放在 `ui/components` 包**：按钮、卡片头、状态胶囊、统计卡、空状态、键值编辑器、列表编辑器等统一复用，不在页面里重复造同类样式。
- **页面与业务逻辑分开封装**：页面视图放在 `ui/pages/*.go`，共享状态与业务方法放在 `ui/pages/state*.go`，纯业务规则与后端能力放在 `service/`、`repository/`、`model/`、`util/`。
- 页面顶部主操作按钮层级明确：主操作（保存、创建、应用）用 `Primary`，次要用 `Secondary`，辅助入口用 `Ghost`，删除类用 `Danger`。
- 顶栏保持简洁：不堆放多余的前进/后退箭头按钮（路由仍由 `ui.Router` 支持 Alt+←/→ 快捷键前进后退）；聚合型历史功能收敛为按钮 + 居中模态弹窗（如「最近打开」放在「打开文件」右侧，使用 `ui.Dialog` 居中遮罩展示，带明确的「打开」按钮与空/丢失文件反馈）。

## 5. 文案、中文错误与无障碍

- **界面文案与组件显示全部使用中文**（镜像名、Compose 字段名等专业标识符可保留英文原样展示）。
- 所有图标按钮、输入框、下拉框、分段控件必须提供 `.Label(...)` 中文无障碍名称；图标按钮同时提供 `.Tooltip(...)` 说明。
- 语义角色：页面标题使用 `.Role(ui.RoleHeading).Level(1)`；底部全局状态条文本使用 `.Role(ui.RoleStatus)`；错误内联提示使用 `ui.RoleAlert`，确保屏幕阅读器能播报更新。
- **业务错误统一封装为 `util.BizError`**（带错误码与中文 `Message`），界面通过 `util.Message(err)` 提取中文提示，不得直接弹原始英文堆栈。
- **危险操作防误触**：删除服务、删除被引用资源、`down`/`stop` 运维等需确认；确认框按钮顺序须保证「取消」为默认焦点，破坏性按钮不可成为回车默认项。
- 不支持撤销直接覆盖磁盘时采用安全恢复策略（快照恢复到编辑器标记为未保存，由用户确认后保存），并在覆盖已有文件前自动生成 `.bak` 备份。

## 6. 响应式状态与异步规则（`mygo vet` 强制检查）

- **视图函数只运行一次**：状态变化通过信号驱动局部刷新，不在视图主体重新构造静态数据树。禁止在视图主体（`roleBuild`）直接调用信号 `.Get()`；一次性读取使用 `.Peek()`，响应式文本使用 `ui.Text(func() string { ... })` 或属性传信号。
- 简单可比较值用 `ui.NewSignal`；**切片、结构体含切片等不可比较类型必须用 `ui.NewSignalFunc` / `ui.NewMemoFunc`**，避免泛型 `comparable` 编译失败或比较 panic。
- 跨页面共享状态放在 `pages.State`（`ui.NewSignal` / `ui.NewMemo`），表单草稿信号在组件构建期或外层 State 中创建；不要在每次重跑的属性绑定函数里 `NewSignal`。
- **耗时与 IO 必须在 goroutine 执行**（文件读取、SQLite 查询、Docker CLI、环境检测）；**goroutine 内禁止直接读写信号或调用 `ui.Current()`**，必须在进入 goroutine 前取 `c := ui.Current()` 或持有 `win`，通过 `c.Post(fn)` 或 `win.Update(fn)` 回主线程写信号，界面控件在任务执行期间禁用防重入。

## 7. 代码规模与工程约束

- **所有 `.go` 代码文件不得超过 500 行**，超出必须按职责拆分为新文件（如 `service_form.go` / `service_form_extra.go`）。
- 所有公共样式集中使用 `ui/styles` 包中的 `s.Of(...)` 定义，页面中仅允许少量布局覆盖属性（宽高等），不散落重复的颜色与装饰常量。
- 本地数据库记录与密钥安全：`.gitignore` 必须忽略 `mygo-update.key`、`dist/`、`.mygo/`、`.env`、`_tmp/`、`*.bak`；私钥严禁提交进仓库。
- 测试脚本与临时生成工具统一放在根目录 `_tmp` 下，测试完成后删除 `_tmp`，不得在仓库根目录残留临时文件。

## 8. 打包与安装规范

- `mygo.json` 输出目录固定为 `"out": "dist"`，打包命令统一使用 `go tool mygo build -platform ...`（默认目标 `windows/amd64,darwin/universal,linux/amd64`）。
- Windows 使用内置 NSIS 安装包：当前用户安装（`RequestExecutionLevel user`）、无需管理员权限；`windows.installDirName` 为 `ZCompose`（新装默认目录 `%LOCALAPPDATA%\Programs\ZCompose`），升级通过 HKCU `InstallLocation` 沿用之前的安装位置。
- 脚本位于 `scripts/`：`run-dev.bat` / `run-dev.sh` 与 `build-release.bat` / `build-release.sh`。**`.bat` 必须保持纯 ASCII 文本与 CRLF 行尾**（cmd.exe 按系统 ANSI 字节解析文件，UTF-8 中文会导致偏移错位），中文由 Go 程序输出；修改 `.bat` 后须实际运行测试。

## 9. 质量门禁

每次提交发版前必须全部通过：

```bash
go test ./...           # 含 service / repository 单元测试与 ui.NewTester 无头界面测试
go tool mygo vet        # Go vet + uivet 原生 UI 规范检查（0 告警）
go tool mygo doctor     # 运行环境检查
```

新增 UI 交互需在根目录或对应包补充 `ui.NewTester` 测试，覆盖路由切换、关键按钮点击、信号联动、`tt.Untracked()` 与 `tt.StaticEffects()` 为空以及必要的无障碍角色检查。
