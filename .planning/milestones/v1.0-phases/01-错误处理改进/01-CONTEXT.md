# Phase 1: 错误处理改进 - Context

**Gathered:** 2026-06-06
**Status:** Ready for planning

<domain>
## Phase Boundary

消除项目中所有 panic 使用，改为返回 error；在 cmd 层统一处理错误并输出友好信息；修复代码中的拼写错误。

**范围限制：** 不涉及日志规范（Phase 2）、测试覆盖（Phase 3）、代码重构（Phase 4）。

</domain>

<decisions>
## Implementation Decisions

### panic 替代策略

- **D-01:** 所有 panic 统一改为返回 error，由调用方逐层向上传播，最终在 cmd 层统一处理。不区分初始化阶段和运行时。
- **D-02:** 函数签名修改为返回 (result, error)，调用方检查 err != nil 后 return。不使用 recover 中间件兜底。
- **D-03:** 单例初始化函数（如 GetRequest()、GetFileHandler()）也改为返回 error，调用方每次都需要检查。
- **D-04:** panic 替换完成后，通过编译 + 手动验证（运行各命令）确认无编译错误和运行时 panic。

### cmd 层错误展示格式

- **D-05:** 错误信息使用固定格式："Error: {用户友好信息}\n详情请查看日志: bdpan log"。不暴露内部错误细节。
- **D-06:** 错误发生时退出码设为 1（os.Exit(1)），正常退出为 0。符合 CLI 工具惯例。
- **D-07:** 分离用户输出和日志记录：用 fmt.Println 输出用户友好信息，用 logger.Errorf 记录到日志文件。当前 handleCmdErr 中的 logger.Printf + Log.Errorf 双重输出需要清理。
- **D-08:** 统一使用 fmt.Errorf("xxx: %w", err) 包装错误，保留错误链。用户看到最外层友好信息，日志中可看到完整错误链。

### 数据库初始化错误处理

- **D-09:** InitSqlite() 函数签名改为返回 error，内部 4 处 panic 全部改为 return fmt.Errorf(...)。
- **D-10:** GetDB() 改为 GetDB() (*gorm.DB, error)，使用包级变量 dbErr error 捕获 sync.Once 内的错误。
- **D-11:** PRAGMA 执行失败保持现有 log.Infof 级别，不返回 error。PRAGMA 是优化配置，失败不影响核心功能。

### 拼写错误修复范围

- **D-12:** getCredentialByInut → getCredentialByInput 直接修正，不保留旧名称。项目内部函数，无外部依赖。auth.go 中定义(340行)和调用(115行)共 2 处。
- **D-13:** task.go 中的 "unkown type" 和 "unkown status" 修正拼写时，同时将 panic 改为 return error。一次修改解决两个问题。
- **D-14:** 在修复过程中顺便扫描其他拼写错误，一并修复。

### Claude's Discretion

无 — 所有决策均由用户明确选择。

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### 项目架构与规范
- `.planning/codebase/ARCHITECTURE.md` — 系统分层架构、组件职责、数据流
- `.planning/codebase/CONVENTIONS.md` — 代码规范、错误处理模式、命名规范
- `.planning/codebase/CONCERNS.md` — 已知技术债务、panic 使用点列表
- `.planning/codebase/STACK.md` — 技术栈、关键依赖

### 需求与路线图
- `.planning/REQUIREMENTS.md` — ERR-01, ERR-02, ERR-03 需求定义
- `.planning/ROADMAP.md` — Phase 1 目标和验收标准
- `.planning/PROJECT.md` — 项目核心价值和约束

### 关键源文件（需修改）
- `cmd/root.go:90-102` — handleCmdErr 函数，cmd 层错误处理入口
- `internal/model/init.go:29-106` — InitDB/InitSqlite/GetDB，数据库初始化
- `internal/handler/request.go` — GetRequest() 单例，panic 点
- `internal/handler/auth.go:340` — getCredentialByInut 函数定义
- `internal/handler/auth.go:115` — getCredentialByInut 调用点
- `internal/terminal/task.go:80,94` — unkown 拼写错误和 panic
- `internal/config/credential.go:14` — panic("config.dataDir is empty")
- `internal/config/bdpan-cli.go:17` — panic("config is nil")
- `internal/config/access.go:38` — panic("config.dataDir is empty")
- `cmd/initial/initApp.go:30` — panic("init config error")
- `internal/tasker/downloader.go:58,85` — panic(err)

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `handleCmdErr(err error)` (cmd/root.go:90-102): 已存在的统一错误处理函数，需要优化而非重写
- `logger.Errorf` (internal/logger/): 已有的日志记录函数，用于记录详细错误到日志文件
- `fmt.Errorf("...%w", err)` 模式: 代码中已使用，保持一致即可

### Established Patterns
- **单例模式**: FileHandler、AuthHandler、Request 均使用包级变量 + sync.Once/nil 检查。修改 GetDB 时需保持一致。
- **错误包装**: 代码中已使用 fmt.Errorf + %w 模式（如 handler/file.go:189-191），保持一致。
- **哨兵错误**: auth.go 已定义 ErrUserCanceled、ErrLoginTimeout，可作为参考模式。

### Integration Points
- `cmd/*.go` 各命令的 Run/RunE 函数: 调用 handler 后通过 handleCmdErr 处理错误
- `cmd/initial/initApp.go`: 初始化链入口，调用 config.Init() 和 model.InitDB()
- `internal/handler/*.go`: 业务层函数返回 error 给 cmd 层

</code_context>

<specifics>
## Specific Ideas

- 用户明确要求"全部 return error"，不使用 recover 中间件或 log.Fatal
- 用户明确要求"错误退出码 1"，符合 CLI 工具惯例
- 用户明确要求"分离用户输出和日志"，不使用双重输出
- 用户明确要求"顺便扫描其他拼写错误"，不局限于已知 3 处

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope

</deferred>

---

*Phase: 1-错误处理改进*
*Context gathered: 2026-06-06*
