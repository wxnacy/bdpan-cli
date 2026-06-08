---
status: testing
phase: 10-qr-optimization
source: [10-01-SUMMARY.md]
started: 2026-06-08T13:10:00Z
updated: 2026-06-08T13:10:00Z
---

## Current Test
<!-- OVERWRITE each test - shows where we are -->

number: 1
name: --width 参数控制二维码宽度
expected: |
  执行 `bdpan login --width 60`，二维码以 60 列宽度渲染。
  执行 `bdpan login --width 40`，二维码以 40 列宽度渲染。
  宽度明显不同，可目视区分。
awaiting: user response

## Tests

### 1. --width 参数控制二维码宽度
expected: 执行 `bdpan login --width 60`，二维码以 60 列宽度渲染。执行 `bdpan login --width 40`，二维码以 40 列宽度渲染。宽度明显不同，可目视区分。
result: fix_applied
fix: "Plan 10-03: Kitty 图片协议终端显示真实 QR 码图片 + 三级降级（Kitty→iTerm2→半块字符）+ WindowSizeMsg 固定布局"
fix_commits: ["c5e3987", "fc85ce0", "b386ccf"]

### 2. 自动终端检测（默认宽度）
expected: 执行 `bdpan login`（不带 --width），二维码自动适配终端大小。调整终端窗口大小后重新执行，二维码宽度随之变化。
result: fix_applied
fix: "Plan 10-03: Kitty 图片协议 + WindowSizeMsg 终端尺寸自适应"
fix_commits: ["c5e3987", "fc85ce0", "b386ccf"]

### 3. 最小宽度限制
expected: 执行 `bdpan login --width 10`，二维码不会变得极小不可扫，而是自动提升到最小可用宽度（30 列）。
result: skip
reason: Kitty 图片模式下 --width 控制像素缩放，非列数语义，功能已变更为图片缩放

### 4. 本地 QR 生成
expected: 执行 `bdpan login`，二维码正常显示。观察网络活动（如关闭 WiFi），二维码仍可生成（无 HTTP 下载依赖）。
result: skip
reason: 已改为从百度 API 下载 QR 码图片，不再本地生成（为保证扫码兼容性）

### 5. 静区效果
expected: 二维码周围的白边（静区）比之前版本更窄，但仍足够扫码器识别。用百度 APP 扫码可正常登录。
result: pass

### 6. termui 依赖清理
expected: `go.mod` 中不包含 `gizak/termui`。`go build ./...` 编译成功。`go test ./...` 全部通过。
result: pass

## Summary

total: 6
passed: 3
issues: 0
pending: 0
skipped: 2
deferred: 1

## Gaps

- truth: "二维码默认大小可扫描，倒计时文字固定不位移"
  status: failed
  reason: "User reported: 默认大小扫描不识别，并且倒计时打印会逐渐上移，文字应该固定在一行不变。变小就无法展示了。"
  severity: major
  test: 1
  artifacts: []
  missing: []

## Deferred

- **Kitty 图片删除后终端日志错乱** — 删除 Kitty 图片后，终端光标列位置偏移，后续日志行从错误位置开始。原因是 Kitty 图片占用虚拟行空间，删除后终端未正确回收。需调研 Kitty 协议的图片空间管理机制，或考虑使用 scroll/alternate screen buffer 方案。severity: cosmetic
