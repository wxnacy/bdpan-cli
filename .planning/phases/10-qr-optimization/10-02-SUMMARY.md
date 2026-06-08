---
phase: 10-qr-optimization
plan: 02
subsystem: ui
tags: [qrcode, unicode, half-block, lipgloss, bubbletea, terminal-rendering]

# Dependency graph
requires:
  - phase: 10-qr-optimization/10-01
    provides: "QR code local generation, ANSI rendering, terminal size detection"
provides:
  - "Unicode half-block character QR rendering (4x density improvement)"
  - "lipgloss.Place fixed layout preventing countdown text drift"
  - "WindowSizeMsg handling for terminal resize responsiveness"
affects: [login, terminal-ui]

# Tech tracking
tech-stack:
  added: []
  patterns: ["half-block Unicode rendering (▀/▄/█)", "lipgloss.Place fixed layout pattern"]

key-files:
  created: []
  modified:
    - "internal/qrcode/qrcode.go"
    - "internal/qrcode/qrcode_test.go"

key-decisions:
  - "半块字符方案（方案 B）替代 ANSI 背景色块，密度提升 4 倍"
  - "calcQRCodeScale 新增 charsPerModule 参数，兼容 ANSI(2) 和半块(1) 两种方案"
  - "resolveTargetWidth 默认宽度改为 max(终端高度, 40)，保证半块方案下可扫描"
  - "lipgloss.Place 固定布局防止倒计时文字偏移，width/height=0 时回退到直接渲染"

patterns-established:
  - "半块字符 QR 渲染: imageToStringHalfBlock 使用 Unicode 半块字符（▀/▄/█/空格）编码上下两行像素"
  - "lipgloss.Place 固定布局: 终端 UI 使用 Place 确保每帧尺寸一致，防止光标偏移"

requirements-completed: [LOGIN-01, LOGIN-02, LOGIN-03]

# Metrics
duration: 4min
completed: 2026-06-08
---

# Phase 10 Plan 02: Gap Closure Summary

**Unicode 半块字符 QR 渲染（4 倍密度）+ lipgloss.Place 固定布局消除倒计时偏移**

## Performance

- **Duration:** 4 min
- **Started:** 2026-06-08T13:51:05Z
- **Completed:** 2026-06-08T13:55:28Z
- **Tasks:** 2
- **Files modified:** 2

## Accomplishments

- 新增 `imageToStringHalfBlock` 函数，使用 Unicode 半块字符（▀/▄/█/空格）渲染二维码，密度相比 ANSI 背景色块方案提升 4 倍
- `calcQRCodeScale` 新增 `charsPerModule` 参数，兼容 ANSI（2 字符/模块）和半块（1 字符/模块）两种渲染方案
- `resolveTargetWidth` 默认宽度从 `终端高度/2` 改为 `max(终端高度, 40)`，保证半块方案下二维码可被手机扫码器识别
- `qrModel` 新增 `width`/`height` 字段，处理 `tea.WindowSizeMsg` 实现终端 resize 自适应
- `View` 使用 `lipgloss.JoinVertical` + `lipgloss.Place` 固定布局，消除倒计时文字上下偏移

## Task Commits

Each task was committed atomically:

1. **Task 1: 半块字符渲染 + calcQRCodeScale 适配** - RED: `7070963` (test), GREEN: `a6bf50e` (feat)
2. **Task 2: lipgloss.Place 固定布局 + WindowSizeMsg 处理** - `3b215ee` (feat)

## Files Created/Modified

- `internal/qrcode/qrcode.go` - 新增半块字符常量、imageToStringHalfBlock 函数、lipgloss.Place 固定布局、WindowSizeMsg 处理
- `internal/qrcode/qrcode_test.go` - 新增 TestImageToStringHalfBlock、TestImageToStringHalfBlockContent、TestCalcQRCodeScaleHalfBlockHeightLimit，更新 TestCalcQRCodeScaleHeightLimit 和 TestGenerateQRCodeStringWithConfig

## Decisions Made

- 选择半块字符方案（方案 B）而非 Braille 方案（方案 D），因为半块字符终端兼容性极高且实现简单
- `calcQRCodeScale` 使用 `charsPerModule` 参数而非拆分两个函数，保持接口统一
- `imageToString` 保留为内部函数，不删除，保持向后兼容（`generateQRCodeString` 仍使用）
- `resolveTargetWidth` 最小宽度从 30 提升到 40，因为半块方案下 30 模块对应 30 列（而非 60 列），需要更高下限

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered

None

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- UAT 测试 1 的两个问题（二维码大小不可扫描、倒计时文字偏移）已修复
- 需要人工验证：执行 `bdpan login` 确认二维码可扫描、倒计时无偏移、resize 自适应
- Phase 10 gap closure 完成

## Self-Check: PASSED

- [x] internal/qrcode/qrcode.go - FOUND
- [x] internal/qrcode/qrcode_test.go - FOUND
- [x] .planning/phases/10-qr-optimization/10-02-SUMMARY.md - FOUND
- [x] Commit 7070963 (RED) - FOUND
- [x] Commit a6bf50e (GREEN) - FOUND
- [x] Commit 3b215ee (Task 2) - FOUND

---
*Phase: 10-qr-optimization*
*Completed: 2026-06-08*
