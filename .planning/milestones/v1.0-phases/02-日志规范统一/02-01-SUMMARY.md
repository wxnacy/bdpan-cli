---
phase: 02-日志规范统一
plan: 01
subsystem: infra
tags: [logrus, logging, formatter, terminal, file-rotation]

# Dependency graph
requires:
  - phase: 01-错误处理改进
    provides: 错误处理基础，handleCmdErr 函数
provides:
  - logger 包双 logrus 实例架构（terminalLogger + fileLogger）
  - TerminalFormatter 和 FileFormatter 自定义格式化器
  - output 包四级用户输出函数（Infof/Successf/Errorf/Warnf）
  - SetFileOnly 函数用于交互式模式
affects: [02-日志规范统一, cmd, handler, terminal]

# Tech tracking
tech-stack:
  added: []
  patterns: [双 logrus 实例模式, TerminalFormatter + FileFormatter 分离格式, output/logger 职责分离]

key-files:
  created:
    - internal/logger/formatter.go
    - internal/output/output.go
    - internal/output/output_test.go
  modified:
    - internal/logger/logger.go
    - internal/logger/init.go

key-decisions:
  - "使用双 logrus 实例（terminalLogger + fileLogger）替代 go-bdpan 单例，实现终端和文件不同格式"
  - "fileLogger 启用 SetReportCaller(true) 收集 caller 信息，terminalLogger 不启用以避免性能开销"
  - "日志轮转保留 7 天（per D-15），从原来的 10 天调整"
  - "output 包使用 ANSI 颜色转义码实现符号前缀着色（✓绿色、✗红色、⚠黄色）"

patterns-established:
  - "双 logrus 实例模式：terminalLogger（TerminalFormatter）+ fileLogger（FileFormatter）"
  - "output/logger 职责分离：output 包负责用户输出，logger 包负责调试日志"
  - "交互式模式支持：SetFileOnly() + SetInteractiveMode() 双重控制"

requirements-completed: [LOG-01]

# Metrics
duration: 2min
completed: 2026-06-07
---

# Phase 2 Plan 01: 日志基础设施层 Summary

**双 logrus 实例架构实现终端/文件分离格式，output 包提供带符号前缀的用户输出函数**

## Performance

- **Duration:** 2 min
- **Started:** 2026-06-07T12:01:10Z
- **Completed:** 2026-06-07T12:03:07Z
- **Tasks:** 2
- **Files modified:** 5

## Accomplishments
- logger 包从 go-bdpan 单例改为独立双 logrus 实例架构
- TerminalFormatter（MM-DD HH:MM:SS [LEVEL] 消息）和 FileFormatter（YYYY-MM-DD HH:MM:SS [LEVEL] file.go:line 消息）实现
- output 包提供 Infof/Successf/Errorf/Warnf 四级用户输出函数，使用 ANSI 颜色符号前缀
- SetFileOnly() 函数支持交互式模式下停止终端日志输出

## Task Commits

Each task was committed atomically:

1. **Task 1: 改造 logger 包 — 双 logrus 实例 + TerminalFormatter + FileFormatter + Warnf + SetFileOnly** - `823f587` (feat)
2. **Task 2: 创建 output 包 — 用户输出函数** - `71455b4` (feat)

## Files Created/Modified
- `internal/logger/formatter.go` - TerminalFormatter 和 FileFormatter 自定义格式化器实现
- `internal/logger/logger.go` - 双 logrus 实例变量、Warnf 函数、所有日志函数双写
- `internal/logger/init.go` - 双实例初始化、SetLogLevel 双操作、SetFileOnly、轮转 7 天
- `internal/output/output.go` - Infof/Successf/Errorf/Warnf 用户输出函数、交互式模式支持
- `internal/output/output_test.go` - output 包单元测试（函数存在性、交互式模式切换）

## Decisions Made
- 使用双 logrus 实例（terminalLogger + fileLogger）替代 go-bdpan 单例，实现终端和文件不同格式（per D-01, D-03）
- fileLogger 启用 SetReportCaller(true) 收集 caller 信息，terminalLogger 不启用以避免性能开销（per Pitfall 5）
- 日志轮转保留 7 天（per D-15），从原来的 10 天调整
- output 包使用 ANSI 颜色转义码实现符号前缀着色（✓绿色、✗红色、⚠黄色），兼容不支持颜色的终端

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered

None

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness
- logger 包和 output 包基础设施已完成，可被 cmd 层和 handler 层直接使用
- 下一步：02-02-PLAN.md 将替换 cmd 层和 handler 层的 fmt.Printf 为 output 包函数

## Self-Check: PASSED

- [x] internal/logger/formatter.go exists
- [x] internal/output/output.go exists
- [x] internal/output/output_test.go exists
- [x] internal/logger/logger.go exists
- [x] internal/logger/init.go exists
- [x] .planning/phases/02-日志规范统一/02-01-SUMMARY.md exists
- [x] Commit 823f587 exists
- [x] Commit 71455b4 exists

---
*Phase: 02-日志规范统一*
*Completed: 2026-06-07*
