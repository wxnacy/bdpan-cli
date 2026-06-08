---
phase: 10-qr-optimization
plan: 01
subsystem: ui
tags: [qrcode, barcode, bubbletea, terminal, cobra, cli]

# Dependency graph
requires: []
provides:
  - "ShowQRCodeFromText 函数：完全本地 QR 码生成，无 HTTP 依赖"
  - "--width/-w 参数：用户可控制二维码显示宽度"
  - "自动终端检测：默认宽度 = 终端高度一半"
  - "最小宽度限制：低于 30 列自动提升"
  - "termui 依赖清理：go.mod 不再包含 gizak/termui"
affects: [login, qrcode, terminal-ui]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "参数化 imageToString 签名：targetWidth(列数) + quietZoneModules"
    - "列数到模块数转换：calcQRCodeScale 内部 targetWidth/2"
    - "Cobra IntVarP 直接绑定到 DTO 字段模式"

key-files:
  created: []
  modified:
    - internal/dto/login.go
    - cmd/login.go
    - internal/handler/auth.go
    - internal/qrcode/qrcode.go
    - internal/qrcode/qrcode_test.go
    - go.mod
    - go.sum

key-decisions:
  - "Task 1 和 Task 2 合并为一个原子提交（Task 1 会导致编译失败直到 Task 2 完成）"
  - "默认宽度使用终端高度的一半（D-02），而非终端宽度"
  - "静区缩减为 2 模块（D-03），平衡空间和扫码兼容性"

patterns-established:
  - "Cobra flag 绑定模式：包级变量 + IntVarP 直接绑定到 DTO 字段"
  - "参数化渲染函数：通过 targetWidth + quietZoneModules 支持不同配置"
  - "本地 QR 生成模式：qr.Encode + imageToString，无网络依赖"

requirements-completed: [LOGIN-01, LOGIN-02, LOGIN-03, LOGIN-04]

# Metrics
duration: 4min
completed: 2026-06-08
---

# Phase 10 Plan 01: 二维码显示优化 Summary

**boombuler/barcode 本地 QR 码生成 + --width 参数化宽度控制 + termui 死代码清理**

## Performance

- **Duration:** 4 min
- **Started:** 2026-06-08T12:57:44Z
- **Completed:** 2026-06-08T13:01:54Z
- **Tasks:** 2
- **Files modified:** 7

## Accomplishments

- 二维码完全本地生成，消除 HTTP 网络依赖（boombuler/barcode）
- 新增 `--width/-w` 参数支持用户控制二维码显示宽度
- 自动终端检测：默认宽度 = 终端高度一半，适配不同终端
- 最小宽度限制 30 列，静默提升，确保可扫描性
- 静区从 4 模块缩减为 2 模块，节省终端空间
- 删除死代码（ShowByUrl、ShowByUrlWithSize、downloadAndConvertQRCode）和 termui 依赖

## Task Commits

Each task was committed atomically:

1. **Task 1 + Task 2: --width 参数链路 + QR 核心逻辑** - `f3bde05` (feat)

Note: Task 1 和 Task 2 合并提交，因为 Task 1 会引入对 ShowQRCodeFromText 的调用（编译失败），直到 Task 2 创建该函数后才可编译。

## Files Created/Modified

- `internal/dto/login.go` - LoginReq 添加 Width int 字段
- `cmd/login.go` - 新增包级 loginReq 变量，绑定 --width/-w 参数
- `internal/handler/auth.go` - CmdLogin -> loginByCredential -> pollDeviceTokenWithQRCode 完整 width 传递链
- `internal/qrcode/qrcode.go` - 核心修改：参数化 imageToString、新增 ShowQRCodeFromText/resolveTargetWidth/clampWidth、删除死代码和 termui
- `internal/qrcode/qrcode_test.go` - 新增 4 个测试：TestClampWidth、TestResolveTargetWidth、TestGenerateQRCodeString、TestGenerateQRCodeStringWithConfig
- `go.mod` - 移除 gizak/termui 依赖
- `go.sum` - 自动更新

## Decisions Made

- Task 1 和 Task 2 合并为一个原子提交：Task 1 引入对不存在函数的调用，单独提交会导致编译失败
- 默认宽度使用终端高度的一半（D-02）：高度方向通常更受限，用一半高度作为宽度能产生更紧凑的二维码
- 静区 2 模块（D-03）：在空间节省和扫码兼容性之间取得平衡

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered

None

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- QR 码渲染已优化完成，login 命令支持 --width 参数
- 所有现有测试通过，新增测试覆盖新功能
- termui 依赖已清理，项目依赖更精简

---
*Phase: 10-qr-optimization*
*Completed: 2026-06-08*

## Self-Check: PASSED

- All 7 modified files verified present
- Commit f3bde05 verified in git log
- SUMMARY.md created at `.planning/phases/10-qr-optimization/10-01-SUMMARY.md`
