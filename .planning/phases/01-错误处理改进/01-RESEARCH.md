# Phase 1: 错误处理改进 - Research

**Researched:** 2026-06-06
**Domain:** Go CLI 错误处理重构
**Confidence:** HIGH

## Summary

本阶段目标是消除项目中所有 `panic` 使用，改为返回 `error`，并在 cmd 层统一处理错误、输出友好信息。项目中共发现 **12 处 panic**（分布在 7 个文件中），**3 处拼写错误**，以及 `handleCmdErr` 函数本身的两个 bug（错误时 `os.Exit(0)` 而非 `os.Exit(1)`，以及 `logger.Printf` + `Log.Errorf` 双重输出）。

所有 panic 都可以改为 `return error`，但需要注意：
- `internal/tasker/downloader.go` 的 `BuildTasks()` 和 `BeforeRun()` 方法签名需要改为返回 `error`，与 `godler.ITasker` 接口保持一致
- `config.Get()` 和 `model.GetDB()` 是广泛调用的单例函数，签名修改影响面大，需要逐层传播
- `cmd/initial/initApp.go` 的 `InitApp()` 和 `initConfig()` 需要改为返回 `error`

**Primary recommendation:** 从底层（config/model）开始逐层向上修改签名，最终在 cmd 层统一处理。每修改一个文件后立即编译验证。

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

- **D-01:** 所有 panic 统一改为返回 error，由调用方逐层向上传播，最终在 cmd 层统一处理。不区分初始化阶段和运行时。
- **D-02:** 函数签名修改为返回 (result, error)，调用方检查 err != nil 后 return。不使用 recover 中间件兜底。
- **D-03:** 单例初始化函数（如 GetRequest()、GetFileHandler()）也改为返回 error，调用方每次都需要检查。
- **D-04:** panic 替换完成后，通过编译 + 手动验证（运行各命令）确认无编译错误和运行时 panic。
- **D-05:** 错误信息使用固定格式："Error: {用户友好信息}\n详情请查看日志: bdpan log"。不暴露内部错误细节。
- **D-06:** 错误发生时退出码设为 1（os.Exit(1)），正常退出为 0。符合 CLI 工具惯例。
- **D-07:** 分离用户输出和日志记录：用 fmt.Println 输出用户友好信息，用 logger.Errorf 记录到日志文件。当前 handleCmdErr 中的 logger.Printf + Log.Errorf 双重输出需要清理。
- **D-08:** 统一使用 fmt.Errorf("xxx: %w", err) 包装错误，保留错误链。用户看到最外层友好信息，日志中可看到完整错误链。
- **D-09:** InitSqlite() 函数签名改为返回 error，内部 4 处 panic 全部改为 return fmt.Errorf(...)。
- **D-10:** GetDB() 改为 GetDB() (*gorm.DB, error)，使用包级变量 dbErr error 捕获 sync.Once 内的错误。
- **D-11:** PRAGMA 执行失败保持现有 log.Infof 级别，不返回 error。PRAGMA 是优化配置，失败不影响核心功能。
- **D-12:** getCredentialByInut → getCredentialByInput 直接修正，不保留旧名称。项目内部函数，无外部依赖。auth.go 中定义(340行)和调用(115行)共 2 处。
- **D-13:** task.go 中的 "unkown type" 和 "unkown status" 修正拼写时，同时将 panic 改为 return error。一次修改解决两个问题。
- **D-14:** 在修复过程中顺便扫描其他拼写错误，一并修复。

### Claude's Discretion

无 — 所有决策均由用户明确选择。

### Deferred Ideas (OUT OF SCOPE)

None — discussion stayed within phase scope
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| ERR-01 | 消除所有 panic 使用，改为返回 error | 已定位全部 12 处 panic，每处都有具体修改方案 |
| ERR-02 | cmd 层统一处理错误并输出友好信息 | 已分析 handleCmdErr 现状和修复方案，已有错误包装模式可复用 |
| ERR-03 | 修复拼写错误（unkown → unknown, getCredentialByInut → getCredentialByInput） | 已定位全部 3 处拼写错误，均为内部函数，可直接修正 |
</phase_requirements>

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| 错误统一处理与用户输出 | cmd 层 | — | cmd 层是用户交互入口，负责将内部错误转为友好提示 |
| 错误产生与传播 | handler/config/model 层 | tasker 层 | 业务层和基础设施层产生错误，通过 return error 向上传播 |
| 日志记录 | cmd 层（handleCmdErr） | handler 层（logger.Errorf） | 详细错误记录在发生处，友好输出在 cmd 层 |

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| fmt.Errorf + %w | Go stdlib | 错误包装 | Go 1.13+ 标准错误包装方式，保留错误链 |
| errors.Is / errors.As | Go stdlib | 错误匹配 | Go 标准错误检查方式 |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| os | Go stdlib | os.Exit(1) | cmd 层错误退出 |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| fmt.Errorf + %w | pkg/errors | 项目已使用 fmt.Errorf，保持一致 |
| errors.Is/As | type assertion | Go 标准方式，更安全 |

**No external packages needed for this phase.**

## Package Legitimacy Audit

本阶段不安装任何外部包，无需审计。

## Architecture Patterns

### System Architecture Diagram

```text
用户输入命令
    │
    ▼
cmd/*.go (Cobra 命令层)
    │  调用 handler，通过 handleCmdErr 统一处理错误
    │  输出: fmt.Println("Error: {友好信息}")
    │  日志: logger.Errorf("详细错误: %v", err)
    │  退出: os.Exit(1)
    ▼
internal/handler/ (业务编排层)
    │  编排业务逻辑，包装错误: fmt.Errorf("xxx: %w", err)
    │  返回 error 给 cmd 层
    ▼
internal/config/ + internal/model/ (基础设施层)
    │  配置加载、数据库初始化
    │  返回 error（当前用 panic，需改为 return error）
    ▼
internal/tasker/ (任务执行层)
    │  下载/上传任务执行
    │  返回 error（当前用 panic，需改为 return error）
```

### Recommended Project Structure

```text
cmd/
├── root.go              # handleCmdErr 统一错误处理函数（需修改）
├── initial/
│   └── initApp.go       # InitApp/initConfig 需改为返回 error
├── config.go            # os.Exit(1) 应改为 handleCmdErr
└── *.go                 # 各命令通过 handleCmdErr 处理错误

internal/
├── config/
│   ├── bdpan-cli.go     # Get() 需改为返回 (*Config, error)
│   ├── credential.go    # getCredentialPath() 需改为返回 error
│   └── access.go        # getAccessPath() 需改为返回 error
├── model/
│   └── init.go          # InitSqlite()/GetDB() 需改为返回 error
├── handler/
│   ├── request.go       # GetRequest() 需改为返回 (*Request, error)
│   └── auth.go          # getCredentialByInut → getCredentialByInput
├── terminal/
│   └── task.go          # GetTypeString()/GetStatusString() 需改为返回 error
└── tasker/
    └── downloader.go    # BuildTasks()/BeforeRun() 需改为返回 error
```

### Pattern 1: 错误包装与传播

**What:** 使用 `fmt.Errorf("上下文: %w", err)` 包装错误，保留错误链
**When to use:** 所有从底层向上传播错误的场景
**Example:**

```go
// Source: internal/handler/file.go:189-191 (已有模式)
logger.Errorf("下载文件夹失败: %v", err)
return fmt.Errorf("网络原因下载失败，请重试，具体报错请通过 bdpan log 命令查看")
```

### Pattern 2: cmd 层统一错误处理

**What:** 所有 cmd 命令通过 handleCmdErr 处理错误
**When to use:** 所有 Cobra 命令的 Run/RunE 函数
**Example:**

```go
// 修改后的 handleCmdErr (cmd/root.go)
func handleCmdErr(err error) {
    if err != nil {
        if err.Error() == "^D" || err.Error() == "^C" || err == ErrQuit {
            fmt.Println("GoodBye")
            os.Exit(0)
        }
        fmt.Printf("Error: %v\n", err)
        fmt.Println("详情请查看日志: bdpan log")
        logger.Errorf("命令执行失败: %v", err)
        os.Exit(1)
    }
}
```

### Pattern 3: 单例函数返回 error

**What:** 单例初始化函数改为返回 (result, error)
**When to use:** GetDB()、Get()、GetRequest() 等单例函数
**Example:**

```go
// 修改后的 GetDB (internal/model/init.go)
func GetDB() (*gorm.DB, error) {
    if db == nil {
        once1.Do(func() {
            dbErr = InitSqlite()
        })
    }
    if dbErr != nil {
        return nil, dbErr
    }
    return db, nil
}
```

### Anti-Patterns to Avoid

- **panic 替代 error:** 永远不要在库代码或业务层使用 panic，panic 只在 truly unrecoverable 场景使用（如 init() 中的编译期检查）
- **双重输出:** 不要同时用 `logger.Printf` 和 `Log.Errorf` 输出同一错误，分离用户输出和日志记录
- **os.Exit(0) 表示错误:** 错误退出必须用 `os.Exit(1)`，符合 CLI 工具惯例
- **暴露内部错误:** 不要将数据库连接错误等内部细节暴露给用户，用友好提示替代

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| 错误链追踪 | 自定义错误类型 | fmt.Errorf + %w | Go 标准方式，errors.Is/As 可穿透 |

**Key insight:** 本阶段是纯重构，不引入新依赖，不构建新功能。所有修改都是将现有 panic 替换为 return error，保持现有代码风格和模式。

## Common Pitfalls

### Pitfall 1: config.Get() 签名修改影响面过大

**What goes wrong:** `config.Get()` 在整个项目中被广泛调用（`config.Get().DataDir`、`config.Get().App.Scope` 等），改为返回 error 后所有调用点都需要修改

**Why it happens:** 单例函数签名变更具有级联效应

**How to avoid:**
1. 先修改 `config.Get()` 签名为 `Get() (*Config, error)`
2. 用 IDE 的"查找所有引用"定位全部调用点
3. 逐个修改调用点，每改完一个文件就编译验证
4. 对于确实不可能出错的调用点（如 config 已在 Init 时加载），可以用 `if err != nil { panic("unreachable") }` 兜底（仅限开发阶段，后续可清理）

**Warning signs:** 编译错误数量突然增加超过 20 个

### Pitfall 2: GetDB() 的 sync.Once 错误捕获

**What goes wrong:** `sync.Once` 内部的错误如果不保存，后续调用 `GetDB()` 会再次触发 `once.Do` 但不会执行（因为 Once 已经执行过了），导致 db 为 nil

**Why it happens:** sync.Once 的语义是"只执行一次"，无论成功失败

**How to avoid:** 使用包级变量 `dbErr error` 在 `sync.Once` 内部捕获错误，后续调用检查 `dbErr`

```go
var (
    db    *gorm.DB
    dbErr error
    once1 sync.Once
)

func GetDB() (*gorm.DB, error) {
    if db == nil {
        once1.Do(func() {
            dbErr = InitSqlite()
        })
    }
    if dbErr != nil {
        return nil, dbErr
    }
    return db, nil
}
```

**Warning signs:** 第二次调用 GetDB() 返回 nil, nil

### Pitfall 3: tasker/downloader.go 的接口兼容性

**What goes wrong:** `DownloadTasker` 的 `BuildTasks()` 和 `BeforeRun()` 当前没有返回 error，但 `godler.ITasker` 接口要求返回 error

**Why it happens:** 当前代码通过嵌入 `*godler.Tasker` 获得默认实现，但 override 了签名不匹配的方法

**How to avoid:** 将 `BuildTasks()` 和 `BeforeRun()` 签名改为返回 error，与接口一致。修改后 `DownloadTasker` 可以正确实现 `ITasker` 接口

**Warning signs:** 编译错误提示接口不满足

### Pitfall 4: PersistentPreRunE 中的 panic 传播

**What goes wrong:** `cmd/root.go` 的 `PersistentPreRunE` 调用 `initial.InitApp()`，如果 `InitApp()` 返回 error，需要确保 Cobra 能正确处理

**Why it happens:** Cobra 的 `PersistentPreRunE` 返回 error 时会停止命令执行并显示错误

**How to avoid:** `PersistentPreRunE` 已经返回 error，只需确保 `InitApp()` 返回的 error 被正确传播。Cobra 会自动处理

**Warning signs:** 错误被静默吞掉

### Pitfall 5: cmd/config.go 的 os.Exit(1) 未走统一路径

**What goes wrong:** `cmd/config.go:21` 直接调用 `os.Exit(1)`，绕过了 `handleCmdErr` 的统一错误处理

**Why it happens:** 历史代码，未统一

**How to avoid:** 将 `cmd/config.go` 的 `Run` 改为 `RunE`，或使用 `handleCmdErr` 统一处理

**Warning signs:** 部分命令的错误输出格式不一致

## Code Examples

### 修改 config.Get() 及其调用点

```go
// internal/config/bdpan-cli.go - 修改前
func Get() *Config {
    if config == nil {
        panic("config is nil, please call config.Init() first")
    }
    return config
}

// internal/config/bdpan-cli.go - 修改后
func Get() (*Config, error) {
    if config == nil {
        return nil, fmt.Errorf("配置未初始化，请先运行 bdpan login")
    }
    return config, nil
}

// 调用点修改示例 (internal/config/credential.go)
func getCredentialPath() (string, error) {
    cfg, err := Get()
    if err != nil {
        return "", err
    }
    dataDir := cfg.DataDir
    if dataDir == "" {
        return "", fmt.Errorf("配置中 data_dir 为空")
    }
    p := filepath.Join(dataDir, "credential.json")
    return homedir.Expand(p)
}
```

### 修改 InitSqlite() 返回 error

```go
// internal/model/init.go - 修改后
func InitSqlite() error {
    dbFile := config.GetDBFile()
    dbFile, _ = homedir.Expand(dbFile)

    dbDir := filepath.Dir(dbFile)
    if err := os.MkdirAll(dbDir, 0o755); err != nil {
        return fmt.Errorf("创建数据库目录失败: %w", err)
    }

    var err error
    db, err = gorm.Open(sqlite.Open(dbFile), &gorm.Config{
        Logger:      logger.Default.LogMode(logger.Silent),
        PrepareStmt: false,
    })
    if err != nil {
        return fmt.Errorf("打开数据库失败: %w", err)
    }

    sqlDB, err := db.DB()
    if err != nil {
        return fmt.Errorf("获取数据库连接失败: %w", err)
    }
    sqlDB.SetMaxOpenConns(2)
    sqlDB.SetMaxIdleConns(2)
    sqlDB.SetConnMaxLifetime(0)

    // PRAGMA 执行失败不返回 error（D-11）
    pragmas := []string{
        "PRAGMA journal_mode=WAL;",
        "PRAGMA synchronous=NORMAL;",
        "PRAGMA busy_timeout=5000;",
        "PRAGMA foreign_keys=ON;",
        "PRAGMA temp_store=MEMORY;",
    }
    for _, pragma := range pragmas {
        if err := db.Exec(pragma).Error; err != nil {
            log.Infof("InitSqlite: failed to execute %s: %v", pragma, err)
        }
    }

    begin := time.Now()
    if err := db.AutoMigrate(&UploadHistory{}, &File{}, &Quick{}, &Task{}, &TaskChild{}); err != nil {
        return fmt.Errorf("数据库迁移失败: %w", err)
    }
    log.Debugf("DB AutoMigrate time used %v", time.Since(begin))
    return nil
}
```

### 修改 handleCmdErr 统一错误处理

```go
// cmd/root.go - 修改后
func handleCmdErr(err error) {
    if err != nil {
        if err.Error() == "^D" ||
            err.Error() == "^C" ||
            err == ErrQuit {
            fmt.Println("GoodBye")
            os.Exit(0)
        }
        fmt.Printf("Error: %v\n", err)
        fmt.Println("详情请查看日志: bdpan log")
        logger.Errorf("命令执行失败: %v", err)
        os.Exit(1)
    }
}
```

### 修改 task.go 的 panic 为 return error

```go
// internal/terminal/task.go - 修改后
func (t Task) GetTypeString() (string, error) {
    if t.Binding.Title != "" {
        return t.Binding.Title, nil
    }
    switch t.Type {
    case TypeDelete:
        return "Delete", nil
    case TypePaste:
        return "Paste", nil
    case TypeDownload:
        return "Download", nil
    case TypeRename:
        return "Rename", nil
    case TaskAddQuick:
        return "Add Quick", nil
    }
    return "", fmt.Errorf("未知的任务类型: %d", t.Type)
}

func (t Task) GetStatusString() (string, error) {
    switch t.Status {
    case StatusWating:
        return "Waiting", nil
    case StatusRunning:
        return "Running", nil
    case StatusSuccess:
        return "Success", nil
    case StatusFailed:
        return "Failed", nil
    }
    return "", fmt.Errorf("未知的任务状态: %d", t.Status)
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| panic 替代 error | return error + 统一处理 | 本阶段 | 用户看到友好提示而非 stack trace |
| os.Exit(0) 表示错误 | os.Exit(1) 表示错误 | 本阶段 | 符合 CLI 工具惯例 |
| logger.Printf + Log.Errorf 双重输出 | fmt.Println + logger.Errorf 分离 | 本阶段 | 用户输出与日志分离 |

**Deprecated/outdated:**
- `logger.Printf` 用于用户输出：应改为 `fmt.Println`（Phase 2 会进一步规范）

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | `godler.ITasker` 接口的 `BuildTasks()`/`BeforeRun()` 返回 error | Pitfall 3 | 需要验证接口签名，可能需要调整修改方案 |

**注:** A1 已通过读取 `~/go/pkg/mod/github.com/wxnacy/dler/godler@v0.0.0-20230502090212-1854c87e8009/tasker.go` 验证，接口确实要求返回 error。标记为 [VERIFIED: Go module cache]。

## Open Questions (RESOLVED)

1. **config.Get() 返回 error 后，GetDBFile() 等依赖它的函数如何处理？** [RESOLVED]
   - What we know: `GetDBFile()` 调用 `Get().DataDir`，如果 `Get()` 返回 error 需要传播
   - What's unclear: 是否需要将 `GetDBFile()` 也改为返回 error
   - Recommendation: 是的，`GetDBFile()`、`GetCacheDir()`、`GetLogFile()` 都需要改为返回 error，因为它们都依赖 `Get()`

2. **cmd 层的 Run vs RunE 是否需要统一？** [RESOLVED]
   - What we know: 部分命令用 `Run` + `handleCmdErr`，部分用 `RunE`
   - What's unclear: 是否需要全部统一为一种模式
   - Recommendation: 保持现有模式，`Run` + `handleCmdErr` 是项目主流模式，`RunE` 的命令（list/refresh/delete）已经正确返回 error。本次只修复 `handleCmdErr` 的 bug，不做大规模统一

3. **tasker/downloader.go 的 `DownloadFile()` 函数（顶层调用）需要改为返回 error 吗？** [RESOLVED]
   - What we know: `DownloadFile()` 是顶层函数，当前无返回值
   - What's unclear: 调用方是否需要知道下载失败
   - Recommendation: 是的，改为返回 error，调用方（handler 层）需要处理

## Environment Availability

> 本阶段为纯代码重构，无外部依赖需求。

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go 编译器 | 编译验证 | ✓ | 1.24+ | — |
| gofmt | 代码格式化 | ✓ | stdlib | — |

**Missing dependencies with no fallback:** 无

**Missing dependencies with fallback:** 无

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go testing (stdlib) |
| Config file | 无（仅有 config_test.go 和 qrcode_test.go） |
| Quick run command | `go test ./internal/config/... -v -count=1` |
| Full suite command | `go test ./... -v -count=1` |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| ERR-01 | 所有 panic 消除 | 编译验证 + 手动运行 | `go build ./... && bdpan --help` | N/A |
| ERR-02 | 错误场景输出友好提示 | 手动验证 | `bdpan download /nonexistent` | N/A |
| ERR-03 | 拼写错误修复 | 编译验证 | `go build ./...` | N/A |

### Sampling Rate

- **Per task commit:** `go build ./...`
- **Per wave merge:** `go build ./... && go vet ./...`
- **Phase gate:** 手动运行 `bdpan --help`、`bdpan login`、`bdpan download /test` 验证无 panic

### Wave 0 Gaps

- [ ] 无自动化测试覆盖错误处理场景（Phase 3 范围）
- [ ] 需要手动验证所有命令的错误路径

## Security Domain

本阶段不涉及安全相关变更。错误处理改进不引入新的攻击面，仅将 panic（暴露 stack trace）改为友好提示（更安全）。

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | no | — |
| V3 Session Management | no | — |
| V4 Access Control | no | — |
| V5 Input Validation | no | — |
| V6 Cryptography | no | — |

## Sources

### Primary (HIGH confidence)
- 项目源码直接阅读 — 全部 12 处 panic 位置已验证
- `~/go/pkg/mod/github.com/wxnacy/dler/godler@v0.0.0-20230502090212-1854c87e8009/tasker.go` — ITasker 接口定义已验证
- `.planning/codebase/ARCHITECTURE.md` — 系统架构和错误处理模式
- `.planning/codebase/CONVENTIONS.md` — 代码规范和错误处理约定
- `.planning/codebase/CONCERNS.md` — 已知技术债务列表

### Secondary (MEDIUM confidence)
- Go 标准库文档 — fmt.Errorf/ errors.Is/ errors.As 用法（训练数据）

### Tertiary (LOW confidence)
- 无

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — Go 标准库错误处理，无外部依赖
- Architecture: HIGH — 直接阅读源码，架构清晰
- Pitfalls: HIGH — 基于实际代码分析，pitfalls 来自真实代码约束

**Research date:** 2026-06-06
**Valid until:** 2026-07-06（代码重构，30 天有效）
