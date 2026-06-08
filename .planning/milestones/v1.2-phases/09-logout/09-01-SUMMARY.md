---
phase: 09-logout
plan: 01
subsystem: auth
tags: [cobra, logout, access-token, huh-confirm, gorm]

# Dependency graph
requires: []
provides:
  - LogoutReq 结构体和 NewLogoutReq 工厂函数
  - DeleteAccess() 函数，支持幂等删除 access.json
  - ResetAuthHandler() 函数，重置 AuthHandler 单例
  - logout Cobra 命令（--yes/-y、--keep-credential）
  - CmdLogout 方法，完整登出流程（确认→删除→重置→清理→提示）
  - 白名单添加 logout，允许未登录状态执行
  - AutoMigrate 添加 Pan/User 表
  - DeleteAccess、ResetAuthHandler、CmdLogout 单元测试覆盖
affects: [交互式终端 session 状态, 二维码显示优化]

# Tech tracking
tech-stack:
  added: []
  patterns: [huh.NewConfirm 确认提示模式, 硬删除 Pan/User 记录, 白名单免认证模式]

key-files:
  created:
    - internal/dto/logout.go
    - cmd/logout.go
  modified:
    - internal/config/access.go
    - internal/handler/auth.go
    - cmd/root.go
    - internal/model/init.go
    - internal/config/access_test.go
    - internal/handler/auth_test.go

key-decisions:
  - "D-01 保留业务数据（File/Task/Quick），仅清理认证/配额数据（Pan/User）"
  - "D-09 数据库清理失败降级处理：Warnf 警告但继续执行"
  - "TestCmdLogout_Cancel 因 huh 交互组件限制标记 t.Skip，记录手动验证步骤"

patterns-established:
  - "logout 白名单模式：cmd/root.go 白名单切片控制免认证命令"
  - "huh.NewConfirm 确认提示：与 CmdDelete 保持一致的主题和交互模式"
  - "硬删除认证数据：db.Where('1 = 1').Delete 模式清理 Pan/User 记录"

requirements-completed: [AUTH-01, AUTH-02, AUTH-03, AUTH-04, AUTH-05, AUTH-06]

# Metrics
duration: 2min
completed: 2026-06-08
---

# Phase 9 Plan 01: Logout 命令 Summary

**logout 命令实现：Cobra 命令定义、huh 确认提示、access.json 删除、AuthHandler 重置、Pan/User 数据库清理，配套 6 个单元测试**

## Performance

- **Duration:** 2 min
- **Started:** 2026-06-08T10:24:19Z
- **Completed:** 2026-06-08T10:26:36Z
- **Tasks:** 3
- **Files modified:** 8

## Accomplishments
- 完整的 logout 命令实现，支持确认提示、access.json 删除、AuthHandler 重置、数据库清理
- 白名单机制允许未登录状态执行 logout，token 过期时不受认证拦截
- DeleteAccess 幂等设计，文件不存在时不报错
- 数据库清理失败降级处理，不影响登出主流程
- 6 个单元测试覆盖核心逻辑，TestCmdLogout_Cancel 因 huh 限制标记 skip

## Task Commits

Each task was committed atomically:

1. **Task 1: 基础层 — LogoutReq、DeleteAccess、ResetAuthHandler、白名单、AutoMigrate** - `a1390bb` (feat)
2. **Task 2: 命令层 — logout 命令定义与 CmdLogout 业务逻辑** - `0640eae` (feat)
3. **Task 3: 单元测试 — DeleteAccess、ResetAuthHandler、CmdLogout 测试覆盖** - `9f6647d` (test)

## Files Created/Modified
- `internal/dto/logout.go` - LogoutReq 结构体和 NewLogoutReq 工厂函数
- `cmd/logout.go` - logout Cobra 命令定义（--yes/-y、--keep-credential）
- `internal/config/access.go` - 新增 DeleteAccess() 函数
- `internal/handler/auth.go` - 新增 ResetAuthHandler() 和 CmdLogout() 方法
- `cmd/root.go` - 白名单添加 "logout"
- `internal/model/init.go` - AutoMigrate 添加 Pan/User 表
- `internal/config/access_test.go` - 新增 TestDeleteAccess、TestDeleteAccess_NotExist
- `internal/handler/auth_test.go` - 新增 TestResetAuthHandler、TestCmdLogout_Yes/Cancel/AccessNotExist

## Decisions Made
- D-01 保留业务数据（File/Task/Quick），仅清理认证/配额数据（Pan/User）——避免换账号后数据混淆
- D-09 数据库清理失败降级处理：Warnf 警告但继续执行——登出不应因数据库问题被阻塞
- TestCmdLogout_Cancel 因 huh 交互组件限制标记 t.Skip——huh.NewConfirm 无法在自动化测试中模拟用户输入

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## Known Stubs

None - 所有实现均为完整功能，无占位符或空值。

## Threat Flags

| Flag | File | Description |
|------|------|-------------|
| threat_flag: credential_leak | internal/config/access.go | DeleteAccess 删除 access.json，需确保文件存在时才删除（已通过 os.Stat 检查） |

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- logout 命令已就绪，可进入 Phase 10（二维码显示优化）
- 交互式终端中 logout 后的 session 状态需在 Phase 10 中关注

## Self-Check: PASSED

- All 8 files created/modified verified present
- All 3 task commits verified in git log (a1390bb, 0640eae, 9f6647d)
- SUMMARY.md metadata commit verified (9645b15)

---
*Phase: 09-logout*
*Completed: 2026-06-08*
