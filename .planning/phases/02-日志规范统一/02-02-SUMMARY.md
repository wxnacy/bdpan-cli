---
phase: 02-日志规范统一
plan: 02
subsystem: infra
tags: [logging, output, verbose, cobra, cmd]

# Dependency graph
requires:
  - phase: 02-日志规范统一
    provides: logger 包双 logrus 实例架构、output 包四级用户输出函数、SetFileOnly 函数
provides:
  - cmd 层所有用户可见日志使用 output 包统一输出
  - --verbose 参数同时控制项目 logger 和 go-bdpan SDK logger 级别
  - 交互式模式启动前自动调用 SetFileOnly() 停止终端日志
affects: [02-日志规范统一, cmd, handler]

# Tech tracking
tech-stack:
  added: []
  patterns: [output/logger 职责分离, --verbose 双 logger 控制, 交互式模式 SetFileOnly]

key-files:
  created: []
  modified:
    - cmd/root.go
    - cmd/rename.go
    - cmd/syncExec.go
    - cmd/log.go

key-decisions:
  - "cmd 层用户可见输出使用 output 包（Infof/Successf/Errorf/Warnf），直接终端输出保留 fmt"
  - "--verbose 参数在 PersistentPreRunE 中统一设置项目 logger 和 go-bdpan SDK logger 级别"
  - "交互式模式启动前调用 logger.SetFileOnly() 停止终端日志输出（per D-10）"
  - "cmd/list.go 和 cmd/config.go 的直接内容输出保留 fmt（非日志语义）"

patterns-established:
  - "output/logger 职责分离：用户可见输出用 output 包，调试日志用 logger 包"
  - "--verbose 统一控制：PersistentPreRunE + cobra.OnInitialize 双重设置"
  - "交互式模式日志隔离：logger.SetFileOnly() 在终端启动前调用"

requirements-completed: [LOG-02, LOG-03]

# Metrics
duration: 2min
completed: 2026-06-07
---

# Phase 2 Plan 02: cmd 层日志输出适配 Summary

**cmd 层所有 fmt.Printf/logger.Printf 替换为 output 包函数，--verbose 统一控制双 logger 级别，交互式模式自动隔离终端日志**

## Performance

- **Duration:** 2 min
- **Started:** 2026-06-07T12:04:14Z
- **Completed:** 2026-06-07T12:05:49Z
- **Tasks:** 2
- **Files modified:** 4

## Accomplishments
- cmd/root.go 的 handleCmdErr 使用 output.Errorf/output.Infof 替代 fmt.Printf/Println
- --verbose 参数在 PersistentPreRunE 中统一控制项目 logger 和 go-bdpan SDK logger 级别
- 交互式模式启动前自动调用 logger.SetFileOnly() 停止终端日志输出
- cmd 子命令文件（rename、syncExec、log）的用户可见输出统一使用 output 包

## Task Commits

Each task was committed atomically:

1. **Task 1: 适配 cmd/root.go — --verbose 参数和 handleCmdErr** - `913cdfd` (feat)
2. **Task 2: 适配 cmd 子命令文件 — 替换 fmt.Printf 和 logger.Printf** - `95a6998` (feat)

## Files Created/Modified
- `cmd/root.go` - handleCmdErr 使用 output 包，--verbose 双 logger 控制，SetFileOnly 交互式模式
- `cmd/rename.go` - logger.Printf → output.Successf
- `cmd/syncExec.go` - fmt.Println → output.Infof
- `cmd/log.go` - 错误提示使用 output.Errorf/output.Warnf，中文消息

## Decisions Made
- cmd 层用户可见输出使用 output 包（Infof/Successf/Errorf/Warnf），直接终端输出保留 fmt（per D-16）
- --verbose 参数在 PersistentPreRunE 中统一设置，同时控制项目 logger 和 go-bdpan SDK logger（per D-08）
- 交互式模式启动前调用 logger.SetFileOnly()（per D-10）
- cmd/list.go 和 cmd/config.go 的直接内容输出保留 fmt（非日志语义）

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered

None

## Known Stubs

None

## Threat Flags

None

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness
- cmd 层日志输出已全部统一使用 output 包
- 下一步：02-03-PLAN.md 将适配 handler 层的日志输出

## Self-Check: PASSED

- [x] cmd/root.go 中 import 包含 output 包
- [x] cmd/root.go 中 handleCmdErr 使用 output.Errorf
- [x] cmd/root.go 中 Run 函数使用 output.Warnf
- [x] cmd/root.go 中 PersistentPreRunE 包含 logger.SetLogLevel
- [x] cmd/root.go 中 cobra.OnInitialize 同时设置 logger.SetLogLevel 和 bdpan.SetLogLevel
- [x] cmd/root.go 中交互式模式启动前调用 logger.SetFileOnly()
- [x] cmd/rename.go 中 logger.Printf 已替换为 output.Successf
- [x] cmd/syncExec.go 中 fmt.Println 已替换为 output.Infof
- [x] cmd/log.go 中错误提示使用 output.Errorf/output.Warnf
- [x] cmd/list.go 和 cmd/config.go 中直接输出保留不变
- [x] Commit 913cdfd exists
- [x] Commit 95a6998 exists

---
*Phase: 02-日志规范统一*
*Completed: 2026-06-07*
