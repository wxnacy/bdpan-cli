---
phase: 01-错误处理改进
plan: 01
subsystem: database
tags: [gorm, sqlite, error-handling, panic-elimination]

# Dependency graph
requires: []
provides:
  - "model 层所有 panic 消除，InitSqlite/GetDB 返回 error"
  - "model 通用函数（Save/DeleteById/FindFirstByID/FindItems）返回 error"
  - "model/File 函数（Save/Resave/FindNeedRefreshFiles 等）返回 error"
  - "taskstore 层所有 model.GetDB() 调用添加 error 检查"
  - "handler 层所有 model 函数调用添加 error 检查"
affects: [01-02, 01-03, 01-04]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "单例函数返回 (result, error) 模式：GetDB() 通过 dbErr 捕获 sync.Once 错误"
    - "错误包装传播：使用 fmt.Errorf(\"上下文: %w\", err) 保留错误链"

key-files:
  created: []
  modified:
    - "internal/model/init.go"
    - "internal/model/method.go"
    - "internal/model/upload_history.go"
    - "internal/model/file.go"
    - "internal/taskstore/store.go"
    - "internal/handler/file.go"
    - "internal/handler/auth.go"
    - "internal/terminal/bdpan.go"

key-decisions:
  - "PRAGMA 执行失败保持 log.Infof 级别，不返回 error（优化配置，失败不影响核心功能）"
  - "FindUploadHistoryByLocalMD5 查找失败时在 handler 层降级处理，不阻断上传流程"

patterns-established:
  - "单例函数返回 error：GetDB() 通过包级变量 dbErr 捕获 sync.Once 内错误"
  - "model 层函数统一返回 error：所有数据库操作函数签名包含 error 返回值"

requirements-completed: [ERR-01]

# Metrics
duration: 25min
completed: 2026-06-07
---

# Phase 1 Plan 01: model/taskstore 层 panic 消除 Summary

**model 层 InitSqlite/GetDB 和所有数据库操作函数从 panic 改为返回 error，taskstore/handler 层逐层传播错误**

## Performance

- **Duration:** 25 min
- **Started:** 2026-06-07T04:15:00Z
- **Completed:** 2026-06-07T04:40:22Z
- **Tasks:** 2
- **Files modified:** 8

## Accomplishments

- InitSqlite() 从 panic 改为返回 error，内部 4 处 panic 全部替换为 return fmt.Errorf(...)
- GetDB() 改为返回 (*gorm.DB, error)，通过包级变量 dbErr 捕获 sync.Once 内部错误
- model 通用函数（Save/DeleteById/FindFirstByID/FindItems/FindUploadHistoryByLocalMD5）全部改为返回 error
- model/File 函数（Save/Resave/FindNeedRefreshFiles/FindFirstByPath/FindFilesByDir/FindFilesPrefixPath）全部改为返回 error
- taskstore/store.go 8 处 model.GetDB() 调用全部添加 error 检查
- handler/file.go 和 handler/auth.go 所有 model 函数调用添加 error 检查
- terminal/bdpan.go 4 处 model 函数调用适配新签名

## Task Commits

Each task was committed atomically:

1. **Task 1: 消除 InitSqlite/GetDB panic 并传播 error 到 model 通用函数** - `e0ba9e7` (refactor)
2. **Task 2: 消除 model/File 函数 panic 并传播 error 到 taskstore 和 handler** - `fd64dde` (refactor)

**Plan metadata:** (pending)

## Files Created/Modified

- `internal/model/init.go` - InitSqlite 返回 error，GetDB 返回 (*gorm.DB, error)，添加 dbErr 变量
- `internal/model/method.go` - Save/DeleteById/FindFirstByID/FindItems 返回 error
- `internal/model/upload_history.go` - FindUploadHistoryByLocalMD5 返回 error
- `internal/model/file.go` - File.Save/Resave 返回 error，Find* 函数返回 error
- `internal/taskstore/store.go` - 所有 model.GetDB() 调用添加 error 检查
- `internal/handler/file.go` - 所有 model 函数调用添加 error 检查
- `internal/handler/auth.go` - GetPanFromDB/RefreshPan 适配新签名
- `internal/terminal/bdpan.go` - 4 处 model 函数调用适配新签名

## Decisions Made

- PRAGMA 执行失败保持 log.Infof 级别，不返回 error（D-11：PRAGMA 是优化配置，失败不影响核心功能）
- FindUploadHistoryByLocalMD5 查找失败时在 handler 层降级处理，不阻断上传流程（保持上传功能可用性）
- terminal/bdpan.go 中 TUI 场景的 model 调用失败使用 logger.Errorf 记录而非返回 error（TUI 无法直接返回 error）

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered

None

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- model 层和 taskstore 层已无 panic，error 传播链完整
- 准备好接收 Plan 02（config 层 panic 消除）的修改
- handler 层已适配 model 函数新签名，后续计划可直接在此基础上继续

---
*Phase: 01-错误处理改进*
*Completed: 2026-06-07*
