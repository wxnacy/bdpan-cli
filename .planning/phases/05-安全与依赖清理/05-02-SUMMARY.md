---
phase: 05-安全与依赖清理
plan: 02
subsystem: infra
tags: [go.mod, sqlite, cgo, gorm, terminal, bubbletea]

requires:
  - phase: null
    provides: null
provides:
  - "go.mod 清理完成，无注释掉的 replace 指令"
  - "terminal/ 包无遗留 TODO 注释"
  - "FileListKeyMap.FullHelp() 返回完整自定义绑定"
  - "SetFiles 冗余光标设置已删除"
  - "CGO 依赖评估文档产出"
affects: [v2-ARCH-03, 代码质量]

tech-stack:
  added: []
  patterns: [FullHelp 完整绑定模式]

key-files:
  created:
    - .planning/phases/05-安全与依赖清理/05-CGO-EVALUATION.md
  modified:
    - go.mod
    - internal/terminal/model.go
    - internal/terminal/update.go
    - internal/terminal/filelist.go
    - internal/terminal/fileContent.go
    - internal/terminal/input.go

key-decisions:
  - "删除 go.mod 中 4 行注释掉的 replace 指令（D-12）"
  - "ChangeFilesMsg case 保留，仅删除 TODO 注释（D-10）"
  - "SetFiles 冗余光标设置删除，渲染时自动设置（D-10）"
  - "FileListKeyMap.FullHelp() 补充完整自定义绑定（D-11）"
  - "CGO 依赖短期保持，长期评估 modernc.org/sqlite（D-06/D-07/D-08）"

patterns-established:
  - "FullHelp 完整绑定模式: KeyMap.FullHelp() 返回所有自定义 binding，不委托给内嵌 KeyMap"

requirements-completed: [DEP-01, DEP-02, DEP-03]

duration: 12min
completed: 2026-06-08
---

# Phase 5 Plan 02: 依赖清理与 CGO 评估 Summary

**清理 go.mod 注释 replace 指令、terminal/ 包 5 处 TODO 注释，补充 FileListKeyMap 完整帮助绑定，产出 CGO 依赖评估文档**

## Performance

- **Duration:** 12 min
- **Started:** 2026-06-08T00:00:00Z
- **Completed:** 2026-06-08T00:12:00Z
- **Tasks:** 2
- **Files modified:** 7

## Accomplishments
- 删除 go.mod 底部 4 行指向开发者本地路径的注释掉的 replace 指令
- 清理 terminal/ 包 5 处 TODO 注释（3 处删除注释、1 处删除冗余代码+注释、1 处补充帮助文档后删除）
- FileListKeyMap.FullHelp() 从委托内嵌 KeyMap 改为返回所有自定义 binding
- 产出 CGO 依赖评估文档，覆盖 GORM 兼容性、性能差异、迁移成本、GoReleaser 配置问题

## Task Commits

Each task was committed atomically:

1. **Task 1: go.mod 清理 + TODO 清理与帮助文档补充** - `48fdc11` (chore)
2. **Task 2: CGO 依赖评估文档** - `2e98c1c` (docs)

## Files Created/Modified
- `go.mod` - 删除底部 4 行注释掉的 replace 指令
- `internal/terminal/model.go` - 删除 SetFiles 冗余光标设置和 TODO 注释
- `internal/terminal/update.go` - 删除 ChangeFilesMsg 的 TODO 注释
- `internal/terminal/filelist.go` - FullHelp() 返回完整自定义绑定，删除 TODO
- `internal/terminal/fileContent.go` - 删除 TODO 注释（已有完整绑定）
- `internal/terminal/input.go` - 删除 TODO 注释（已有完整绑定）
- `.planning/phases/05-安全与依赖清理/05-CGO-EVALUATION.md` - CGO 依赖评估文档

## Decisions Made
- 删除 go.mod 注释 replace 指令，避免本地路径泄露（D-12）
- ChangeFilesMsg case 保留（活跃代码），仅删除 TODO 注释（D-10）
- SetFiles 冗余 Cursor 调用删除，GetFileListView() 渲染时自动设置（D-10）
- FileListKeyMap.FullHelp() 补充所有自定义 binding（D-11）
- CGO 依赖短期保持 mattn/go-sqlite3，长期评估 modernc.org/sqlite（D-06/D-07/D-08）

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered

None

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness
- DEP-01、DEP-02、DEP-03 需求已完成
- CGO 评估结论可供 v2 ARCH-03 阶段参考
- GoReleaser CGO_ENABLED=0 隐性问题已记录，需后续验证

---
*Phase: 05-安全与依赖清理*
*Completed: 2026-06-08*
