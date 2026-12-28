# ZCompose

商业级 **Docker Compose 可视化编排与配置管理**桌面客户端。使用 **MyGo 原生 UI**（纯 Go 视图、GPU 绘制，不使用 WebView / HTML / JavaScript）构建，将 Compose YAML 实时解析为直观的仪表盘、分层依赖拓扑和分组图形表单，同时提供源码级编辑、静态诊断、Docker Compose 官方 CLI 运维、版本快照与内置模板中心。

当前版本：`v1.0.8`（由根目录 `version.go` 的 `Version` 常量统一管理，与 `mygo.json` 中的 `version` 保持一致，窗口标题与界面显示为 `ZCompose v1.0.8`）。

## 功能亮点

- **可视化解析与保序编辑**：基于 `yaml.v3` 节点树编辑，保留原字段顺序、行内/块注释、`x-*` 自定义扩展字段与未知 Compose 字段，不会重排或破坏用户的配置结构。
- **项目概览仪表盘**：服务数、端口映射、存储挂载、依赖连线指标卡；「最近打开」下拉浮层（点击「打开文件」右侧按钮弹出，支持搜索、置顶、移除与快速打开）；配置健康度摘要；服务速览与推荐模板。
- **服务编排**：服务搜索与过滤、添加/复制/重命名/删除服务（自动同步或清理 `depends_on` 引用与容器名冲突提示），6 个分组表单页签：
  - 基础配置（镜像、构建目录、重启策略、command、entrypoint、工作目录、网络模式与运行开关）
  - 端口与网络（端口映射、所属网络下拉选择、内部暴露端口）
  - 环境变量（支持 `KEY:` 继承宿主机变量与 `${VAR:-默认值}` 写法）
  - 存储与依赖（卷/目录挂载、依赖选择、extra_hosts）
  - 健康与资源（healthcheck、CPU/内存限制、副本数、日志驱动）
  - 标签与高级（labels、profiles、cap_add、DNS）
- **依赖拓扑图**：按 `depends_on` 拓扑分层，使用 GPU 绘制的三次贝塞尔曲线与节点连线展示启动顺序，点击卡片直接进入对应服务编辑。
- **网络与 `.env` 变量**：顶层 `name`、网络与命名卷的增删改，引用保护（仍被服务引用的资源拒绝删除并列出引用服务），`.env` 编辑与变量识别。
- **YAML 源码模式**：源码编辑、两空格缩进规范化、一键复制、应用回图形表单，以及基于 `.env` + 系统环境变量的 `${VAR}` 插值预览。
- **诊断与部署**：
  - 纯 Go 静态规则秒级检查（端口范围与占用冲突、幽灵依赖、循环依赖、未声明网络/卷、容器名重复、健康检查与重启策略规范），点击“定位服务”直接跳转。
  - 自动检测 Docker CLI / 守护进程 / Compose v2；支持官方 `config` 校验、`up -d`、`stop`、`down`、`restart`、`pull`、`ps`、`logs` 等操作，全部在 goroutine 中执行并通过 `Context.Post` 流式批量回写实时控制台，可随时终止任务。
- **版本快照**：每次保存自动记录快照（可关闭），支持手动快照备注、行级差异摘要对比、安全恢复（恢复到编辑器后由用户确认再写盘）。
- **模板中心**：6 套生产场景模板（全栈应用、WordPress、数据底座、Nginx 网关、Prometheus+Grafana 监控、Elasticsearch+Kibana）+ 用户自定义模板（存入 SQLite）+ YAML 预览弹窗。
- **商业级交互与安全**：`ui.Router` 前进/后退导航、60 步撤销/重做、未保存更改退出与覆盖确认、`.bak` 自动备份 + 临时文件原子写入、拖入 `.yml/.yaml` 文件直接打开、深色/浅色跟随系统、小清新薄荷青设计系统。
- **无障碍支持**：全中文界面文案与组件标签、标准键盘导航（Tab/Enter/Space/方向键）、`RoleHeading`/`RoleStatus`/`RoleAlert` 语义角色、`Toast` 消息播报、`mygo vet` 原生 UI 规则零告警。

## 环境要求

- **Go 1.27 及以上版本**（`go.mod` 声明 `go 1.27.3`，开启 `GOTOOLCHAIN=auto` 可自动使用本机缓存的 Go 1.27 工具链）。
- **无需 cgo，无需安装 C/C++ 编译器**：桌面端 `CGO_ENABLED=0` 兼容；MyGo 官方 SQLite 插件的引擎由 Zig 编写并以预编译原生模块形式发布，构建与运行均不需要 cgo。
- **不需要 Node.js / Bun / Webpack / Vite**：纯原生 UI 模板，不生成任何 Web 前端文件。`mygo doctor` 中 `bun not found` 属于原生 UI 项目的正常可选项提示。
- 可选工具：本机安装 [Docker Desktop / Docker Engine（含 Compose v2 插件）] 后可使用“诊断与部署”页的在线运维功能；未安装 Docker 时所有图形编辑、解析、静态诊断、快照与模板功能照常离线可用。
- 构建 Windows NSIS 安装包时，MyGo 会自动下载 NSIS（若本机未安装 `makensis`）。

## 目录结构

```text
.
├── main.go                 # 应用入口、updater 插件注册、窗口创建与数据库生命周期
├── version.go              # Version 常量，与 mygo.json version 保持一致
├── mygo.json               # 应用名称、identifier、版本、图标、out=dist、更新配置
├── model/                  # 数据模型（服务视图、资源、诊断、快照、模板、草稿）
├── service/                # 业务与后端服务（无 UI 依赖）
│   ├── node.go / parse.go  # YAML AST 节点工具与 Compose 结构提取
│   ├── edit.go / edit_resource.go / format.go  # 服务与顶层资源增删改、重命名引用同步
│   ├── validate.go         # 静态规则诊断、依赖环检测与拓扑分层
│   ├── env.go              # .env 解析、序列化、${VAR} 插值与变量提取
│   ├── docker.go           # Docker / docker compose CLI 执行与流式输出（无 cgo、隐藏子窗口）
│   ├── fileio.go           # UTF-8 读取、原子写入、.bak 备份、临时 Compose 生成
│   └── templates.go        # 内置场景模板库
├── repository/             # MyGo 官方 plugins/sqlite 持久化（全部参数化 SQL、事务）
│   ├── store.go            # 数据库连接、表结构初始化（支持 OpenPath 便于测试）
│   ├── recent.go / snapshot.go / settings.go
├── util/                   # BizError 中文业务错误封装、UTF-8 控制台设置、时间/差异工具
├── ui/
│   ├── styles/             # s.Of 集中定义设计系统 + 跟随系统的 LightTheme/DarkTheme
│   ├── components/         # 公共组件（按钮、卡片、标签、KV/列表编辑器、图标）
│   └── pages/              # 页面视图（View）、共享响应式状态 State 与异步回写逻辑
├── resources/icon.png      # 应用图标（512x512）
├── docs/ui-design.md       # UI 视觉与工程设计规范文档
├── scripts/                # 开发与打包脚本
├── dist/                   # 打包输出目录（gitignore 忽略）
└── .github/workflows/release.yml  # GitHub 标签发布工作流
```

所有 `.go` 源文件均控制在 **500 行以内**。

## 快速开始

### 开发运行

Windows：

```bat
scripts\run-dev.bat
```

macOS / Linux / Git Bash：

```bash
chmod +x scripts/*.sh
./scripts/run-dev.sh
```

也可直接运行 `go tool mygo dev`。`run-dev` 脚本会进入项目根目录并默认设置 `GOTOOLCHAIN=auto`。

Windows 中文日志乱码处理：`util.InitConsole()` 在启动时通过 Win32 API 将控制台输入/输出代码页切换为 UTF-8（CP 65001）并启用虚拟终端处理，脚本本身也执行 `chcp 65001`，保证中文日志与界面文案正常显示。

> 关于 `.bat` 编码：Windows `cmd.exe` 解析批处理文件时固定按系统 ANSI（简体中文为 GBK）读取字节，即使执行了 `chcp 65001` 也不会改变文件字节解析方式。因此两个 `.bat` 脚本刻意保持纯 ASCII 命令文本（仅含英文提示与 CRLF 行尾），中文输出交由 Go 程序在 UTF-8 代码页下输出，彻底避免批处理字节错位与乱码；`.sh` 脚本可直接使用 UTF-8 中文提示。

### 打包发布（本机）

打包命令内部调用 `go tool mygo build`，输出目录由 `mygo.json` 的 `"out": "dist"` 决定。

```bat
:: Windows：默认构建 windows/amd64,darwin/universal,linux/amd64
scripts\build-release.bat

:: 自定义平台或参数（所有参数透传给 go tool mygo build）
scripts\build-release.bat -platform windows/amd64
scripts\build-release.bat -platform linux/amd64 -skip-installer
```

```bash
# macOS / Linux / Git Bash
./scripts/build-release.sh
./scripts/build-release.sh -platform darwin/universal
```

也可通过环境变量 `BUILD_PLATFORMS` 指定默认平台列表，例如 `BUILD_PLATFORMS=windows/amd64 ./scripts/build-release.sh`。

- 跨平台编译：MyGo 无需 cgo，因此可在 Windows 上交叉编译 `darwin/universal` 与 `linux/amd64` 的 `.app` / Linux 可执行文件与 deb/rpm 包。
- macOS `.dmg` 镜像依赖 `hdiutil`，只能在 macOS 上生成；在 Windows 上构建 `darwin/universal` 时 MyGo 会自动跳过 DMG（在 macOS 本机或 GitHub Actions macOS runner 上会完整生成 DMG）。
- Windows 完整安装包：默认生成 NSIS 安装程序 `<slug>-setup-<version>-amd64.exe` 及 `SHA256SUMS`、便携压缩包与可执行文件。

## Windows 安装范围与升级位置说明

项目使用 **MyGo 内置 NSIS 安装包**，其实现已经内建满足以下要求，无需自定义 NSIS 脚本：

- **当前用户安装、无需管理员权限**：`RequestExecutionLevel user`，默认安装目录为 `$LOCALAPPDATA\Programs\ZCompose`（可通过 `windows.installDirName` 控制目录名）。
- **升级时沿用之前的安装位置**：安装包通过 `InstallDirRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\com.composestudio.app" "InstallLocation"` 读取上次安装位置。只要用户之前安装过（即便自定义到了其他目录），再次运行新版本安装包会自动更新到原安装目录，同时保留用户数据目录中的应用数据库。
- 静默安装使用 `installer.exe /S`（静默模式不创建桌面快捷方式），卸载程序注册在 Windows“设置 > 应用”中。

## 自动更新与 GitHub Actions 标签发布

`mygo.json` 已配置 `updates`：

- `publicKey`：Ed25519 更新验签公钥。
- `github`：`psvmc/z-docker-compose-mygo`（**如果你的仓库地址不同，请同时修改此处为你的 `<owner>/<repo>`**，发布工作流会校验二者一致以避免上传错仓库）。
- `tagPrefix`：`v`。
- `deltas`：`0`（默认关闭增量差分更新查找，避免每次本地打包联网拉取上一版清单而等待；完整签名更新包照常生成。如需差分包可将该值设为大于 0）。

### 更新下载加速与限流应对

应用启动时通过 `mygo.Updater.SetHTTPClient(util.NewUpdateHTTPClient())` 为官方更新器配置更稳健的下载客户端（`util/update_http.go`）：

- 连接/TLS/响应头超时收紧到 `4~6s`，避免单个卡住的 GitHub 节点拖住整个更新检查；
- 对 GitHub Releases 的清单与更新包自动尝试直连与备用镜像（默认 `gh-proxy.com`、`ghproxy.net`、`gh.llkk.cc`），遇到 `403 / 408 / 429 / 5xx` 或网络中断时自动切换，并在重试时轮换候选顺序以绕开被限流的 CDN 跳转；
- 可通过环境变量 `ZCOMPOSE_UPDATE_MIRRORS` 自定义逗号分隔的镜像前缀（例如 `https://gh-proxy.com/,https://ghproxy.net/`），设为空字符串则只走 GitHub 直连；同时兼容系统 `HTTPS_PROXY` 环境变量。
- 无论经由直连还是镜像下载，MyGo 都会用 `updates.publicKey` 对归档与签名声明强制验签，第三方镜像无法篡改更新内容。

### 从 v1.0.0 旧实例升级说明

自 `v1.0.1` 起应用名已由「Compose 工坊」改为 `ZCompose`，Windows 可执行文件名相应从 `Compose 工坊.exe` 变为 `ZCompose.exe`。MyGo 的就地自动更新会保留正在运行的旧 exe 名称以避免重启中断，因此**已安装 v1.0.0 的旧实例无法直接通过内置自动更新完成这次改名过渡**（表现为更新后仍启动旧版本或反复提示升级）；其签名、更新清单与下载链路本身均正常。

处理方式：卸载旧版「Compose 工坊」后，运行新版 `z-compose-setup-<version>-amd64.exe` 安装一次即可；之后从 `v1.0.2` / `v1.0.3` 及更高版本开始，可执行文件名恒为 `ZCompose.exe`，内置自动更新可正常连续升级。注意应用改名也使用户数据目录从 `AppData\Roaming\Compose 工坊` 变为 `AppData\Roaming\ZCompose`，如需保留旧快照，可手动拷贝旧目录下的 `compose-studio.db`。

### 配置签名私钥

项目根目录已生成本地签名私钥 `mygo-update.key`（已在 `.gitignore` 中忽略，**切勿提交到仓库**）：

1. 打开 `mygo-update.key`，复制其中的单行 base64 私钥内容。
2. 在 GitHub 仓库 **Settings → Secrets and variables → Actions** 新建 Secret：
   - 名称：`MYGO_UPDATER_PRIVATE_KEY`
   - 值：刚才复制的私钥字符串
3. 妥善离线备份该私钥；已发布应用的更新验签依赖同一密钥对，丢失私钥将导致后续版本无法在线升级。

### 推送标签发布

1. 修改版本时同步更新 `version.go` 中的 `Version` 与 `mygo.json` 中的 `version`（根目录测试 `TestVersionMatchesConfig` 会自动校验二者一致）。
2. 提交并推送代码后打标签：

```bash
git tag v1.0.0
git push origin v1.0.0
```

`.github/workflows/release.yml` 会自动：

1. 校验标签 `vX.Y.Z` 与 `version.go`、`mygo.json` 一致，校验 `updates.github` 与当前仓库一致，并创建草稿 Release。
2. 在 `windows-latest`、`macos-latest`、`ubuntu-latest` 三个原生 runner 上并行执行测试、`go tool mygo vet`，并通过 `go tool mygo build -platform windows/amd64` / `darwin/universal` / `linux/amd64` 构建 NSIS 安装包、macOS 通用 DMG、Linux 安装包与签名更新包（`-upload` 上传到草稿 Release）。
3. 所有平台构建成功后自动将草稿 Release 转为正式发布。

## 常用命令

```bash
# 运行单元测试（包含 Compose 解析/编辑/SQLite 仓储与 UI 无头渲染测试）
go test ./...

# 检查原生 UI 写法（Go vet + uivet 检查视图只运行一次、信号线程归属等）
go tool mygo vet

# 检查运行与打包环境
go tool mygo doctor
```

## 快捷键

| 功能 | Windows / Linux | macOS |
| --- | --- | --- |
| 保存配置 | `Ctrl + S` | `Cmd + S` |
| 撤销 | `Ctrl + Z` | `Cmd + Z` |
| 重做 | `Ctrl + Shift + Z` | `Cmd + Shift + Z` |
| 前进 / 后退页面 | `Alt + →` / `Alt + ←` | `Cmd + ]` / `Cmd + [` |

## 数据与文件安全

- SQLite 数据库位于系统用户数据目录 `mygo.PathUserData` 下的 `compose-studio.db`，存放最近项目、快照、偏好设置与自定义模板；所有 SQL 均使用 `?` 参数绑定，多步写入使用 `TransactionFunc` 事务。
- 保存 Compose 或 `.env` 时，若覆盖已有非空且内容不同的文件，会先写出 `<文件名>.bak` 备份，再通过同目录临时文件 + Rename（失败自动回退直写）落盘，降低断电或占用导致文件损坏的风险。
- 业务错误统一封装为 `util.BizError`（含错误码与中文 Message），界面通过状态栏、Toast 与对话框展示中文提示。
