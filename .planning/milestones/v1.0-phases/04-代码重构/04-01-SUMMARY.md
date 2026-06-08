---
phase: 04-代码重构
plan: 01
subsystem: handler
tags: [refactoring, file-splitting, handler, go]

# Dependency graph
requires:
  - phase: 03-测试覆盖提升
    provides: handler 层测试覆盖 35.4%，mock 接口注入支持
provides:
  - handler/file.go 拆分为 4 个职责单一文件
  - 下载/上传/管理/核心四层分离
affects: [04-02, 04-03, 04-04]

# Tech tracking
tech-stack:
  added: []
  patterns: [同包拆分按职责分文件]

key-files:
  created:
    - internal/handler/handler.go
    - internal/handler/download.go
    - internal/handler/upload.go
    - internal/handler/manage.go
  modified: []
  deleted:
    - internal/handler/file.go

key-decisions:
  - "CmdDownload 放入 manage.go 与其他 Cmd* 函数统一管理"
  - "resolveOutputPath 放入 handler.go 保持 download.go 在合理行数"
  - "download.go 536 行略超 500 行目标（原 567 行已缩减 31 行），保留完整文档注释"

patterns-established:
  - "同包拆分: 按职责（下载/上传/管理/核心）拆分巨型文件，不改变可见性"

requirements-completed: [REF-01]

# Metrics
duration: 7min
completed: 2026-06-07
---

# Phase 4 Plan 01: 拆分 handler/file.go Summary

**handler/file.go (1152 行) 按职责拆分为 handler.go(87) + download.go(536) + upload.go(245) + manage.go(331)，同包拆分零 API 变更**

## Performance

- **Duration:** 7 min
- **Started:** 2026-06-07T19:02:18Z
- **Completed:** 2026-06-07T19:08:55Z
- **Tasks:** 5
- **Files modified:** 5 (4 created, 1 deleted)

## Accomplishments
- 将 1152 行的 file.go 按操作类型拆分为 4 个职责单一的文件
- 所有函数可见性（public/private）保持不变，零 API 变更
- go build、go vet、go test 全部通过（38 个测试用例）

## Task Commits

1. **Task 1: 创建 handler.go** - `8109a53` (refactor)
2. **Task 2: 创建 download.go** - `8109a53` (refactor)
3. **Task 3: 创建 upload.go** - `8109a53` (refactor)
4. **Task 4: 创建 manage.go** - `8109a53` (refactor)
5. **Task 5: 删除 file.go 并验证** - `8109a53` (refactor)

**Plan metadata:** `8109a53` (refactor: 拆分 handler/file.go)

## Files Created/Modified
- `internal/handler/handler.go` - FileHandler 结构体定义、单例、工厂方法、工具函数（87 行）
- `internal/handler/download.go` - DownloadDir/DownloadFile/downloadSingleNoTUI 等下载方法（536 行）
- `internal/handler/upload.go` - UploadDir/UploadFile/CmdUpload/CmdBackup 上传方法（245 行）
- `internal/handler/manage.go` - GetFiles/DeleteFiles/RenameFile/CmdDelete/CmdRefresh 等管理方法（331 行）
- `internal/handler/file.go` - 已删除（原 1152 行）

## Decisions Made
- CmdDownload 放入 manage.go 与其他 Cmd* 函数统一管理（plan D-01 决策）
- resolveOutputPath 放入 handler.go 保持 download.go 在合理行数（plan D-01 决策）
- download.go 536 行略超 500 行目标，原因是下载方法本身代码量大且保留了完整的文档注释（CLAUDE.md 要求不删除用户注释）

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] CmdDownload 函数初始放置位置错误**
- **Found during:** Task 5 (删除 file.go 并验证)
- **Issue:** CmdDownload 初始放入 download.go，但 plan 指定应放入 manage.go
- **Fix:** 将 CmdDownload 从 download.go 移至 manage.go，添加 context/errors import
- **Files modified:** internal/handler/download.go, internal/handler/manage.go
- **Verification:** go build/go test 通过
- **Committed in:** 8109a53

---

**Total deviations:** 1 auto-fixed (1 blocking)
**Impact on plan:** 函数放置位置调整，不影响拆分目标。无功能变更。

## Issues Encountered
None

## Known Stubs
None

## Threat Flags
None - 纯代码位置移动，无新增安全面

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- handler 文件拆分完成，后续 04-02/03/04 计划可基于新文件结构进行
- download.go 行数（536）略超目标但可接受，后续可考虑进一步拆分

## Self-Check: PASSED

- FOUND: handler.go
- FOUND: download.go
- FOUND: upload.go
- FOUND: manage.go
- CONFIRMED: file.go deleted
- FOUND: commit 8109a53

---
*Phase: 04-代码重构*
*Completed: 2026-06-07*
