# Phase 2: 日志规范统一 - Context

**Gathered:** 2026-06-07
**Status:** Ready for planning

<domain>
## Phase Boundary

建立清晰的日志分层规范，分离用户输出与调试日志，统一日志格式，确保 `--verbose` 参数正确控制日志级别。

**范围限制：** 不涉及测试覆盖（Phase 3）、代码重构（Phase 4）、安全与依赖清理（Phase 5）。

**Requirements:** LOG-01, LOG-02, LOG-03

**验收标准:**
- 用户输出与调试日志分离
- --verbose 控制调试日志显示
- 日志格式统一

</domain>

<decisions>
## Implementation Decisions

### 日志级别规范

- **D-01:** 日志级别采用四级规范：Debug、Info、Warn、Error
- **D-02:** 各级别使用场景：
  - Debug: 函数入口/出口、参数值、API 请求/响应详情
  - Info: 用户操作结果、关键业务节点
  - Warn: 可恢复错误、降级处理
  - Error: 不可恢复错误、异常详情
- **D-03:** 在现有 logger 包中添加 Warnf 函数，保持一致性

### 用户输出函数

- **D-04:** 创建独立的 output 包，提供用户友好的输出函数
- **D-05:** output 包包含四级输出函数：Infof、Successf、Errorf、Warnf
- **D-06:** 用户输出使用符号前缀（如 ✓、✗、⚠ 等）
- **D-07:** output 包同时输出到终端和日志文件

### --verbose 行为

- **D-08:** --verbose 参数开启时显示 Debug 级别日志，关闭时只显示 Info 及以上
- **D-09:** 默认日志级别为 Info
- **D-10:** 日志输出行为根据模式决定：
  - CLI 模式 + --verbose: 同时输出到终端和文件
  - 交互式模式: 只输出到文件
- **D-11:** 日志文件始终记录所有级别日志，不受 --verbose 影响

### 日志格式规范

- **D-12:** 日志文件使用带调用位置格式：`2026-06-07 12:00:00 [INFO] handler/auth.go:100 用户登录成功`
- **D-13:** 终端输出使用简化格式：`06-07 12:00:00 [INFO] 用户消息`
- **D-14:** 日志文件按日期轮转，存储在 `~/.local/share/bdpan/logs/` 目录
- **D-15:** 日志文件保留 7 天，自动清理旧日志

### fmt.Printf/Println 处理

- **D-16:** 分离用户输出和日志记录：用户输出使用 output 包，调试日志使用 logger 函数

### Claude's Discretion

无 — 所有决策均由用户明确选择。

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### 项目架构与规范
- `.planning/codebase/ARCHITECTURE.md` — 系统分层架构、组件职责、数据流
- `.planning/codebase/CONVENTIONS.md` — 代码规范、日志规范、命名规范
- `.planning/codebase/CONCERNS.md` — 已知技术债务、日志输出混乱问题
- `.planning/codebase/STACK.md` — 技术栈、关键依赖

### 需求与路线图
- `.planning/REQUIREMENTS.md` — LOG-01, LOG-02, LOG-03 需求定义
- `.planning/ROADMAP.md` — Phase 2 目标和验收标准
- `.planning/PROJECT.md` — 项目核心价值和约束

### 关键源文件（需修改）
- `internal/logger/logger.go` — 现有日志包，需要添加 Warnf 函数
- `internal/handler/file.go` — 大量 fmt.Printf 和 logger.Printf 混用（约 30 处）
- `internal/handler/auth.go:149,156,157` — 使用 fmt.Printf 输出登录信息
- `internal/logger/logger.go:31` — logger 内部也用 fmt.Printf
- `cmd/root.go` — 全局参数定义，--verbose 参数处理

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `internal/logger/logger.go` — 已有的日志包，支持 Debugf/Infof/Errorf/Printf，可扩展
- `cmd/root.go:handleCmdErr` — 已存在的统一错误处理函数，可参考日志输出模式
- `internal/config/config.go:Get().DataDir` — 数据目录路径，用于日志文件存储

### Established Patterns
- **日志框架**: 使用 logrus 作为日志库，通过 internal/logger 包封装全局日志函数
- **单例模式**: 多个 handler 使用全局单例模式，日志函数应保持一致性
- **错误包装**: 代码中已使用 fmt.Errorf + %w 模式，日志记录应配合使用

### Integration Points
- `cmd/*.go` 各命令的 Run/RunE 函数: 需要替换 fmt.Printf 为 output 包函数
- `internal/handler/*.go`: 业务层函数需要使用 logger 函数记录调试信息
- `internal/logger/logger.go`: 需要扩展 Warnf 函数

</code_context>

<specifics>
## Specific Ideas

- 用户明确要求"四级规范 (Debug/Info/Warn/Error)"，不使用三级规范
- 用户明确要求"创建 output 包"，不直接使用 fmt.Println
- 用户明确要求"符号前缀"，使用 ✓、✗、⚠ 等符号
- 用户明确要求"根据模式决定"日志输出行为，CLI 模式和交互式模式不同
- 用户明确要求"按日期轮转"日志文件，保留 7 天

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope

</deferred>

---

*Phase: 2-日志规范统一*
*Context gathered: 2026-06-07*
