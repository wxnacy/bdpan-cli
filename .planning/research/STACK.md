# Stack Research

**Domain:** 优化 login 命令二维码显示 & 新增 logout 命令
**Researched:** 2026-06-08
**Confidence:** HIGH

## 结论：无需新增外部依赖

经过分析现有代码库，**两个功能都可以完全使用已有依赖实现**。当前技术栈已经覆盖了所有需要的能力。

## 现有技术栈分析

### 二维码显示优化（已有能力）

| 技术 | 版本 | 用途 | 当前状态 |
|------|------|------|----------|
| `boombuler/barcode` | v1.0.2 | QR 码生成 | 已用于 `CreateQRCodeImage` |
| `charmbracelet/bubbletea` | v1.2.0 | 终端 TUI 框架 | 已用于 `qrModel` 二维码展示 |
| `charmbracelet/lipgloss` | v1.1.1 | 终端样式渲染 | 已用于标题、提示、样式 |
| `golang.org/x/term` | v0.35.0 | 终端尺寸检测 | 已用于 `detectQRMaxRows` |
| `muesli/termenv` | v0.16.0 | 终端能力检测 | bubbletea 间接依赖 |

**当前实现分析：**
- `qrcode.ShowQRCodeWithCallback` 已实现完整的 TUI 交互（倒计时、取消、超时）
- `imageToString` 使用 ANSI 背景色块渲染，已是最佳终端 QR 方案
- `calcQRCodeScale` 已根据终端高度自适应缩放
- `detectQRMaxRows` 已检测终端可用行数

**可优化方向（纯代码层面）：**
- 添加 `--qr-width` / `--qr-height` CLI 参数控制二维码显示大小
- 调整 `targetWidth` 默认值（当前 80 列，可降低为 40-60 列提高兼容性）
- 优化 `quietZoneModules` 静区大小
- 在非 TTY 环境下输出纯文本 URL 供手动打开

### logout 命令（已有能力）

| 技术 | 用途 | 当前状态 |
|------|------|----------|
| `spf13/cobra` | CLI 命令框架 | 已有 15+ 命令 |
| `os.Remove` | 删除 access.json | 标准库，无需引入 |
| `config.Access` | access token 数据结构 | 已有完整的 Save/Get/IsExpired |
| `output.Successf` | 用户友好输出 | 已有绿色成功提示 |

**实现分析：**
- logout 核心逻辑：删除 `access.json` 文件（`os.Remove`）
- 可选：清理内存中的 token 状态（`AuthHandler.accessToken`）
- 可选：提示用户是否同时清理 credential.json
- 不需要调用百度 API（百度 OAuth 无标准 logout 端点）

## 不需要引入的依赖

| 库 | 原因 | 替代方案 |
|----|------|----------|
| `skip2/go-qrcode` | 纯 Go QR 生成，但我们已从 URL 下载图片 | 继续用 `boombuler/barcode` |
| `mdp/qrterm` | 终端 QR 渲染，但功能不如当前实现 | 继续用 ANSI 背景色块方案 |
| `charmbracelet/gum` | CLI 交互组件，但项目已用 bubbletea | 继续用 bubbletea |
| `manifoldco/promptui` | 交互式提示，已在 go.mod 但未用于 logout | logout 不需要交互确认（用 `--yes` flag） |

## 关键代码位置

| 功能 | 文件 | 关键函数 |
|------|------|----------|
| QR 码生成 | `internal/qrcode/qrcode.go` | `imageToString`, `calcQRCodeScale`, `detectQRMaxRows` |
| QR TUI 展示 | `internal/qrcode/qrcode.go` | `ShowQRCodeWithCallback`, `qrModel` |
| 登录流程 | `internal/handler/auth.go` | `pollDeviceTokenWithQRCode` |
| Access 管理 | `internal/config/access.go` | `SaveAccess`, `GetAccess`, `IsExpired` |
| 命令入口 | `cmd/login.go` | `loginCmd` |

## 实现方案

### 优化 login 二维码显示

**改动范围：** `internal/qrcode/qrcode.go` + `cmd/login.go`

1. `cmd/login.go` 添加参数：
   - `--qr-width` (int, 默认 40): 二维码目标显示宽度
   - `--qr-height` (int, 默认 0): 最大显示行数，0 表示自动检测

2. `qrcode.ShowQRCodeWithCallback` 接受新参数，传递给 `imageToString`

3. `imageToString` 使用参数化的 `targetWidth` 和 `maxRows`

### 新增 logout 命令

**改动范围：** `cmd/logout.go` + `internal/config/access.go`

1. `internal/config/access.go` 添加 `DeleteAccess()` 函数
2. `cmd/logout.go` 新建命令：
   - 删除 `access.json`
   - 输出成功/失败提示
   - 可选 `--credential` 参数同时清理 credential.json

## Version Compatibility

| 包 | 兼容性 | 说明 |
|----|--------|------|
| `boombuler/barcode` v1.0.2 | 与 Go 1.24 兼容 | 稳定，无 CGO |
| `charmbracelet/bubbletea` v1.2.0 | 与 Go 1.24 兼容 | 活跃维护 |
| `golang.org/x/term` v0.35.0 | 与 Go 1.24 兼容 | 标准扩展库 |

## Sources

- `go.mod` — 当前依赖版本
- `internal/qrcode/qrcode.go` — 现有 QR 实现
- `internal/handler/auth.go` — 登录流程
- `internal/config/access.go` — Access 管理
- `cmd/*.go` — 现有命令模式

---
*Stack research for: v1.2 命令增强 — 优化 login 二维码显示 & 新增 logout 命令*
*Researched: 2026-06-08*
