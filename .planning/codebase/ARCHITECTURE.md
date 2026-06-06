<!-- refreshed: 2026-06-06 -->
# Architecture

**Analysis Date:** 2026-06-06

## System Overview

```text
┌────────────────────────────────────────────────────────────────────┐
│                        cmd/ (Cobra 命令层)                          │
│  root.go  login.go  download.go  upload.go  list.go  sync*.go ... │
│                        cmd/bdpan/main.go (入口)                     │
├────────────────────────────────────────────────────────────────────┤
│                     internal/handler/ (业务编排层)                    │
│           FileHandler       AuthHandler      Request               │
│  上传/下载/删除/重命名    登录/用户/配额     全局请求上下文             │
├────────────────────────────────────────────────────────────────────┤
│              internal/terminal/ (交互式 TUI 层)                      │
│     BDPan Model (Bubble Tea)    FileList    FileContent             │
│     Task    Quick    Input    KeyMap                                │
├──────────┬──────────────┬──────────────────┬───────────────────────┤
│ downloader/ │ taskstore/ │   qrcode/        │  model/               │
│ 分片下载    │ 任务持久化   │ 二维码渲染        │  ORM 数据模型          │
├──────────┴──────────────┴──────────────────┴───────────────────────┤
│                      internal/ (基础设施层)                           │
│   config/      logger/      api/      dto/      utils/             │
│   配置管理      日志系统     API封装    数据传输    工具函数            │
├────────────────────────────────────────────────────────────────────┤
│                        pkg/ (可复用组件)                             │
│        bdtools/ (百度网盘文件工具)     whitetea/ (TUI 组件扩展)       │
├────────────────────────────────────────────────────────────────────┤
│                    外部依赖 / 百度网盘 API                            │
│   go-bdpan (SDK)   go-bdpan/token   go-tasker   go-tools           │
│   SQLite (WAL)     Bubble Tea       Lipgloss    huh                │
└────────────────────────────────────────────────────────────────────┘
```

## Component Responsibilities

| Component | Responsibility | File |
|-----------|----------------|------|
| cmd/bdpan/main.go | 程序入口，调用 `cmd.Execute()` | `cmd/bdpan/main.go` |
| root.go | 根命令定义、全局参数、生命周期钩子（PersistentPreRunE/PostRun）、启动交互式终端 | `cmd/root.go` |
| cmd/initial/initApp.go | 应用初始化编排：配置加载 + 日志初始化 | `cmd/initial/initApp.go` |
| cmd/*.go | 各子命令定义（login/download/upload/list/delete/rename/sync/backup/refresh/config/log/clean） | `cmd/login.go`, `cmd/download.go`, `cmd/upload.go` 等 |
| handler.FileHandler | 文件操作业务编排：上传、下载、删除、重命名、刷新、备份；并发控制、任务检测 | `internal/handler/file.go` |
| handler.AuthHandler | 登录认证编排：凭证收集、二维码登录、token 轮询、用户/配额查询 | `internal/handler/auth.go` |
| handler.Request | 全局请求上下文（单例），携带 GlobalReq 和配置路径 | `internal/handler/request.go` |
| terminal.Terminal | 交互式终端生命周期管理：创建 Bubble Tea 程序、循环重启、NextAction 分发 | `internal/terminal/terminal.go` |
| terminal.BDPan | 交互式终端核心 Model（Bubble Tea 架构），管理文件列表、光标、选中、快捷方式、任务 | `internal/terminal/bdpan.go` |
| downloader.ChunkDownloader | 分片断点下载器：HTTP Range 分片、并发下载、缓存合并、TUI 进度条 | `internal/downloader/chunk_downloader.go` |
| downloader.ProgressWriter | 聚合进度写入器：将多文件下载进度汇总到单个 TUI 进度条 | `internal/downloader/progress_ui.go` |
| taskstore | 任务持久化：幂等领取（ClaimOrCreate）、心跳上报、协作取消、状态流转 | `internal/taskstore/store.go` |
| model.* | ORM 数据模型：File、User、Pan、Task、UploadHistory、Quick | `internal/model/*.go` |
| config.* | 配置管理：Viper 加载 YAML、access.json 持久化、路径展开、缓存/日志/数据库目录 | `internal/config/config.go`, `internal/config/access.go` |
| logger | 日志系统：logrus + 按日期轮转（rotatelogs） | `internal/logger/init.go`, `internal/logger/logger.go` |
| api | 百度网盘 API 封装（分页获取文件列表、获取文件详情） | `internal/api/file.go` |
| dto | 数据传输对象：GlobalReq、DownloadReq、UploadReq、DeleteReq、LoginReq 等 | `internal/dto/*.go` |
| qrcode | 二维码下载与终端渲染：高对比黑白块、静区、终端高度自适应缩放 | `internal/qrcode/` |
| pkg/bdtools | 百度网盘文件工具函数：批量获取文件信息、MD5 计算、上传封装 | `pkg/bdtools/file.go`, `pkg/bdtools/upload.go` |
| pkg/whitetea | Bubble Tea 组件扩展：列表、确认框、下载进度、通用 Model | `pkg/whitetea/*.go` |

## Pattern Overview

**Overall:** 分层架构 + 命令模式 + Elm Architecture（Bubble Tea TUI）

**Key Characteristics:**
- **Cobra 命令模式**：每个 CLI 子命令对应 `cmd/` 下的一个文件，通过 `init()` 注册到 rootCmd
- **Handler 编排层**：`internal/handler/` 封装业务逻辑，cmd 层仅负责参数解析和 handler 调用
- **Bubble Tea (Elm Architecture)**：交互式终端遵循 Model-Update-View 模式，通过消息驱动状态变更
- **单例模式**：FileHandler、AuthHandler、Request 均为懒加载单例
- **任务幂等**：使用 SHA1(identity) 确保同一任务不会重复启动

## Layers

**命令层 (cmd/):**
- Purpose: 定义 CLI 命令、解析参数、调用 handler
- Location: `cmd/`
- Contains: Cobra Command 定义、init() 注册
- Depends on: `internal/handler`, `internal/dto`, `cmd/initial`
- Used by: 用户（CLI 入口）

**业务编排层 (internal/handler/):**
- Purpose: 编排业务流程，组合多个底层操作
- Location: `internal/handler/`
- Contains: FileHandler（文件操作）、AuthHandler（认证）、Request（请求上下文）
- Depends on: `internal/config`, `internal/model`, `internal/downloader`, `internal/taskstore`, `pkg/bdtools`, `go-bdpan`
- Used by: `cmd/`

**TUI 层 (internal/terminal/):**
- Purpose: 交互式终端界面
- Location: `internal/terminal/`
- Contains: Bubble Tea Model（BDPan）、子组件（FileList、FileContent、Task、Quick、Input、KeyMap）
- Depends on: `internal/handler`, `internal/model`, `pkg/whitetea`
- Used by: `cmd/root.go`（无子命令时启动）

**基础设施层 (internal/):**
- Purpose: 提供配置、日志、数据库、API 调用等基础能力
- Location: `internal/config/`, `internal/logger/`, `internal/model/`, `internal/api/`, `internal/dto/`, `internal/utils/`
- Contains: 配置加载、日志初始化、ORM 模型、API 封装、DTO 定义
- Depends on: SQLite、Viper、logrus、gorm、go-bdpan
- Used by: `internal/handler/`, `internal/terminal/`, `cmd/`

**组件层 (pkg/):**
- Purpose: 可复用的工具函数和 TUI 组件
- Location: `pkg/bdtools/`, `pkg/whitetea/`
- Contains: 百度网盘文件工具、Bubble Tea 扩展组件
- Depends on: `go-bdpan`, Bubble Tea
- Used by: `internal/handler/`, `internal/terminal/`

## Data Flow

### 主要命令执行路径（以 download 为例）

1. 用户执行 `bdpan download /path` → `cmd/bdpan/main.go` 调用 `cmd.Execute()` (`cmd/root.go:107`)
2. Cobra 解析命令 → `PersistentPreRunE` 触发 `initial.InitApp()` 加载配置和日志 (`cmd/root.go:48-54`)
3. `downloadCmd.Run` 解析参数，构建 `dto.DownloadReq`，调用 `handler.GetFileHandler().CmdDownload(req)` (`cmd/download.go:27-35`)
4. `CmdDownload` 通过 `GetFileByPath` 查找文件 → 调用 `bdtools.GetFileByPath` → 调用 `go-bdpan` SDK (`internal/handler/file.go:166-172`)
5. 判断文件类型：文件夹 → `DownloadDir`（并发下载），文件 → `DownloadFile`（分片下载）(`internal/handler/file.go:179-213`)
6. 任务幂等检测：`taskstore.ClaimOrCreate` 使用 SHA1 生成 identity (`internal/taskstore/store.go:69-125`)
7. 创建 `ChunkDownloader`，设置并发数、进度回调 (`internal/downloader/chunk_downloader.go`)
8. 启动 TUI 进度条（Bubble Tea），5 秒心跳上报到 taskstore (`internal/handler/file.go:363-401`)
9. 下载完成 → `taskstore.Complete` 更新状态 (`internal/handler/file.go:518`)

### 交互式终端路径

1. 用户执行 `bdpan`（无子命令）→ `rootCmd.Run` (`cmd/root.go:59`)
2. 检查登录状态 → `config.GetAccess()` 验证 token (`cmd/root.go:61-75`)
3. 创建 `terminal.NewTerminal(path)` → 调用 `Run()` (`cmd/root.go:84`)
4. `Run()` 循环创建 `tea.Program`（Bubble Tea）(`internal/terminal/terminal.go:41-90`)
5. `NewBDPan(dir)` 初始化 Model：加载文件列表、快捷方式、配额 (`internal/terminal/bdpan.go:66-93`)
6. Bubble Tea 事件循环：键盘输入 → Update → View
7. 退出时检查 `NextAction`：`batch-rename` 需要外部执行 nvim，`restore` 恢复状态

### 登录流程

1. `CmdLogin` → 检查 Credential 是否存在 (`internal/handler/auth.go:112-128`)
2. 无 Credential → `huh.Form` 交互式输入 AppID/AppKey/SecretKey (`internal/handler/auth.go:340-390`)
3. 调用 `bdpan.GetDeviceCode` 获取设备码和二维码 URL (`internal/handler/auth.go:169`)
4. `pollDeviceTokenWithQRCode` 并行执行：轮询 token（goroutine）+ 显示二维码 UI（goroutine）(`internal/handler/auth.go:241-296`)
5. 通过 channel 通信：successChan、cancelChan、timeoutChan、tokenChan
6. 登录成功 → `saveDeviceToken` 保存到 `access.json` (`internal/handler/auth.go:324-335`)

**State Management:**
- **命令状态**：无状态，每次命令执行独立
- **配置状态**：Viper 管理 YAML 配置 + access.json 持久化 token
- **数据库状态**：SQLite WAL 模式，存储文件缓存、上传历史、任务状态、快捷方式
- **TUI 状态**：Bubble Tea Model 管理，支持 `RestoreState` 跨循环保持

## Key Abstractions

**FileHandler:**
- Purpose: 封装所有文件操作的业务逻辑
- Examples: `internal/handler/file.go`
- Pattern: 单例模式，通过 `GetFileHandler()` 获取

**AuthHandler:**
- Purpose: 封装认证相关操作
- Examples: `internal/handler/auth.go`
- Pattern: 单例模式，通过 `GetAuthHandler()` 获取

**ChunkDownloader:**
- Purpose: 分片断点下载抽象
- Examples: `internal/downloader/chunk_downloader.go`
- Pattern: Builder 模式配置参数，`Start()` 执行下载

**taskstore:**
- Purpose: 任务生命周期管理抽象
- Examples: `internal/taskstore/store.go`
- Pattern: 幂等领取 + 心跳 + 协作取消

**BDPan (Bubble Tea Model):**
- Purpose: 交互式终端状态管理
- Examples: `internal/terminal/bdpan.go`
- Pattern: Elm Architecture (Model-Update-View)

## Entry Points

**CLI 子命令:**
- Location: `cmd/bdpan/main.go`
- Triggers: `bdpan <command>` 命令行调用
- Responsibilities: 通过 Cobra 路由到对应命令处理函数

**交互式终端:**
- Location: `cmd/root.go:59-85`
- Triggers: `bdpan`（无子命令时）
- Responsibilities: 启动 Bubble Tea 交互式终端

**Makefile:**
- Location: `Makefile`
- Triggers: `make install`, `make run`, `make run_dev`
- Responsibilities: 构建、安装、运行

## Architectural Constraints

- **单线程 UI:** Bubble Tea 运行在主线程，下载等耗时操作通过 goroutine 异步执行
- **全局单例:** `FileHandler`、`AuthHandler`、`Request`、数据库连接均为模块级单例
- **SQLite 限制:** WAL 模式下最多 2 个连接，写操作需要排队
- **依赖 go-bdpan SDK:** 百度网盘 API 调用完全依赖 `github.com/wxnacy/go-bdpan`，本项目不直接调用 HTTP API
- **Token 生命周期:** access_token 有过期时间，过期后需要重新登录（不支持自动刷新）

## Anti-Patterns

### handler 层职责过重

**What happens:** `handler/file.go` 超过 1000 行，包含下载、上传、删除、重命名、刷新、备份等所有文件操作
**Why it's wrong:** 单文件过大，职责过多，难以维护和测试
**Do this instead:** 按功能拆分为 `handler/download.go`、`handler/upload.go`、`handler/manage.go` 等

### 命令层直接访问全局状态

**What happens:** `cmd/root.go` 直接调用 `config.GetAccess()` 检查登录状态，而不是通过 handler
**Why it's wrong:** 违反分层原则，cmd 层不应直接访问 config 层
**Do this instead:** 在 handler 层封装 `CheckLogin()` 方法

### TUI 状态通过循环重建

**What happens:** `terminal.Terminal.Run()` 每次循环都 `NewBDPan` 再 `RestoreState`
**Why it's wrong:** 重建成本高，状态恢复逻辑复杂
**Do this instead:** 使用 Bubble Tea 的 `tea.Cmd` 模式在同一次 Run 中处理外部操作

## Error Handling

**Strategy:** 错误向上传播 + 用户友好提示 + 详细日志

**Patterns:**
- 命令层：`handleCmdErr(err)` 统一处理，打印友好提示并退出 (`cmd/root.go:90-102`)
- handler 层：记录详细错误到日志，返回简化错误信息给用户 (`internal/handler/file.go:189-191`)
- 登录流程：使用哨兵错误 `ErrUserCanceled`、`ErrLoginTimeout` 区分用户操作和系统错误 (`internal/handler/auth.go:21-56`)
- 下载流程：`context.Canceled` 用于用户取消，不重复打印错误 (`internal/handler/file.go:185-188`)
- TUI 层：错误通过消息传递，显示在界面上

## Cross-Cutting Concerns

**Logging:** logrus + 按日期轮转（rotatelogs），日志文件位于 `~/.local/share/bdpan/log/bdpan.log.YYYYMMDD`
- 文件: `internal/logger/init.go`
- 使用: `logger.Printf`, `logger.Infof`, `logger.Errorf`, `logger.Debugf`

**Validation:** 参数验证在 Cobra 命令定义和 handler 入口处进行
- 文件: `cmd/*.go`, `internal/handler/*.go`

**Authentication:** 百度网盘 OAuth2 设备码流程
- 凭证存储: `~/.config/bdpan-cli/credential.json`
- Token 存储: `access.json`（路径由 config.yml 的 `app.accessPath` 指定）
- 文件: `internal/config/access.go`, `internal/config/credential.go`

---

*Architecture analysis: 2026-06-06*
