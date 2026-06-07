---
phase: 01-错误处理改进
plan: 02
subsystem: config
tags: [error-handling, panic-elimination, config, spelling-fix]

requires:
  - phase: null
    provides: null
provides:
  - "config.Get() 返回 (*Config, error)，配置未初始化时不再 panic"
  - "所有 config 层辅助函数（GetDBFile/GetCacheDir/GetLogFile）返回 error"
  - "handler/request、terminal/task、tasker/downloader 中无 panic"
  - "拼写错误全部修复（unkown→unknown, Wating→Waiting, getCredentialByInut→getCredentialByInput）"
affects: [01-03, 01-04, Phase 2-日志规范统一]

tech-stack:
  added: []
  patterns: [error-return-instead-of-panic, cascading-signature-update]

key-files:
  created: []
  modified:
    - internal/config/bdpan-cli.go
    - internal/config/credential.go
    - internal/config/access.go
    - internal/config/config.go
    - internal/handler/request.go
    - internal/handler/auth.go
    - internal/handler/file.go
    - internal/terminal/task.go
    - internal/terminal/bdpan.go
    - internal/tasker/downloader.go
    - internal/model/init.go
    - internal/logger/init.go
    - cmd/config.go
    - cmd/log.go
    - cmd/clean.go
    - cmd/root.go
    - cmd/initial/initApp.go
    - pkg/bdtools/file.go
    - examples/test/main.go

key-decisions:
  - "config.Get() 返回 (*Config, error) 而非保留 panic，让调用方决定如何处理配置缺失"
  - "GetDBFile/GetCacheDir/GetLogFile 统一返回 (string, error)，保持签名一致性"
  - "下游调用方在无法传播 error 时使用 panic 保持行为一致（如 model/init.go 的 InitSqlite）"
  - "terminal/task.go 的 String() 方法对 error 使用默认值 'unknown'，保证输出不中断"

patterns-established:
  - "error-return 模式: 所有可能失败的函数返回 error，不在库代码中 panic"
  - "级联签名更新: 修改核心函数签名时，必须同步更新所有调用方"

requirements-completed: [ERR-01, ERR-03]

duration: 25min
completed: 2026-06-07
---

# Plan 01-02: 消除 config/handler/terminal/tasker 层 panic 并修复拼写错误

**config.Get() 返回 error 替代 panic，下游 19 个文件级联更新，3 处拼写错误修复**

## Performance

- **Duration:** 25 min
- **Started:** 2026-06-07T12:35:00+08:00
- **Completed:** 2026-06-07T13:00:00+08:00
- **Tasks:** 2
- **Files modified:** 19

## Accomplishments
- config.Get() 改为返回 (*Config, error)，消除项目中最广泛调用的 panic 入口
- GetDBFile/GetCacheDir/GetLogFile 统一返回 (string, error)，签名一致
- handler/request.go、terminal/task.go、tasker/downloader.go 中 0 处 panic
- 修复 3 处拼写错误: unkown→unknown, Wating→Waiting, getCredentialByInut→getCredentialByInput
- StatusWating 常量重命名为 StatusWaiting，同步更新 bdpan.go 引用

## Task Commits

Each task was committed atomically:

1. **Task 1: 消除 config 层 panic** - `b89f592` (fix)
2. **Task 2: 消除 handler/terminal/tasker panic 并修复拼写** - `556561a` (fix)

## Files Created/Modified
- `internal/config/bdpan-cli.go` - Get() 返回 (*Config, error)
- `internal/config/credential.go` - getCredentialPath() 替换 panic 为 return error
- `internal/config/access.go` - getAccessPath() 替换 panic 为 return error
- `internal/config/config.go` - GetDBFile/GetCacheDir/GetLogFile 返回 (string, error)
- `internal/handler/request.go` - GetRequest() 返回 (*Request, error)，GetConfigPath() 返回 (string, error)
- `internal/handler/auth.go` - getCredentialByInut→getCredentialByInput，config.Get() error 处理
- `internal/handler/file.go` - 3 处 GetCacheDir() 调用更新为处理 error
- `internal/terminal/task.go` - GetTypeString/GetStatusString 返回 (string, error)，修复拼写
- `internal/terminal/bdpan.go` - StatusWating→StatusWaiting
- `internal/tasker/downloader.go` - DownloadFile/BuildTasks/BeforeRun 返回 error
- `internal/model/init.go` - GetDBFile() error 处理
- `internal/logger/init.go` - GetLogFile() error 处理
- `cmd/config.go` - config.Get() error 处理
- `cmd/log.go` - GetLogFile() error 处理
- `cmd/clean.go` - GetCacheDir() error 处理
- `cmd/root.go` - GetRequest() error 处理
- `cmd/initial/initApp.go` - GetRequest/GetConfigPath/GetCacheDir/GetLogFile error 处理
- `pkg/bdtools/file.go` - GetCacheDir() error 处理
- `examples/test/main.go` - config.Get() error 处理

## Decisions Made
- config.Get() 返回 error 而非保留 panic，让调用方决定如何处理配置缺失
- 下游调用方（如 model/init.go 的 InitSqlite）在无法优雅传播 error 时保留 panic，保持行为一致
- terminal/task.go 的 String() 方法对 GetTypeString/GetStatusString 的 error 使用空字符串默认值，保证输出不中断
- 修复拼写时同步更新常量名（StatusWating→StatusWaiting），避免后续引用混淆

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
- model/init.go 中 `err` 变量重复声明：config.GetDBFile() 返回 error 后，与后续 `var err error` 冲突。移除冗余的 `var err error` 声明解决。
- handler/request.go 编辑时意外产生重复函数：Write 工具重写整个文件解决。

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- ERR-01（消除 panic）和 ERR-03（修复拼写）已完成
- config 层和 handler/terminal/tasker 层 panic 已全部消除
- 为后续 phase（01-03 剩余 panic、01-04 cmd 层统一错误处理）奠定基础

---
*Phase: 01-错误处理改进*
*Completed: 2026-06-07*
