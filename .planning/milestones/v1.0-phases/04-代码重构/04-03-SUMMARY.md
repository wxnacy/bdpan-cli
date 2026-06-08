---
phase: 04-代码重构
plan: 03
subsystem: config
tags: [config, viper, dead-code-removal, homedir]

requires:
  - phase: 04-代码重构
    provides: "Wave 1 完成（04-01-PLAN.md）"
provides:
  - "config 包初始化函数统一为唯一入口 Init()"
  - "删除 4 个死代码函数（InitConfig/InitConfigByCode/FormatConfig/ReInitConfig）"
affects: [04-代码重构]

tech-stack:
  added: []
  patterns: [唯一初始化入口, sync.Once 保证单次初始化]

key-files:
  created: []
  modified:
    - internal/config/config.go

key-decisions:
  - "~/ 展开逻辑已由 Init() 中 homedir.Expand 覆盖，无需额外合并"
  - "不清理 auth.go 中注释掉的 ReInitConfig 调用（D-12 严格按范围执行）"

requirements-completed: [REF-03]

duration: 1min
completed: 2026-06-07
---

# Phase 4 Plan 03: 统一 config 初始化函数 Summary

**删除 config 包中 4 个无外部调用者的死代码函数，保留唯一入口 Init() 并确认 ~/ 展开逻辑已覆盖**

## Performance

- **Duration:** 1 min
- **Started:** 2026-06-07T19:10:44Z
- **Completed:** 2026-06-07T19:11:51Z
- **Tasks:** 5
- **Files modified:** 1

## Accomplishments

- 删除 InitConfig、InitConfigByCode、FormatConfig、ReInitConfig 四个死代码函数（66 行）
- 确认 Init() 中已包含 homedir.Expand ~/ 展开逻辑，无需额外合并
- 移除不再使用的 `path` 包导入
- config.go 从 222 行精简至 157 行

## Task Commits

Each task was committed atomically:

1. **Task 1: 分析 FormatConfig 的 ~/ 展开逻辑** - 分析完成，确认 Init() 已覆盖（无代码变更）
2. **Task 2: 合并 ~/ 展开逻辑到 Init** - 已由 Init() 覆盖（无代码变更）
3. **Task 3: 删除死代码函数** - `b9f68c9` (refactor)
4. **Task 4: 更新测试** - 无引用需更新（无代码变更）
5. **Task 5: 验证** - go build/test/vet 全部通过（无代码变更）

## Files Created/Modified

- `internal/config/config.go` - 删除 InitConfig/InitConfigByCode/FormatConfig/ReInitConfig，移除未使用的 path 导入

## Decisions Made

- FormatConfig 的 ~/ 展开逻辑（homedir.Expand on DataDir）已由 Init() 第 4 步覆盖，无需合并
- 不清理 auth.go:150 中注释掉的 `// config.ReInitConfig()` 调用（D-12 范围限制）

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered

None

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- config 包初始化函数已统一为唯一入口 Init()
- 准备好进入 04-04-PLAN.md

---
*Phase: 04-代码重构*
*Completed: 2026-06-07*

## Self-Check: PASSED

- `internal/config/config.go` — FOUND
- Commit `b9f68c9` — FOUND
- Dead code functions (InitConfig/InitConfigByCode/FormatConfig/ReInitConfig) — 0 occurrences in config.go (confirmed removed)
