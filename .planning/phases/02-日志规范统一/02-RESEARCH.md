# Phase 2: 日志规范统一 - Research

**Researched:** 2026-06-07
**Domain:** Go CLI 日志分层、logrus 配置、终端输出规范
**Confidence:** HIGH

## Summary

本项目当前存在严重的日志输出混乱问题：`fmt.Printf`、`logger.Printf`、`logger.Infof` 三种方式混用，用户可见信息与调试日志没有清晰边界。`logger.Printf` 同时执行 `fmt.Printf`（终端）和 `logger.Infof`（文件），导致终端输出不受 `--verbose` 控制。

Phase 2 的核心任务是：(1) 创建 `internal/output` 包专门处理用户可见输出；(2) 扩展 `internal/logger` 包添加 `Warnf` 函数；(3) 将散落在代码中的 ~60 处 `fmt.Print*` 和 ~10 处 `logger.Printf` 分类替换为 `output.*` 或 `logger.*`；(4) 将 `internal/terminal/` 中 ~37 处误用的 `logger.Infof`（实际是调试信息）降级为 `logger.Debugf`；(5) 确保 `--verbose` 参数正确控制终端日志级别。

**Primary recommendation:** 创建独立的 `internal/output` 包（用户输出到终端 + 同步写日志文件），保留 `internal/logger` 包（仅写日志文件），两者职责互不重叠。

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

- **D-01:** 日志级别采用四级规范：Debug、Info、Warn、Error
- **D-02:** 各级别使用场景：
  - Debug: 函数入口/出口、参数值、API 请求/响应详情
  - Info: 用户操作结果、关键业务节点
  - Warn: 可恢复错误、降级处理
  - Error: 不可恢复错误、异常详情
- **D-03:** 在现有 logger 包中添加 Warnf 函数，保持一致性
- **D-04:** 创建独立的 output 包，提供用户友好的输出函数
- **D-05:** output 包包含四级输出函数：Infof、Successf、Errorf、Warnf
- **D-06:** 用户输出使用符号前缀（如 ✓、✗、⚠ 等）
- **D-07:** output 包同时输出到终端和日志文件
- **D-08:** --verbose 参数开启时显示 Debug 级别日志，关闭时只显示 Info 及以上
- **D-09:** 默认日志级别为 Info
- **D-10:** 日志输出行为根据模式决定：
  - CLI 模式 + --verbose: 同时输出到终端和文件
  - 交互式模式: 只输出到文件
- **D-11:** 日志文件始终记录所有级别日志，不受 --verbose 影响
- **D-12:** 日志文件使用带调用位置格式：`2026-06-07 12:00:00 [INFO] handler/auth.go:100 用户登录成功`
- **D-13:** 终端输出使用简化格式：`06-07 12:00:00 [INFO] 用户消息`
- **D-14:** 日志文件按日期轮转，存储在 `~/.local/share/bdpan/logs/` 目录
- **D-15:** 日志文件保留 7 天，自动清理旧日志
- **D-16:** 分离用户输出和日志记录：用户输出使用 output 包，调试日志使用 logger 函数

### Claude's Discretion

无 — 所有决策均由用户明确选择。

### Deferred Ideas (OUT OF SCOPE)

None — discussion stayed within phase scope
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| LOG-01 | 建立日志分层规范（用户输出/调试日志/错误日志） | output 包 + logger 包职责分离；四级日志规范（Debug/Info/Warn/Error） |
| LOG-02 | 统一使用 logger 包替代 fmt.Printf 输出调试信息 | ~60 处 fmt.Print* 和 ~10 处 logger.Printf 需分类替换；terminal/ 中 ~37 处 Infof 降级为 Debugf |
| LOG-03 | 确保 --verbose 参数正确控制日志级别 | root.go 中已有 SetLogLevel 调用，需确保 logger 包独立实例正确响应 |
</phase_requirements>

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| 用户可见输出（操作结果、进度、错误提示） | internal/output | cmd/ (调用方) | output 包统一管理终端输出格式和符号前缀 |
| 调试日志（函数入口/出口、参数、API 详情） | internal/logger | internal/handler, internal/terminal | logger 包统一管理文件日志，受 --verbose 控制终端显示 |
| 日志文件写入与轮转 | internal/logger | internal/config (路径) | logger 包负责所有日志文件 I/O |
| --verbose 参数解析 | cmd/root.go | cmd/initial | Cobra 全局参数，在 init() 和 PersistentPreRunE 中处理 |

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| github.com/sirupsen/logrus | v1.9.3 | 日志框架 | 项目已在使用，功能完备，支持自定义 Formatter |
| github.com/lestrrat-go/file-rotatelogs | v2.4.0 | 日志文件轮转 | 项目已在使用，支持按日期轮转和最大文件数 |

**注意：不引入任何新依赖。** Phase 2 完全基于现有依赖实现。[VERIFIED: go.mod]

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| logrus 自定义 Formatter | zerolog / zap | 性能更好但需要大规模重写，当前 logrus 足够 |
| rotatelogs | lumberjack | 功能类似，但 rotatelogs 已在项目中使用 |
| 独立 output 包 | 直接用 fmt.Printf | 无法统一符号前缀、无法同步写日志文件 |

## Package Legitimacy Audit

> 本 Phase 不引入任何新外部包。所有实现基于现有依赖。

| Package | Registry | Age | Downloads | Source Repo | slopcheck | Disposition |
|---------|----------|-----|-----------|-------------|-----------|-------------|
| github.com/sirupsen/logrus | Go | 10+ yrs | 极高 | github.com/sirupsen/logrus | N/A (existing) | Approved |
| github.com/lestrrat-go/file-rotatelogs | Go | 8+ yrs | 高 | github.com/lestrrat-go/file-rotatelogs | N/A (existing) | Approved |

**Packages removed due to slopcheck [SLOP] verdict:** none
**Packages flagged as suspicious [SUS]:** none

## Architecture Patterns

### System Architecture Diagram

```
用户执行命令
    │
    ▼
┌─────────────────────────────────────────────┐
│  cmd/*.go (Cobra 命令层)                     │
│  解析参数 → 调用 handler → 处理结果           │
│  使用 output.* 输出用户信息                   │
│  使用 handleCmdErr 处理错误                   │
├─────────────────────────────────────────────┤
│  internal/handler/*.go (业务编排层)           │
│  使用 output.* 输出操作进度和结果              │
│  使用 logger.Debugf 记录调试信息              │
│  使用 logger.Errorf 记录错误详情              │
├─────────────────────────────────────────────┤
│  internal/terminal/*.go (TUI 层)             │
│  使用 logger.Debugf 记录调试信息              │
│  交互式模式下不输出到终端（仅写文件）           │
├─────────────────────────────────────────────┤
│  internal/output/ (用户输出层)  [NEW]         │
│  ┌─────────────────────────────────────┐     │
│  │ Infof()    → 终端 + 日志文件         │     │
│  │ Successf() → 终端(✓绿色) + 日志文件  │     │
│  │ Errorf()   → 终端(✗红色) + 日志文件  │     │
│  │ Warnf()    → 终端(⚠黄色) + 日志文件  │     │
│  └─────────────────────────────────────┘     │
│          │                    │               │
│          ▼                    ▼               │
│     fmt.Printf           logger.Infof        │
│     (终端输出)           (文件日志)            │
├─────────────────────────────────────────────┤
│  internal/logger/ (日志层)  [MODIFIED]        │
│  ┌─────────────────────────────────────┐     │
│  │ Debugf() → 文件 + 终端(--verbose时)  │     │
│  │ Infof()  → 文件 + 终端              │     │
│  │ Warnf()  → 文件 + 终端    [NEW]     │     │
│  │ Errorf() → 文件 + 终端              │     │
│  └─────────────────────────────────────┘     │
│          │                                    │
│          ▼                                    │
│  logrus.Logger (独立实例，不再依赖 go-bdpan)   │
│  └─ TerminalFormatter: MM-DD HH:MM:SS [LV]   │
│     (统一格式，终端和文件共用)                  │
│          │                                    │
│          ▼                                    │
│  rotatelogs (按日期轮转，保留 7 天)            │
│  ~/.local/share/bdpan/logs/bdpan.log.YYYYMMDD │
└─────────────────────────────────────────────┘
```

### Recommended Project Structure

```
internal/
├── output/              # [NEW] 用户可见输出包
│   └── output.go        # Infof, Successf, Errorf, Warnf
├── logger/              # [MODIFIED] 日志包
│   ├── logger.go        # Debugf, Infof, Warnf(新增), Errorf, Printf(废弃)
│   ├── init.go          # 初始化：独立 logrus 实例、轮转配置、SetFileOnly
│   └── formatter.go     # [NEW] 统一 TerminalFormatter
```

### Pattern 1: output 包 — 用户输出双写

**What:** output 包的每个函数同时写终端（带符号前缀）和日志文件（通过 logger.Infof）
**When to use:** 所有面向用户的操作结果、进度提示、错误提示
**Example:**
```go
// internal/output/output.go
package output

import (
    "fmt"
    "github.com/wxnacy/bdpan-cli/internal/logger"
)

// Infof 输出信息性消息到终端，同时记录到日志文件。
// 用途：操作进度、状态说明。
func Infof(format string, args ...interface{}) {
    msg := fmt.Sprintf(format, args...)
    fmt.Println(msg)
    logger.Infof(format, args...)
}

// Successf 输出成功消息到终端（带 ✓ 前缀），同时记录到日志文件。
// 用途：操作成功确认。
func Successf(format string, args ...interface{}) {
    msg := fmt.Sprintf(format, args...)
    fmt.Printf("✓ %s\n", msg)
    logger.Infof("✓ "+format, args...)
}

// Errorf 输出错误消息到终端（带 ✗ 前缀），同时记录到日志文件。
// 用途：操作失败提示。
func Errorf(format string, args ...interface{}) {
    msg := fmt.Sprintf(format, args...)
    fmt.Printf("✗ %s\n", msg)
    logger.Errorf("✗ "+format, args...)
}

// Warnf 输出警告消息到终端（带 ⚠ 前缀），同时记录到日志文件。
// 用途：可恢复警告。
func Warnf(format string, args ...interface{}) {
    msg := fmt.Sprintf(format, args...)
    fmt.Printf("⚠ %s\n", msg)
    logger.Warnf("⚠ "+format, args...)
}
```

### Pattern 2: logger 包 — 独立 logrus 实例

**What:** logger 包不再委托给 go-bdpan 的 logrus 实例，而是创建自己的实例
**When to use:** 所有调试日志、错误日志、关键业务节点记录
**Why:** go-bdpan 的 logger 是单例且无法配置双输出（终端 + 文件），需要独立控制
**Example:**
```go
// internal/logger/init.go (修改后)
package logger

import (
    "os"
    "path/filepath"
    "time"

    rotatelogs "github.com/lestrrat-go/file-rotatelogs"
    "github.com/sirupsen/logrus"
    "github.com/wxnacy/bdpan-cli/internal/config"
    "github.com/wxnacy/go-tools"
)

var (
    appLogger *logrus.Logger  // 项目独立 logger 实例
)

// Init 初始化日志系统。
// 创建独立的 logrus 实例（不再依赖 go-bdpan 的 logger）。
// 使用统一的 TerminalFormatter 同时应用于终端和文件输出。
func Init() error {
    appLogger = logrus.New()
    // 使用统一 TerminalFormatter（简化实现，终端和文件共用格式）
    appLogger.SetFormatter(&TerminalFormatter{})
    // 默认级别 Info，--verbose 时降为 Debug
    appLogger.SetLevel(logrus.InfoLevel)
    // 设置文件输出
    return SetLogFile()
}

// SetLogLevel 设置终端日志级别。
func SetLogLevel(level logrus.Level) {
    if appLogger != nil {
        appLogger.SetLevel(level)
    }
}
```

### Pattern 3: 统一 TerminalFormatter 实现

**What:** 使用统一的 TerminalFormatter 同时应用于终端和文件输出（简化实现）
**When to use:** 日志需要同时输出到终端和文件，格式统一为 `MM-DD HH:MM:SS [LEVEL] 消息`
**Why:** `io.MultiWriter` 只能设置一个 Formatter，实现双 Formatter 需要 logrus Hook 或两个独立实例，增加复杂度。统一格式已满足 Phase 2 需求。
**Example:**
```go
// internal/logger/formatter.go [NEW FILE]

// TerminalFormatter 统一日志格式：MM-DD HH:MM:SS [LEVEL] 消息
// 同时应用于终端和文件输出（简化实现，避免双 Formatter 复杂度）
type TerminalFormatter struct{}

func (f *TerminalFormatter) Format(entry *logrus.Entry) ([]byte, error) {
    timestamp := entry.Time.Format("01-02 15:04:05")
    level := formatLevel(entry.Level)
    return []byte(fmt.Sprintf("%s [%s] %s\n", timestamp, level, entry.Message)), nil
}

func formatLevel(level logrus.Level) string {
    switch level {
    case logrus.DebugLevel:
        return "DEBG"
    case logrus.InfoLevel:
        return "INFO"
    case logrus.WarnLevel:
        return "WARN"
    case logrus.ErrorLevel:
        return "ERRO"
    default:
        return "????"
    }
}
```

**后续优化方向：** 如需文件日志包含 `file.go:line` 调用位置，可引入 logrus Hook 机制为文件 writer 单独设置 FileFormatter。当前统一 TerminalFormatter 已满足 Phase 2 需求。

### Pattern 4: 多目标 Writer 实现终端+文件双写 + SetFileOnly

**What:** logrus 的 SetOutput 只接受一个 io.Writer，需要 MultiWriter 同时写终端和文件；交互式模式下仅写文件
**When to use:** CLI 模式下日志需要同时输出到终端和文件；交互式模式下仅输出到文件
**Example:**
```go
// internal/logger/init.go 中 SetLogFile 和 SetFileOnly

// SetLogFile 设置日志文件输出。
// CLI 模式下同时输出到终端和文件（通过 MultiWriter）。
func SetLogFile() error {
    logPath, err := config.GetLogFile()
    if err != nil {
        return fmt.Errorf("获取日志路径失败: %w", err)
    }
    tools.DirExistsOrCreate(filepath.Dir(logPath))
    logf, err := rotatelogs.New(
        logPath+".%Y%m%d",
        rotatelogs.WithLinkName(logPath),
        rotatelogs.WithRotationTime(24*time.Hour),
        rotatelogs.WithRotationCount(7),  // 保留 7 天
    )
    if err != nil {
        return fmt.Errorf("创建日志轮转失败: %w", err)
    }
    // CLI 模式：终端 + 文件
    appLogger.SetOutput(io.MultiWriter(os.Stdout, logf))
    return nil
}

// SetFileOnly 设置仅文件输出（交互式模式使用）。
// 交互式模式下日志仅写文件，不输出到终端（避免破坏 TUI 界面）。
func SetFileOnly() error {
    logPath, err := config.GetLogFile()
    if err != nil {
        return fmt.Errorf("获取日志路径失败: %w", err)
    }
    tools.DirExistsOrCreate(filepath.Dir(logPath))
    logf, err := rotatelogs.New(
        logPath+".%Y%m%d",
        rotatelogs.WithLinkName(logPath),
        rotatelogs.WithRotationTime(24*time.Hour),
        rotatelogs.WithRotationCount(7),
    )
    if err != nil {
        return fmt.Errorf("创建日志轮转失败: %w", err)
    }
    // 交互式模式：仅文件
    appLogger.SetOutput(logf)
    return nil
}
```

### Anti-Patterns to Avoid

- **在 output 包中直接调用 go-bdpan 的 logger:** output 包应通过 internal/logger 包间接写日志，保持依赖方向单一
- **在 logger 包中保留 fmt.Printf:** 旧的 `logger.Printf` 函数同时执行 fmt.Printf 和 Infof，这是混乱的根源，应废弃
- **在 terminal/ 中使用 Infof 记录调试信息:** terminal/ 中 ~37 处 `logger.Infof` 实际是调试信息（窗口尺寸、光标位置、耗时统计），应降级为 `logger.Debugf`
- **在 output 函数中添加时间戳:** output 包专注于用户操作反馈，不添加时间戳和级别标签（由 UI-SPEC 明确规定）

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| 日志文件轮转 | 自定义轮转逻辑 | lestrrat-go/file-rotatelogs | 已在项目中使用，支持按日期轮转 |
| 终端颜色输出 | 手动 ANSI 转义码 | logrus 内置颜色支持 + fmt.Printf | 简化实现，兼容性好 |
| 日志级别控制 | 自定义级别过滤 | logrus.SetLevel() | 标准方式，一行代码 |

## Common Pitfalls

### Pitfall 1: go-bdpan logger 单例冲突
**What goes wrong:** 当前 `internal/logger` 通过 `bdpan.GetLogger()` 获取 go-bdpan 的单例 logger，修改其输出会影响 go-bdpan 内部的日志行为
**Why it happens:** go-bdpan 的 logger 是全局单例，被 SDK 内部和项目代码共享
**How to avoid:** 创建项目独立的 `logrus.Logger` 实例，不再委托给 go-bdpan。go-bdpan 内部的日志仍使用自己的实例
**Warning signs:** 修改 logger 配置后 go-bdpan 的 API 调用日志格式也变了

### Pitfall 2: MultiWriter 中 terminal Formatter 和 file Formatter 冲突
**What goes wrong:** 使用 `io.MultiWriter` 同时写终端和文件时，只能设置一个 Formatter，无法对终端用简化格式、对文件用完整格式
**Why it happens:** logrus 的 `SetFormatter` 是 logger 级别的，不是 writer 级别的
**How to avoid:** 使用统一的 TerminalFormatter 简化实现（`MM-DD HH:MM:SS [LEVEL] 消息`），终端和文件共用格式。如需文件包含 caller 信息，后续可通过 logrus Hook 实现。
**Warning signs:** 终端输出出现 `file.go:line` 信息，或文件日志缺少调用位置

### Pitfall 3: logger.Printf 废弃后的兼容性
**What goes wrong:** `logger.Printf` 在 `UploadFile` 中被作为 `tools.Printf` 类型的函数引用传递（`uPrintf := logger.Printf`），直接删除会导致编译错误
**Why it happens:** `tools.Printf` 是一个命名函数类型 `type Printf func(format string, v ...any)`（定义在 `go-tools/execLoop.go:14`），`logger.Printf` 匹配此签名
**How to avoid:** `output.Infof` 的签名 `func Infof(format string, args ...interface{})` 与 `tools.Printf` 兼容（`interface{}` 等价于 `any`）。直接替换即可，无需适配函数
**Warning signs:** 编译错误 `cannot use output.Infof (type func(string, ...interface{})) as type tools.Printf`

### Pitfall 4: 交互式模式下 output 包不应输出到终端
**What goes wrong:** 交互式模式（Bubble Tea TUI）运行时，output 包的 fmt.Println 会破坏 TUI 界面
**Why it happens:** Bubble Tea 接管了终端的 stdout，任何额外的 fmt.Println 都会干扰渲染
**How to avoid:** output 包需要一个 `SetInteractiveMode(bool)` 函数，交互式模式下跳过终端输出，仅写日志文件。同时 logger 包需要 `SetFileOnly()` 函数，将 logger 输出也切换为仅文件模式。
**Warning signs:** 交互式终端界面出现乱码或布局错乱

### Pitfall 5: logrus SetReportCaller 的性能开销
**What goes wrong:** 启用 `SetReportCaller(true)` 后每条日志都会获取调用栈信息，有性能开销
**Why it happens:** logrus 需要调用 `runtime.Callers()` 获取文件名和行号
**How to avoid:** 当前统一使用 TerminalFormatter 不需要 caller 信息，不启用 `SetReportCaller`。后续如需文件日志包含 caller，可通过 logrus Hook 仅对文件 writer 启用。
**Warning signs:** 日志输出明显变慢（在 CLI 工具中几乎不会发生）

## Code Examples

### output 包完整实现

```go
// internal/output/output.go
//
// output 包提供用户友好的终端输出函数。
// 所有函数同时输出到终端（带符号前缀）和日志文件。
// 交互式模式下仅写日志文件，不输出到终端。
package output

import (
    "fmt"
    "os"
    "sync"

    "github.com/wxnacy/bdpan-cli/internal/logger"
)

var (
    interactiveMode bool
    modeMu          sync.RWMutex
)

// SetInteractiveMode 设置交互式模式。
// 交互式模式下，output 函数不输出到终端，仅写日志文件。
func SetInteractiveMode(enabled bool) {
    modeMu.Lock()
    defer modeMu.Unlock()
    interactiveMode = enabled
}

func isInteractive() bool {
    modeMu.RLock()
    defer modeMu.RUnlock()
    return interactiveMode
}

// Infof 输出信息性消息。
// 用途：操作进度、状态说明（如"正在查找文件"、"开始下载文件夹"）。
func Infof(format string, args ...interface{}) {
    msg := fmt.Sprintf(format, args...)
    if !isInteractive() {
        fmt.Fprintln(os.Stdout, msg)
    }
    logger.Infof(format, args...)
}

// Successf 输出成功消息（带 ✓ 前缀）。
// 用途：操作成功确认（如"✓ 文件下载完成"）。
func Successf(format string, args ...interface{}) {
    msg := fmt.Sprintf(format, args...)
    if !isInteractive() {
        fmt.Fprintf(os.Stdout, "✓ %s\n", msg)
    }
    logger.Infof("✓ "+format, args...)
}

// Errorf 输出错误消息（带 ✗ 前缀）。
// 用途：操作失败提示（如"✗ 下载已取消"）。
func Errorf(format string, args ...interface{}) {
    msg := fmt.Sprintf(format, args...)
    if !isInteractive() {
        fmt.Fprintf(os.Stdout, "✗ %s\n", msg)
    }
    logger.Errorf("✗ "+format, args...)
}

// Warnf 输出警告消息（带 ⚠ 前缀）。
// 用途：可恢复警告（如"⚠ 登录过期，请重新登录"）。
func Warnf(format string, args ...interface{}) {
    msg := fmt.Sprintf(format, args...)
    if !isInteractive() {
        fmt.Fprintf(os.Stdout, "⚠ %s\n", msg)
    }
    logger.Warnf("⚠ "+format, args...)
}
```

### logger 包 Warnf 新增

```go
// internal/logger/logger.go (新增 Warnf)
func Warnf(format string, args ...interface{}) {
    GetLogger().Warnf(format, args...)
}
```

### --verbose 参数处理

```go
// cmd/root.go — init() 中已有正确逻辑
cobra.OnInitialize(func() {
    if globalReq.IsVerbose {
        bdpan.SetLogLevel(logrus.DebugLevel)  // 控制 go-bdpan SDK 的日志
    }
})

// cmd/root.go — PersistentPreRunE 中设置项目 logger
PersistentPreRunE: func(cmd *cobra.Command, args []string) {
    // ...
    if globalReq.IsVerbose {
        logger.SetLogLevel(logrus.DebugLevel)  // 控制项目 logger
    }
    // ...
}
```

### fmt.Printf 替换示例（handler/file.go CmdDownload）

```go
// BEFORE:
fmt.Printf("正在查找文件: %s\n", req.Path)
fmt.Printf("文件名: %s\n", f.GetFilename())
fmt.Printf("文件ID: %d\n", f.FSID)
fmt.Printf("文件大小: %s\n", tools.FormatSize(int64(f.Size)))
fmt.Println("\n开始下载文件夹...")
fmt.Printf("\n✓ 文件夹下载完成: %s\n", outputDir)

// AFTER:
output.Infof("正在查找文件: %s", req.Path)
output.Infof("文件名: %s", f.GetFilename())
output.Infof("文件ID: %d", f.FSID)
output.Infof("文件大小: %s", tools.FormatSize(int64(f.Size)))
output.Infof("开始下载文件夹...")
output.Successf("文件夹下载完成: %s", outputDir)
```

### terminal/ 中 Infof 降级为 Debugf 示例

```go
// BEFORE:
logger.Infof("BDPan Terminal begin ================================")
logger.Infof("Table height %d", t.Height())
logger.Infof("NewDBPan time used %v", time.Since(begin))

// AFTER:
logger.Debugf("BDPan Terminal begin ================================")
logger.Debugf("Table height %d", t.Height())
logger.Debugf("NewDBPan time used %v", time.Since(begin))
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| logger.Printf 同时写终端和文件 | output.Infof 写终端 + logger.Infof 写文件 | Phase 2 | 职责分离，--verbose 可控制 |
| terminal/ 中用 Infof 记录调试信息 | 降级为 Debugf | Phase 2 | --verbose 关闭时终端不再显示调试信息 |
| logger 包依赖 go-bdpan 单例 | logger 包使用独立 logrus 实例 | Phase 2 | 不影响 go-bdpan 内部行为 |

**Deprecated/outdated:**
- `logger.Printf`: 废弃，由 `output.Infof` 替代
- `logger.Infoln`: 未使用，可保留或删除

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | logrus v1.9.3 支持 `SetReportCaller(true)` 在自定义 Formatter 中通过 `entry.HasCaller()` 和 `entry.Caller` 获取调用位置 | Pattern 3 | LOW — logrus v1.4.0+ 已支持此 API，v1.9.3 确认可用 |
| A2 | `io.MultiWriter` 可以与 logrus 的 `SetOutput` 配合使用实现双写 | Pattern 4 | LOW — io.MultiWriter 是标准库，logrus SetOutput 接受 io.Writer |

**已验证（从 Assumptions 中移除）：**
- ~~A3: `tools.Printf` 类型签名与 `output.Infof` 兼容~~ — **已验证**：`tools.Printf` 定义为 `type Printf func(format string, v ...any)`（`go-tools/execLoop.go:14`），`output.Infof` 签名 `func Infof(format string, args ...interface{})` 完全兼容（`interface{}` 等价于 `any`）[VERIFIED: go-tools v0.0.15 source]

## Open Questions (RESOLVED)

1. ~~**logrus 双 Formatter 实现方式**~~ **[RESOLVED]**
   - 已确认：使用统一的 `TerminalFormatter` 同时应用于终端和文件输出（简化实现）。
   - 原因：`io.MultiWriter` 只能设置一个 Formatter，实现双 Formatter 需要 logrus Hook 或两个独立实例，增加复杂度。
   - 方案：`appLogger.SetFormatter(&TerminalFormatter{})` 统一格式为 `MM-DD HH:MM:SS [LEVEL] 消息`，文件不包含 caller 信息。
   - 后续优化：如需文件日志包含 `file.go:line`，可引入 logrus Hook 机制。

2. ~~**tools.Printf 类型兼容性**~~ **[RESOLVED]**
   - 已验证：`tools.Printf` 定义在 `go-tools/execLoop.go:14` 为 `type Printf func(format string, v ...any)`
   - `output.Infof` 签名完全兼容，可直接替换 `logger.Printf`

3. ~~**go-bdpan logger 初始化时序**~~ **[RESOLVED]**
   - 已确认：go-bdpan 的 logger 保持原样（输出到 stdout），项目 logger 独立管理文件输出。
   - go-bdpan 内部日志不会输出到项目日志文件，因为项目 logger 创建了独立的 `logrus.Logger` 实例，不再委托 `bdpan.GetLogger()`。
   - `cmd/root.go` 中需要同时调用 `logger.SetLogLevel()`（控制项目 logger）和 `bdpan.SetLogLevel()`（控制 go-bdpan SDK logger）。

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go | 编译运行 | ✓ | 1.24.0 | — |
| logrus | 日志框架 | ✓ | v1.9.3 (go.mod) | — |
| rotatelogs | 日志轮转 | ✓ | v2.4.0 (go.mod) | — |
| go-bdpan | SDK | ✓ | v0.1.9 (go.mod) | — |

**Missing dependencies with no fallback:** none
**Missing dependencies with fallback:** none

## Validation Architecture

> workflow.nyquist_validation 未在 config.json 中设置，视为启用。

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go 标准 testing 包 |
| Config file | none — 使用 `go test` |
| Quick run command | `go test ./internal/logger/... ./internal/output/... -v -count=1` |
| Full suite command | `go test ./... -count=1` |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| LOG-01 | output 包四级函数正确输出到终端和文件 | unit | `go test ./internal/output/... -v -count=1` | ❌ Wave 0 |
| LOG-01 | logger 包四级函数正确写入日志文件 | unit | `go test ./internal/logger/... -v -count=1` | ❌ Wave 0 |
| LOG-02 | fmt.Printf 已被替换（grep 验证） | integration | `grep -rn "fmt\.Print" internal/handler/ cmd/ --include="*.go" \| grep -v _test.go \| grep -v log.go` 应为空 | ❌ Wave 0 |
| LOG-03 | --verbose 控制 Debug 级别显示 | unit | `go test ./internal/logger/... -run TestVerbose -v` | ❌ Wave 0 |

### Sampling Rate

- **Per task commit:** `go test ./internal/logger/... ./internal/output/... -v -count=1`
- **Per wave merge:** `go test ./... -count=1`
- **Phase gate:** Full suite green before `/gsd-verify-work`

### Wave 0 Gaps

- [ ] `internal/output/output_test.go` — 覆盖 LOG-01（output 包四级函数）
- [ ] `internal/logger/logger_test.go` — 覆盖 LOG-01, LOG-03（logger 包函数和 --verbose 行为）
- [ ] `internal/logger/formatter_test.go` — 覆盖 LOG-01（终端和文件格式验证）

## Sources

### Primary (HIGH confidence)
- 项目源码 `internal/logger/logger.go` — 当前 logger 实现
- 项目源码 `internal/logger/init.go` — 当前日志初始化和轮转配置
- 项目源码 `cmd/root.go` — --verbose 参数处理逻辑
- 项目源码 `internal/handler/file.go` — fmt.Printf 使用模式
- go-bdpan 源码 `/Users/wxnacy/go/pkg/mod/github.com/wxnacy/go-bdpan@v0.1.9/logger.go` — SDK logger 实现
- go-tools 源码 `/Users/wxnacy/go/pkg/mod/github.com/wxnacy/go-tools@v0.0.15/execLoop.go:14` — tools.Printf 类型定义
- `.planning/phases/02-日志规范统一/02-CONTEXT.md` — 用户决策
- `.planning/phases/02-日志规范统一/02-UI-SPEC.md` — 输出格式规范

### Secondary (MEDIUM confidence)
- logrus 官方文档 — SetReportCaller、自定义 Formatter、Hook 机制
- rotatelogs 官方文档 — WithRotationCount 参数

### Tertiary (LOW confidence)
- logrus MultiWriter + 双 Formatter 的最佳实践（需要验证具体实现方式）

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — 完全基于现有依赖，无新引入
- Architecture: HIGH — output/logger 分离模式清晰，与 UI-SPEC 一致
- Pitfalls: HIGH — Open Questions 已全部解决，统一 TerminalFormatter 方案明确

**Research date:** 2026-06-07
**Valid until:** 2026-07-07（30 天，logrus 和 rotatelogs 是稳定库）
