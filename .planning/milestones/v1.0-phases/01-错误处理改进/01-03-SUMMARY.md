---
phase: 01-错误处理改进
plan: 03
subsystem: cmd
tags: [error-handling, exit-code, cmd-layer, logger]

# Dependency graph
requires:
  - phase: 01-错误处理改进
    provides: "config.Get() 返回 (*Config, error)，handler/request 返回 error"
provides:
  - "handleCmdErr 统一错误格式：Error + 日志提示 + os.Exit(1)"
  - "InitApp/initConfig 返回 error，无 panic"
  - "cmd/config.go 通过 handleCmdErr 处理错误"
  - "SetLogFile 返回 error，Init 传播该 error"
affects: [Phase 2-日志规范统一]

# Tech tracking
tech-stack:
  added: []
  patterns: [unified-cmd-error-handling, error-return-for-init]

key-files:
  created: []
  modified:
    - cmd/root.go
    - cmd/initial/initApp.go
    - cmd/config.go
    - internal/logger/init.go

key-decisions:
  - "handleCmdErr 错误分支使用 os.Exit(1) 而非 os.Exit(0)，符合 CLI 工具惯例"
  - "handleCmdErr 分离用户输出（fmt.Printf）和日志记录（logger.Errorf），移除双重输出"
  - "InitApp 返回 error 由 PersistentPreRunE 传播，Cobra 自动处理"
  - "SetLogFile 返回 error 由 Init 传播，调用方决定如何处理日志初始化失败"

patterns-established:
  - "cmd 层统一错误处理：所有错误通过 handleCmdErr 输出友好信息 + 记录日志 + os.Exit(1)"
  - "初始化函数返回 error：InitApp/initConfig/SetLogFile 不再 panic，返回 error 给调用方"

requirements-completed: [ERR-01, ERR-02]

# Metrics
duration: 15min
completed: 2026-06-07
---

# Phase 1 Plan 03: cmd 层错误处理基础修复 Summary

**handleCmdErr 统一错误格式（Error + 日志提示 + exit 1），InitApp/initConfig/SetLogFile 从 panic 改为返回 error**

## Performance

- **Duration:** 15 min
- **Started:** 2026-06-07T04:35:00Z
- **Completed:** 2026-06-07T04:50:25Z
- **Tasks:** 2
- **Files modified:** 4

## Accomplishments

- handleCmdErr 错误分支修复：os.Exit(0) 改为 os.Exit(1)，移除 logger.Printf + Log.Errorf 双重输出
- handleCmdErr 输出格式统一：fmt.Printf("Error: %v\n", err) + fmt.Println("详情请查看日志: bdpan log")
- handleCmdErr 日志分离：logger.Errorf("命令执行失败: %v", err) 记录详细错误到日志文件
- PersistentPreRunE 检查 InitApp() 返回的 error，通过 fmt.Errorf 包装传播
- InitApp/initConfig 从 panic 改为返回 error，所有错误使用 fmt.Errorf 包装
- SetLogFile 从无返回值改为返回 error，Init() 传播该 error
- cmd/config.go 移除裸 os.Exit(1)，统一通过 handleCmdErr 处理错误

## Task Commits

Each task was committed atomically:

1. **Task 1: 修复 handleCmdErr、PersistentPreRunE 和 logger/init.go** - `4898436` (fix)
2. **Task 2: 修复 cmd/config.go 直接调用 config 函数的错误处理** - `dab6843` (fix)

## Files Created/Modified

- `cmd/root.go` - handleCmdErr 统一错误格式，PersistentPreRunE 检查 InitApp error
- `cmd/initial/initApp.go` - InitApp/initConfig 返回 error，移除所有 panic
- `internal/logger/init.go` - SetLogFile 返回 error，Init 传播该 error
- `cmd/config.go` - 通过 handleCmdErr 处理 config.Get() 和 yaml.Marshal 错误

## Decisions Made

- handleCmdErr 错误分支使用 os.Exit(1) 而非 os.Exit(0)，符合 CLI 工具惯例（D-06）
- 分离用户输出和日志记录：fmt.Printf 输出友好信息，logger.Errorf 记录到日志文件（D-07）
- 错误信息格式统一为 "Error: {友好信息}" + "详情请查看日志: bdpan log"（D-05）
- InitApp 返回 error 由 PersistentPreRunE 传播，Cobra 自动处理（D-01）
- SetLogFile 返回 error，不再静默吞掉日志初始化失败

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered

None

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- ERR-01（消除 panic）和 ERR-02（cmd 层统一错误处理）已完成
- cmd 层错误处理基础已建立，所有命令通过 handleCmdErr 统一处理
- 准备好接收 Phase 2（日志规范统一）的修改

---
*Phase: 01-错误处理改进*
*Completed: 2026-06-07*
