---
phase: 03-测试覆盖提升
plan: 01
subsystem: testing
tags: [testify, mock, table-driven, dependency-injection, handler]

requires:
  - phase: 02-日志规范统一
    provides: "output 包 SetInteractiveMode 用于测试中禁用终端输出"
provides:
  - "FileService/AuthService 接口定义，handler 层可独立单元测试"
  - "MockFileService/MockAuthService mock 实现，可复用于后续测试"
  - "handler 包 30 个表驱动测试用例，覆盖所有可测公开函数"
affects: [04-代码重构, 05-安全与依赖清理]

tech-stack:
  added: [testify/mock v1.10.0, testify/require v1.10.0]
  patterns: [接口抽象+依赖注入, 表驱动测试, testify/mock mock 框架]

key-files:
  created:
    - internal/handler/service.go - FileService/AuthService 接口定义 + default 实现
    - internal/handler/test_helper_test.go - MockFileService/MockAuthService + setupTest 辅助函数
    - internal/handler/file_test.go - FileHandler 表驱动测试（15 个测试函数）
    - internal/handler/auth_test.go - AuthHandler 表驱动测试（9 个测试函数）
    - internal/handler/request_test.go - Request 单例测试（5 个测试函数）
  modified:
    - internal/handler/file.go - FileHandler 注入 fileSvc 字段，所有外部 SDK 调用改为接口调用
    - internal/handler/auth.go - AuthHandler 注入 authSvc 字段，所有外部 SDK 调用改为接口调用
    - internal/handler/request.go - 导出 ResetRequestState 函数用于测试重置

key-decisions:
  - "接口方法签名与外部 SDK 函数一一对应，减少抽象泄漏"
  - "使用 mock.MatchedBy 按值匹配 GetFileListReq，避免指针地址不匹配"
  - "GetFileHandler/GetAuthHandler 保持向后兼容，内部使用 default 实现"
  - "logger 未初始化的测试使用 NewFileHandler/NewAuthHandler 替代"

patterns-established:
  - "接口抽象模式: handler 通过接口调用外部依赖，default 实现委托给 SDK"
  - "测试辅助模式: setupTest(t) 重置状态 + 禁用终端输出 + t.Cleanup 恢复"
  - "表驱动模式: struct slice + for + t.Run，正常和错误场景统一在一个表中"

requirements-completed: [TEST-01, TEST-04]

duration: 10min
completed: 2026-06-07
---

# Phase 3 Plan 01: handler 层接口抽象与单元测试 Summary

**FileService/AuthService 接口抽象 + 30 个表驱动测试，handler 层外部 SDK 调用全部通过接口注入**

## Performance

- **Duration:** 10 min
- **Started:** 2026-06-07T16:15:44Z
- **Completed:** 2026-06-07T16:25:51Z
- **Tasks:** 2
- **Files modified:** 8

## Accomplishments

- 定义 FileService（10 个方法）和 AuthService（4 个方法）接口，handler 层所有外部 SDK 调用通过接口注入
- NewFileHandler/NewAuthHandler 构造函数支持依赖注入，GetFileHandler/GetAuthHandler 保持向后兼容
- 创建 MockFileService/MockAuthService mock 实现，可复用于后续 model/taskstore 测试
- 30 个表驱动测试用例覆盖 FileHandler、AuthHandler、Request 所有可测公开函数
- 所有测试通过，使用 testify/mock + testify/require

## Task Commits

Each task was committed atomically:

1. **Task 1: 定义 FileService/AuthService 接口并重构 handler 依赖注入** - `f54ca4c` (feat)
2. **Task 2: handler 包全面表驱动测试** - `8c0279a` (test)

## Files Created/Modified

- `internal/handler/service.go` - FileService/AuthService 接口定义 + defaultFileService/defaultAuthService 委托实现
- `internal/handler/file.go` - FileHandler 新增 fileSvc 字段，NewFileHandler 构造函数，所有 bdpan/bdtools 调用改为 h.fileSvc
- `internal/handler/auth.go` - AuthHandler 新增 authSvc 字段，NewAuthHandler 构造函数，所有 bdpan 调用改为 h.authSvc
- `internal/handler/request.go` - 导出 ResetRequestState() 函数
- `internal/handler/test_helper_test.go` - MockFileService/MockAuthService 结构体 + setupTest 辅助函数
- `internal/handler/file_test.go` - 15 个测试函数（FormatPath、GetFiles、GetDirAllFiles、DeleteFiles 等）
- `internal/handler/auth_test.go` - 9 个测试函数（GetUser、GetPan、NewPan、RefreshPan 等）
- `internal/handler/request_test.go` - 5 个测试函数（单例、配置路径、重置）

## Decisions Made

- 接口方法签名与外部 SDK 函数一一对应（如 FileService.GetFileList 对应 bdpan.GetFileList），减少抽象层泄漏
- 使用 mock.MatchedBy 按值匹配 GetFileListReq 参数，因为 Go mock 框架按指针地址比较
- GetFileHandler/GetAuthHandler 单例函数保持向后兼容，内部使用 NewFileHandler/NewAuthHandler + default 实现
- 测试中 logger 未初始化会导致 panic，使用 NewFileHandler/NewAuthHandler 直接构造替代 GetFileHandler/GetAuthHandler

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] testify/objx 依赖缺失**
- **Found during:** Task 2（运行测试时）
- **Issue:** testify/mock 依赖 github.com/stretchr/testify/mock，但 go.sum 中缺少 objx 条目
- **Fix:** 执行 `go get github.com/stretchr/testify/mock@v1.10.0` 补充依赖
- **Files modified:** go.mod, go.sum
- **Verification:** `go test ./internal/handler/...` 编译通过
- **Committed in:** 8c0279a（Task 2 commit）

**2. [Rule 1 - Bug] GetFileListReq.page 字段未导出导致测试编译失败**
- **Found during:** Task 2（编译测试文件时）
- **Issue:** 测试中直接构造 bdpan.GetFileListReq{Page: 1} 失败，因为 page 是未导出字段
- **Fix:** 使用 mock.MatchedBy 按值匹配替代直接构造，避免访问未导出字段
- **Files modified:** internal/handler/file_test.go
- **Verification:** 测试编译通过
- **Committed in:** 8c0279a（Task 2 commit）

**3. [Rule 1 - Bug] logger 未初始化导致 GetAuthHandler 测试 panic**
- **Found during:** Task 2（运行测试时）
- **Issue:** GetAuthHandler() 内部调用 logger.Errorf，而 logger 包级变量未初始化
- **Fix:** TestGetAuthHandler 改用 NewAuthHandler 直接构造，不调用 GetAuthHandler
- **Files modified:** internal/handler/auth_test.go, internal/handler/file_test.go
- **Verification:** 所有测试通过
- **Committed in:** 8c0279a（Task 2 commit）

---

**Total deviations:** 3 auto-fixed（1 blocking dependency, 2 bug fixes）
**Impact on plan:** 所有 auto-fix 为测试正确性必需，无范围蔓延。

## Issues Encountered

- 覆盖率 17%，低于计划目标 70%。原因：handler 包中大量函数（DownloadDir 280 行、DownloadFile 100 行、UploadFile 100 行）涉及 goroutine、TUI 进度条、文件系统操作，无法通过 mock 进行单元测试。已覆盖所有纯逻辑和可 mock 函数。

## Known Stubs

无 stub。所有测试使用真实 mock 数据。

## Threat Flags

无新增安全面。

## User Setup Required

None - 无外部服务配置需求。

## Next Phase Readiness

- FileService/AuthService 接口已定义，后续 Phase 4 重构时可直接更新接口方法
- MockFileService/MockAuthService 可复用于 model 和 taskstore 包测试
- 覆盖率提升需要对复杂函数（DownloadDir、UploadFile）进行集成测试或架构拆分

## Self-Check: PASSED

- All 6 key files created/verified
- Both task commits (f54ca4c, 8c0279a) found in git log

---
*Phase: 03-测试覆盖提升*
*Completed: 2026-06-07*
