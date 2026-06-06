# Codebase Structure

**Analysis Date:** 2026-06-06

## Directory Layout

```
bdpan-cli/
├── cmd/                          # Cobra 命令入口层
│   ├── bdpan/
│   │   └── main.go               # 程序主入口
│   ├── initial/
│   │   └── initApp.go            # 应用初始化（配置 + 日志）
│   ├── root.go                   # 根命令、全局参数、生命周期钩子
│   ├── login.go                  # 登录命令
│   ├── list.go                   # 文件列表命令
│   ├── info.go                   # 文件详情命令
│   ├── upload.go                 # 上传命令
│   ├── download.go               # 下载命令
│   ├── delete.go                 # 删除命令
│   ├── rename.go                 # 重命名命令
│   ├── refresh.go                # 刷新网盘数据命令
│   ├── backup.go                 # 备份命令
│   ├── sync.go                   # 同步命令（主命令 + 子命令注册）
│   ├── syncAdd.go                # 同步 add 子命令
│   ├── syncExec.go               # 同步 exec 子命令
│   ├── config.go                 # 打印配置命令
│   ├── log.go                    # 日志追踪命令
│   ├── clean.go                  # 缓存清理命令
│   └── version.go                # 版本信息命令
├── internal/                     # 私有业务逻辑（不可被外部导入）
│   ├── handler/                  # 业务编排层
│   │   ├── file.go               # 文件操作 handler（上传/下载/删除/重命名/刷新/备份）
│   │   ├── auth.go               # 认证 handler（登录/用户/配额）
│   │   └── request.go            # 全局请求上下文（单例）
│   ├── terminal/                 # 交互式终端 TUI
│   │   ├── terminal.go           # Terminal 生命周期管理
│   │   ├── bdpan.go              # BDPan 核心 Model（Bubble Tea）
│   │   ├── filelist.go           # 文件列表组件
│   │   ├── fileContent.go        # 文件内容预览组件
│   │   ├── fileinfo.go           # 文件信息组件
│   │   ├── task.go               # 任务管理组件
│   │   ├── quick.go              # 快捷方式组件
│   │   ├── input.go              # 输入框组件
│   │   └── keymap.go             # 快捷键映射定义
│   ├── downloader/               # 下载器
│   │   ├── chunk_downloader.go   # 分片断点下载器
│   │   └── progress_ui.go        # TUI 进度条组件
│   ├── taskstore/                # 任务持久化
│   │   └── store.go              # 任务领取/心跳/取消/状态管理
│   ├── model/                    # ORM 数据模型
│   │   ├── init.go               # 数据库初始化（SQLite + GORM）
│   │   ├── orm.go                # ORM 基础模型
│   │   ├── file.go               # 文件模型
│   │   ├── user.go               # 用户模型
│   │   ├── pan.go                # 网盘配额模型
│   │   ├── task.go               # 任务模型
│   │   ├── upload_history.go     # 上传历史模型
│   │   ├── quick.go              # 快捷方式模型
│   │   └── method.go             # 通用 ORM 方法
│   ├── config/                   # 配置管理
│   │   ├── config.go             # Viper 配置加载
│   │   ├── bdpan-cli.go          # Config 结构体定义
│   │   ├── access.go             # access.json 读写
│   │   ├── credential.go         # credential.json 读写
│   │   └── config_test.go        # 配置单元测试
│   ├── logger/                   # 日志系统
│   │   ├── init.go               # 日志初始化（rotatelogs）
│   │   └── logger.go             # 日志函数封装
│   ├── api/                      # 百度网盘 API 封装
│   │   └── file.go               # 文件 API（分页列表、详情）
│   ├── dto/                      # 数据传输对象
│   │   ├── base.go               # GlobalReq 定义
│   │   ├── file.go               # 文件相关 DTO
│   │   └── login.go              # 登录相关 DTO
│   ├── qrcode/                   # 二维码渲染
│   │   └── ...                   # 二维码下载与终端渲染
│   ├── common/                   # 公共常量/工具
│   │   └── ...
│   ├── tasker/                   # 任务执行器
│   │   └── ...
│   └── utils/                    # 工具函数
│       └── ...
├── pkg/                          # 可复用组件（可被外部导入）
│   ├── bdtools/                  # 百度网盘文件工具
│   │   ├── file.go               # 文件查询/详情/MD5 工具
│   │   └── upload.go             # 上传封装
│   └── whitetea/                 # Bubble Tea 组件扩展
│       ├── model.go              # 通用 Model 接口
│       ├── list.go               # 列表组件
│       ├── confirm.go            # 确认框组件
│       ├── download.go           # 下载进度组件
│       └── type.go               # 类型定义
├── configs/                      # 示例配置
│   └── location.go               # 配置路径常量
├── docs/                         # 产品需求与任务文档
├── scripts/                      # 辅助脚本
│   ├── config.sh                 # 配置脚本
│   ├── refresh_mod.sh            # Go module 刷新脚本
│   ├── test.sh                   # 测试脚本
│   └── test_upload_dir.sh        # 上传目录测试脚本
├── examples/                     # 示例代码
├── dist/                         # 构建产物（goreleaser）
├── .github/                      # GitHub Actions
├── .goreleaser.yaml              # GoReleaser 配置
├── go.mod                        # Go module 定义
├── go.sum                        # 依赖校验
├── Makefile                      # 构建命令
├── README.md                     # 使用说明
├── AGENTS.md                     # 协作规范
├── CLAUDE.md -> AGENTS.md        # Claude Code 指令（符号链接）
└── LICENSE                       # MIT 许可证
```

## Directory Purposes

**cmd/:**
- Purpose: 定义所有 CLI 命令，解析参数，调用 handler
- Contains: Cobra Command 定义文件，每个命令一个文件
- Key files: `cmd/bdpan/main.go`（入口）、`cmd/root.go`（根命令）
- Pattern: 每个命令文件通过 `init()` 函数调用 `rootCmd.AddCommand()` 注册

**cmd/initial/:**
- Purpose: 应用启动初始化编排
- Contains: `initApp.go` - 加载配置、初始化日志、创建缓存目录
- Key files: `cmd/initial/initApp.go`

**internal/handler/:**
- Purpose: 业务逻辑编排层，组合多个底层操作完成业务流程
- Contains: FileHandler（文件操作）、AuthHandler（认证）、Request（请求上下文）
- Key files: `internal/handler/file.go`（1000+ 行，核心业务逻辑）、`internal/handler/auth.go`（登录流程）

**internal/terminal/:**
- Purpose: 交互式终端 UI 实现
- Contains: Bubble Tea Model 和组件
- Key files: `internal/terminal/terminal.go`（生命周期）、`internal/terminal/bdpan.go`（核心 Model）

**internal/downloader/:**
- Purpose: 分片断点下载实现
- Contains: ChunkDownloader（下载器）、ProgressWriter（进度聚合）
- Key files: `internal/downloader/chunk_downloader.go`

**internal/taskstore/:**
- Purpose: 任务持久化管理
- Contains: 任务领取、心跳、取消、状态流转
- Key files: `internal/taskstore/store.go`

**internal/model/:**
- Purpose: ORM 数据模型定义和数据库操作
- Contains: GORM 模型、AutoMigrate、CRUD 方法
- Key files: `internal/model/init.go`（数据库初始化）、`internal/model/file.go`（文件模型）

**internal/config/:**
- Purpose: 配置文件加载和管理
- Contains: Viper 配置加载、access.json/credential.json 读写
- Key files: `internal/config/config.go`（配置初始化）、`internal/config/access.go`（token 管理）

**internal/logger/:**
- Purpose: 日志系统初始化和封装
- Contains: logrus 配置、按日期轮转
- Key files: `internal/logger/init.go`

**internal/dto/:**
- Purpose: 数据传输对象定义
- Contains: 各命令的请求参数结构体
- Key files: `internal/dto/base.go`（GlobalReq）、`internal/dto/file.go`

**internal/api/:**
- Purpose: 百度网盘 API 直接调用封装
- Contains: 文件列表、文件详情等 API
- Key files: `internal/api/file.go`

**internal/qrcode/:**
- Purpose: 二维码下载与终端渲染
- Contains: 二维码图片下载、ASCII 渲染、终端高度自适应

**pkg/bdtools/:**
- Purpose: 百度网盘文件工具函数
- Contains: 文件查询、批量获取、MD5 计算、上传封装
- Key files: `pkg/bdtools/file.go`, `pkg/bdtools/upload.go`

**pkg/whitetea/:**
- Purpose: Bubble Tea 组件扩展库
- Contains: 通用列表、确认框、下载进度等可复用组件
- Key files: `pkg/whitetea/model.go`

**configs/:**
- Purpose: 配置相关常量
- Contains: 配置路径定义
- Key files: `configs/location.go`

**scripts/:**
- Purpose: 开发辅助脚本
- Contains: 测试、配置、module 管理脚本

**docs/:**
- Purpose: 产品需求与任务文档
- Contains: PRD、任务跟踪

**examples/:**
- Purpose: 使用示例
- Contains: 示例代码

## Key File Locations

**Entry Points:**
- `cmd/bdpan/main.go`: 程序主入口，调用 `cmd.Execute()`
- `cmd/root.go`: 根命令定义，全局参数，交互式终端启动入口
- `Makefile`: 构建和安装命令

**Configuration:**
- `~/.config/bdpan-cli/config.yml`: 主配置文件（YAML）
- `~/.config/bdpan-cli/credential.json`: 百度应用凭证（AppID/AppKey/SecretKey）
- `access.json`: Token 存储（路径由 config.yml 的 `app.accessPath` 指定）
- `internal/config/config.go`: 配置加载逻辑
- `internal/config/bdpan-cli.go`: Config 结构体定义

**Core Logic:**
- `internal/handler/file.go`: 文件操作核心（上传/下载/删除/重命名/刷新/备份）
- `internal/handler/auth.go`: 认证核心（登录/token 管理）
- `internal/downloader/chunk_downloader.go`: 分片下载核心
- `internal/taskstore/store.go`: 任务管理核心
- `internal/terminal/bdpan.go`: 交互式终端核心 Model

**Data Models:**
- `internal/model/init.go`: 数据库初始化（SQLite + GORM + AutoMigrate）
- `internal/model/file.go`: 文件模型
- `internal/model/task.go`: 任务模型
- `internal/model/upload_history.go`: 上传历史模型

**Testing:**
- `internal/config/config_test.go`: 配置单元测试（目前唯一的测试文件）

## Naming Conventions

**Files:**
- 命令文件：小写 + 下划线分隔，与命令名对应（`syncAdd.go`、`syncExec.go`）
- 包内文件：小写 + 下划线分隔（`chunk_downloader.go`、`upload_history.go`）
- 测试文件：`*_test.go`（与被测文件同目录）

**Directories:**
- 小写单词（`handler`、`terminal`、`downloader`）
- 多单词用下划线分隔（`taskstore`）

**Go 包名:**
- 全小写，无下划线（`handler`、`terminal`、`taskstore`）
- 与目录名一致

## Where to Add New Code

**New CLI 命令:**
- 命令定义：`cmd/<command>.go`
- DTO 定义：`internal/dto/<command>.go`
- Handler 方法：`internal/handler/file.go` 或新建 `internal/handler/<command>.go`
- 注册：在 `cmd/<command>.go` 的 `init()` 中调用 `rootCmd.AddCommand()`

**New Handler 业务逻辑:**
- 文件操作相关：添加到 `internal/handler/file.go` 的 `FileHandler` 方法
- 认证相关：添加到 `internal/handler/auth.go` 的 `AuthHandler` 方法
- 新的业务领域：创建 `internal/handler/<domain>.go`

**New 数据模型:**
- 模型定义：`internal/model/<model>.go`
- 自动迁移：在 `internal/model/init.go` 的 `InitSqlite()` 中添加 `AutoMigrate` 参数

**New TUI 组件:**
- 核心组件：`internal/terminal/<component>.go`
- 可复用组件：`pkg/whitetea/<component>.go`

**New 工具函数:**
- 百度网盘相关：`pkg/bdtools/<tool>.go`
- 通用工具：`internal/utils/<tool>.go`

**New 下载/上传功能:**
- 下载器：`internal/downloader/`
- 上传逻辑：`pkg/bdtools/upload.go`

## Special Directories

**dist/:**
- Purpose: GoReleaser 构建产物
- Generated: Yes（由 `goreleaser` 生成）
- Committed: No（在 `.gitignore` 中）

**docs/:**
- Purpose: 产品需求与任务文档
- Generated: No
- Committed: Yes

**scripts/:**
- Purpose: 开发辅助脚本
- Generated: No
- Committed: Yes

**examples/:**
- Purpose: 使用示例
- Generated: No
- Committed: Yes

---

*Structure analysis: 2026-06-06*
