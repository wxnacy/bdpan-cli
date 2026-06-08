---
phase: 10-qr-optimization
plan: 03
subsystem: qrcode
tags: [kitty-protocol, iterm2, terminal-images, bubbletea, qr-code]

# Dependency graph
requires:
  - phase: 10-qr-optimization
    provides: 半块字符渲染方案和 ShowQRCodeFromText 基础架构
provides:
  - Kitty Graphics Protocol 终端图片渲染
  - iTerm2 Inline Images 终端图片渲染
  - 三级降级链：Kitty -> iTerm2 -> 半块字符
  - 终端图片协议环境变量检测
  - countdownModel 图片模式倒计时
affects: [login, qrcode]

# Tech tracking
tech-stack:
  added: [dolmen-go/kittyimg]
  patterns: [图片协议检测+降级链, Bubble Tea 外部图片显示]

key-files:
  created: []
  modified:
    - internal/qrcode/qrcode.go
    - internal/qrcode/qrcode_test.go
    - go.mod
    - go.sum

key-decisions:
  - "使用 dolmen-go/kittyimg 库：API 极简、零外部依赖、production-ready"
  - "图片在 Bubble Tea 之前显示：避免与 TUI 框架渲染循环冲突"
  - "三级降级链：Kitty -> iTerm2 -> 半块字符，保证所有终端可用"
  - "countdownModel 独立于 qrModel：图片模式不需要渲染 QR 码字符串"

patterns-established:
  - "终端图片协议检测：基于环境变量的 detectImageProtocol() 函数"
  - "图片渲染降级链：协议检测 -> 图片显示 -> 字符降级"

requirements-completed: [QR-01, QR-02]

# Metrics
duration: 8min
completed: 2026-06-08
---

# Phase 10 Plan 03: Kitty 图片协议支持 Summary

**Kitty Graphics Protocol 终端图片渲染，支持 Kitty/iTerm2/半块字符三级降级链，解决二维码过小无法扫描问题**

## Performance

- **Duration:** 8 min
- **Started:** 2026-06-08T14:21:56Z
- **Completed:** 2026-06-08T14:30:00Z
- **Tasks:** 3
- **Files modified:** 4

## Accomplishments

- 实现 Kitty Graphics Protocol 终端图片渲染，二维码以真实图片尺寸显示
- 实现 iTerm2 Inline Images 协议作为第二级降级方案
- 建立 Kitty -> iTerm2 -> 半块字符三级降级链，保证所有终端可用
- 添加终端图片协议环境变量检测（Ghostty、Kitty、WezTerm、iTerm2、Rio）
- 图片模式下 Bubble Tea 只处理倒计时，避免与 TUI 框架冲突
- 退出时自动清理终端图片，释放内存
- 14 个测试全部通过（10 个原有 + 4 个新增）

## Task Commits

Each task was committed atomically:

1. **Task 1: 添加 kittyimg 依赖和终端检测函数** - `c5e3987` (feat)
2. **Task 2: 重写 ShowQRCodeFromText 支持 Kitty 图片渲染** - `fc85ce0` (feat)
3. **Task 3: 添加测试用例验证终端检测和渲染** - `b386ccf` (test)

## Files Created/Modified

- `internal/qrcode/qrcode.go` - 添加 imageProtocol 类型、detectImageProtocol()、generateQRCodeImage()、clearTerminalImages()、displayIterm2Image()、showQRCodeWithImage()、showQRCodeWithHalfBlock()、countdownModel
- `internal/qrcode/qrcode_test.go` - 添加 TestDetectImageProtocol（8 子测试）、TestGenerateQRCodeImage（3 子测试）、TestClearTerminalImages、TestDisplayIterm2Image
- `go.mod` - 添加 github.com/dolmen-go/kittyimg v1.0.0 依赖
- `go.sum` - kittyimg 依赖校验和

## Decisions Made

- **使用 dolmen-go/kittyimg 库**：API 极简（Fprintln 一行调用），零外部依赖，自动处理分块传输和 zlib 压缩，production-ready
- **图片在 Bubble Tea 之前显示**：Kitty/iTerm2 转义序列直接写入 stdout，避免与 Bubble Tea 的 raw mode 渲染循环冲突
- **三级降级链**：Kitty -> iTerm2 -> 半块字符，确保所有终端都能显示二维码
- **countdownModel 独立于 qrModel**：图片模式下不需要渲染 QR 码字符串，使用独立的轻量 Model

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered

- `go get` 首次因 GitHub SSL 连接问题失败，使用 GOPROXY=goproxy.cn 代理解决
- kittyimg 初始标记为 indirect 依赖，需要在添加 import 后重新 go mod tidy

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- Kitty 图片协议支持已完成，可在 Ghostty/Kitty/WezTerm 终端显示高清二维码
- iTerm2 协议支持已完成，可在 iTerm2/Rio 终端显示高清二维码
- 半块字符降级方案保持不变，兼容所有终端
- 建议在真实终端中执行 `bdpan login` 进行集成验证

---
*Phase: 10-qr-optimization*
*Completed: 2026-06-08*

## Self-Check: PASSED

- All 4 modified files verified on disk
- All 3 task commits verified in git log
- 14 tests passing (10 existing + 4 new)
- `go build ./...` compiles successfully
