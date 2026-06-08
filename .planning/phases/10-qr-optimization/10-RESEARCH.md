# Phase 10: 二维码显示优化 - Research

**Researched:** 2026-06-08
**Domain:** 终端二维码渲染、QR 编码、终端尺寸检测
**Confidence:** HIGH

## Summary

本阶段优化 login 命令的二维码渲染流程。当前实现通过 HTTP 下载百度返回的二维码图片再转为 ANSI 字符渲染，存在网络依赖和硬编码宽度问题。核心改动是：(1) 使用已有的 `boombuler/barcode` 库本地生成 QR 码，完全跳过 HTTP 下载；(2) 参数化宽度控制，支持 `--width` 和自动终端检测；(3) 调整默认尺寸策略和静区大小；(4) 清理死代码和 `termui` 依赖。

关键发现：`generateQRCodeString(text string)` 函数已存在于 `qrcode.go:427-435`，使用 `qr.Encode` 本地生成 QR 码并调用 `imageToString` 渲染——这是 LOGIN-03 的现成基础。当前的 `imageToString` 硬编码 `targetWidth=80` 和 `quietZoneModules=4`，需要参数化。

**Primary recommendation:** 新增 `ShowQRCodeFromText` 函数，复用 `generateQRCodeString` 的本地生成逻辑，参数化 `imageToString` 和 `calcQRCodeScale` 以支持宽度/静区配置，然后在 `auth.go` 调用点切换到新函数。

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| QR 码本地生成 | qrcode 包 | — | boombuler/barcode 已在 go.mod 中，qrcode 包已有生成函数 |
| ANSI 字符渲染 | qrcode 包 | — | imageToString 是核心渲染函数，需参数化 |
| 终端尺寸检测 | qrcode 包 | golang.org/x/term | detectQRMaxRows 已使用 term.GetSize，需扩展宽度检测 |
| --width 参数解析 | cmd/login.go | dto.LoginReq | Cobra 命令参数定义 + DTO 传递 |
| 登录流程编排 | handler/auth.go | — | 调用点从 ShowQRCodeWithCallback 切换到 ShowQRCodeFromText |

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

- **D-01:** `--width` 参数单位为终端列数（如 `--width 60` 表示 60 列）
- **D-02:** 默认宽度 = 终端高度的一半对应的列数（不再撑满终端），缩小白边
- **D-03:** 静区（quiet zone）从 4 模块缩减为 1-2 模块，减少空间浪费
- **D-04:** 最小宽度为 30 列，低于此值自动提升到 30 列
- **D-05:** 低于最小宽度时静默提升（不警告用户），因为这是自动检测场景
- **D-06:** 纯本地生成，使用 boombuler/barcode 从 URL 字符串直接生成 QR 码，完全跳过 HTTP 下载
- **D-07:** 新增 `ShowQRCodeFromText` 函数，保留旧 `ShowQRCodeWithCallback` 接口兼容
- **D-08:** `ShowQRCodeFromText` 接受文本内容（URL 字符串）和 timeout，内部本地生成 ANSI 字符渲染
- **D-09:** 删除 `ShowByUrl` 和 `ShowByUrlWithSize` 死代码（无调用方）
- **D-10:** 移除 `termui` 依赖（`github.com/gizak/termui/v3`），仅被死代码使用

### Claude's Discretion

无（所有决策已由用户明确指定）

### Deferred Ideas (OUT OF SCOPE)

None
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| LOGIN-01 | 添加 `--width` 参数控制二维码显示宽度 | cmd/login.go 添加 Cobra 参数，dto.LoginReq 添加 Width 字段，传递到 qrcode 包 |
| LOGIN-02 | 自动检测终端宽度，动态调整二维码大小（替代硬编码 80 列） | `golang.org/x/term.GetSize` 已在项目中使用，需扩展到宽度检测并参数化 imageToString |
| LOGIN-03 | 使用 boombuler/barcode 本地生成二维码，跳过 HTTP 下载环节 | `generateQRCodeString` 已存在（qrcode.go:427），`boombuler/barcode v1.0.2` 已在 go.mod |
| LOGIN-04 | 二维码宽度设置最小限制，防止生成不可扫描的二维码 | 在 ShowQRCodeFromText 入口处 clamp 到最小 30 列，静默提升（D-05） |
</phase_requirements>

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| boombuler/barcode | v1.0.2 | QR 码本地生成 | 已在 go.mod 中，`qr.Encode` 返回 `image.Image`，可直接传入 `imageToString` |
| golang.org/x/term | v0.35.0 | 终端尺寸检测 | 已在项目中使用（qrcode.go:381, bdtools/file.go:300），`GetSize(fd)` 返回 width/height |
| charmbracelet/bubbletea | v1.2.0 | 二维码交互式展示 | 已有 qrModel 实现，支持倒计时、取消、成功通知 |
| charmbracelet/lipgloss | v1.1.1-0.20250404203927 | TUI 样式 | 已用于 qrModel.View() 的标题、提示、帮助文本渲染 |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| spf13/cobra | v1.7.0 | --width 参数定义 | cmd/login.go 的 init() 中添加 Flag |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| boombuler/barcode (本地生成) | 继续 HTTP 下载 | HTTP 方案有网络依赖、延迟高、失败率高；本地方案零网络依赖、瞬间生成 |

**Installation:** 无需安装新依赖，所有库已在 go.mod 中。

**Version verification:**
```
boombuler/barcode v1.0.2 — 已在 go.sum 中确认
golang.org/x/term v0.35.0 — 已在 go.sum 中确认
```

## Package Legitimacy Audit

> 本阶段不安装任何新外部包。所有依赖已在 go.mod 中。

| Package | Registry | Age | Downloads | Source Repo | slopcheck | Disposition |
|---------|----------|-----|-----------|-------------|-----------|-------------|
| boombuler/barcode | Go modules | ~10 years | — | github.com/boombuler/barcode | N/A (existing dep) | Approved (existing) |
| golang.org/x/term | Go modules | ~6 years | — | Go standard extension | N/A (existing dep) | Approved (existing) |

**Packages removed due to slopcheck [SLOP] verdict:** none
**Packages flagged as suspicious [SUS]:** none

*本阶段无新包安装，所有依赖已在项目中使用。*

## Architecture Patterns

### System Architecture Diagram

```
用户执行 bdpan login
    │
    ▼
cmd/login.go ─── 解析 --width 参数 ──▶ dto.LoginReq.Width
    │
    ▼
handler/auth.go:CmdLogin()
    │
    ▼
handler/auth.go:pollDeviceTokenWithQRCode()
    │
    ├── goroutine 1: 轮询 token（每 5 秒，最多 10 次）
    │
    └── goroutine 2: qrcode.ShowQRCodeFromText(url, timeout, width, channels)
                          │
                          ▼
                    generateQRCodeString(url)  ← boombuler/barcode 本地生成
                          │
                          ▼
                    imageToString(img, maxRows, targetWidth, quietZone)
                          │  ← 参数化：宽度、静区、终端检测
                          ▼
                    qrModel (Bubble Tea) ──▶ ANSI 字符渲染 + 倒计时 + 交互
```

### Recommended Project Structure

```
internal/qrcode/
├── qrcode.go           # 核心文件：ShowQRCodeFromText（新增）、imageToString（修改）、calcQRCodeScale（修改）
├── qrcode_test.go      # 现有测试 + 新增测试
```

修改文件：
```
cmd/login.go             # 添加 --width 参数
internal/dto/login.go    # LoginReq 添加 Width 字段
internal/handler/auth.go # 调用点切换到 ShowQRCodeFromText
go.mod                   # 移除 gizak/termui/v3（go mod tidy）
go.sum                   # 自动更新
```

### Pattern 1: 参数化 imageToString

**What:** 将 `imageToString` 的硬编码参数（targetWidth=80, quietZoneModules=4）改为函数参数
**When to use:** 当需要支持不同宽度和静区配置时
**Example:**
```go
// 当前实现（qrcode.go:318）— 硬编码
const quietZoneModules = 4
scale := calcQRCodeScale(width, height, 80, maxRows, quietZoneModules)

// 修改后 — 参数化
func imageToString(img image.Image, maxRows int, targetWidth int, quietZoneModules int) string {
    // ...
    scale := calcQRCodeScale(width, height, targetWidth, maxRows, quietZoneModules)
    // ...
}
```

### Pattern 2: ShowQRCodeFromText 函数签名

**What:** 新增函数，接受文本内容而非图片 URL
**When to use:** LOGIN-03 要求本地生成 QR 码
**Example:**
```go
// 复用已有的 generateQRCodeString（qrcode.go:427-435）
func ShowQRCodeFromText(text string, timeout time.Duration, width int,
    successChan <-chan bool, cancelChan chan<- bool, timeoutChan chan<- bool) error {

    // 1. 计算实际显示宽度
    targetWidth := resolveTargetWidth(width)  // --width 或自动检测

    // 2. 本地生成 QR 码字符串
    qrStr, err := generateQRCodeStringWithParams(text, targetWidth, quietZoneModules)
    if err != nil {
        return err
    }

    // 3. 启动 Bubble Tea 交互式展示（复用 qrModel）
    m := qrModel{
        qrCode:    qrStr,
        remaining: int(timeout / time.Second),
        totalTime: int(timeout / time.Second),
    }
    // ... 与 ShowQRCodeWithCallback 相同的 channel 通信逻辑
}
```

### Pattern 3: 默认宽度计算（D-02）

**What:** 默认宽度 = 终端高度的一半对应的列数
**When to use:** 用户未指定 --width 时
**Example:**
```go
func resolveTargetWidth(userWidth int) int {
    if userWidth > 0 {
        return clampWidth(userWidth)  // D-04: 最小 30 列
    }
    // D-02: 默认 = 终端高度的一半
    _, termH, err := term.GetSize(int(os.Stdout.Fd()))
    if err != nil || termH <= 0 {
        return 40  // 安全默认值
    }
    defaultWidth := termH / 2
    return clampWidth(defaultWidth)
}

func clampWidth(w int) int {
    if w < 30 {  // D-04: 最小宽度
        return 30  // D-05: 静默提升
    }
    return w
}
```

### Anti-Patterns to Avoid

- **保留 HTTP 降级方案:** 用户明确要求纯本地生成（D-06），不要保留 HTTP 下载作为 fallback
- **参数传递遗漏:** `--width` 从 cmd -> dto -> handler -> qrcode 必须完整传递，不要在中间层丢失
- **宽度计算中使用终端宽度:** D-02 明确说"默认宽度 = 终端高度的一半"，不是终端宽度的一半

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| QR 码生成 | 自己实现 QR 编码算法 | boombuler/barcode/qr.Encode | QR 编码复杂度极高（纠错、掩码、版本选择），库已成熟 |
| 终端尺寸检测 | 解析 $COLUMNS/$LINES 环境变量 | golang.org/x/term.GetSize | 环境变量不可靠（可能未设置），term.GetSize 直接查询 TTY |
| ANSI 背景色渲染 | 拼接 ANSI 转义序列字符串 | 复用现有 imageToString 的常量和逻辑 | 已验证在深色/浅色终端均可工作 |

**关键洞察:** `generateQRCodeString` 函数已存在于代码库中（qrcode.go:427-435），直接复用即可，无需重新实现。

## Common Pitfalls

### Pitfall 1: imageToString 参数化破坏现有调用

**What goes wrong:** 修改 `imageToString` 签名后，`generateQRCodeString`（qrcode.go:434）和 `downloadAndConvertQRCode`（qrcode.go:295）的调用会编译失败
**Why it happens:** `imageToString` 目前被两处调用，参数化后需要同步更新
**How to avoid:** 方案 A：为 `imageToString` 新增参数，更新所有调用点；方案 B：新增 `imageToStringWithConfig` 函数，保留旧签名作为 wrapper
**Warning signs:** 编译错误 `not enough arguments in call to imageToString`

### Pitfall 2: 静区缩减导致扫码失败

**What goes wrong:** 静区从 4 模块减到 1-2 模块后，某些扫码器可能无法识别
**Why it happens:** QR 码标准要求 4 模块静区，但大多数现代扫码器容忍更小的静区
**How to avoid:** 使用 2 模块作为默认值（平衡空间和兼容性），不要减到 0
**Warning signs:** 用户反馈扫码失败

### Pitfall 3: termui 移除不完整

**What goes wrong:** 删除 `ShowByUrl`/`ShowByUrlWithSize` 后忘记运行 `go mod tidy`，termui 残留在 go.mod
**Why it happens:** 手动删除代码但不清理模块依赖
**How to avoid:** 删除代码后必须运行 `go mod tidy`，验证 `go.sum` 中不再包含 gizak/termui
**Warning signs:** `go mod tidy` 后 go.sum 仍包含 termui 条目

### Pitfall 4: 默认宽度计算逻辑误解

**What goes wrong:** 将"终端高度的一半"误解为"终端宽度的一半"
**Why it happens:** D-02 说"默认宽度 = 终端高度的一半对应的列数"，直觉上容易混淆
**How to avoid:** 明确代码：`defaultWidth := termHeight / 2`，不是 `termWidth / 2`
**Warning signs:** 二维码在宽屏终端上过大或在高窄终端上过小

### Pitfall 5: calcQRCodeScale 宽度约束未考虑 ANSI 双字符

**What goes wrong:** `targetWidth` 参数直接用终端列数，但每个模块输出 2 个空格（`ansiBlack = "\x1b[40m  "`），实际占用是模块数 x 2
**Why it happens:** `calcQRCodeScale` 的 `scaleByWidth = width / targetWidth` 计算的是图片像素到模块的映射，不直接对应终端列数
**How to avoid:** 需要重新计算：目标模块数 = `targetWidth / 2`（因为每模块 2 字符），然后 `scaleByWidth = imgWidth / (targetWidth / 2)`
**Warning signs:** 二维码实际显示宽度与 `--width` 参数不一致

## Code Examples

Verified patterns from official sources:

### 现有 generateQRCodeString（可直接复用）

```go
// Source: internal/qrcode/qrcode.go:427-435
func generateQRCodeString(text string) (string, error) {
	qrCode, err := qr.Encode(text, qr.M, qr.Auto)
	if err != nil {
		return "", err
	}
	return imageToString(qrCode, 0), nil
}
```

### 现有终端尺寸检测（可复用模式）

```go
// Source: internal/qrcode/qrcode.go:373-392
func detectQRMaxRows() int {
	const (
		defaultMaxRows = 24
		reservedRows   = 10
		minMaxRows     = 12
	)
	h := 0
	if _, termH, err := term.GetSize(int(os.Stdout.Fd())); err == nil {
		h = termH
	}
	if h <= 0 {
		return defaultMaxRows
	}
	maxRows := h - reservedRows
	if maxRows < minMaxRows {
		return minMaxRows
	}
	return maxRows
}
```

### 现有 calcQRCodeScale（需修改）

```go
// Source: internal/qrcode/qrcode.go:400-425
// 需要修改：将 targetWidth 从模块数改为终端列数（考虑每模块 2 字符）
func calcQRCodeScale(width, height, targetWidth, maxRows, quietZoneModules int) int {
	if targetWidth <= 0 {
		targetWidth = 80
	}
	scaleByWidth := width / targetWidth  // 需要修改为 width / (targetWidth / 2)
	if scaleByWidth < 1 {
		scaleByWidth = 1
	}
	// ... 高度约束逻辑不变
}
```

### login.go --width 参数添加模式

```go
// Source: 参考 cmd/download.go 的 --output-dir 参数定义模式
func init() {
	rootCmd.AddCommand(loginCmd)
	loginCmd.Flags().IntP("width", "w", 0, "二维码显示宽度（列数），0 表示自动检测")
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| HTTP 下载二维码图片 | 本地 boombuler/barcode 生成 | Phase 10（本次） | 零网络依赖，瞬间生成 |
| 硬编码 80 列宽度 | 参数化 + 自动检测 | Phase 10（本次） | 适配不同终端 |
| 4 模块静区 | 1-2 模块静区 | Phase 10（本次） | 节省空间 |
| termui 渲染（死代码） | 删除 | Phase 10（本次） | 减少依赖 |

**Deprecated/outdated:**
- `ShowByUrl` / `ShowByUrlWithSize`: 使用 termui 渲染，无调用方，应删除
- `downloadAndConvertQRCode`: HTTP 下载方案，被 `generateQRCodeString` 本地方案替代后成为死代码

## Assumptions Log

> 所有决策来自用户 CONTEXT.md，无假设性声明。

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| — | 无假设 | — | — |

**所有决策均为用户锁定决策（D-01 ~ D-10），无 ASSUMED 标签。**

## Open Questions (RESOLVED)

1. **calcQRCodeScale 的 targetWidth 参数语义变更** — RESOLVED
   - What we know: 当前 `targetWidth` 是图片像素宽度的采样步长，不是终端列数
   - What's unclear: 修改后 `targetWidth` 应该直接表示终端列数，还是保持原有语义并在外层转换
   - Resolution: 修改 `calcQRCodeScale` 让 `targetWidth` 直接表示终端列数（内部除以 2 转换为模块数），语义更清晰。Plan 10-01 Task 2 Step 4 实现此变更。

2. **downloadAndConvertQRCode 是否保留** — RESOLVED
   - What we know: 该函数被 `ShowQRCodeWithCallback` 调用，而 `ShowQRCodeWithCallback` 是公共 API
   - What's unclear: 是否有外部项目依赖 `ShowQRCodeWithCallback`
   - Resolution: 保留 `ShowQRCodeWithCallback` 兼容接口（D-07），但内部改为调用本地生成；`downloadAndConvertQRCode` 变为死代码后删除。Plan 10-01 Task 2 Step 1 执行删除。

## Environment Availability

> 本阶段无外部依赖，所有库已在 go.mod 中。

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go runtime | 编译 | ✓ | 1.24.0 | — |
| boombuler/barcode | QR 生成 | ✓ | v1.0.2 (go.mod) | — |
| golang.org/x/term | 终端检测 | ✓ | v0.35.0 (go.mod) | — |

**Missing dependencies with no fallback:** none
**Missing dependencies with fallback:** none

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go testing (标准库) |
| Config file | none — 使用 `go test` |
| Quick run command | `go test ./internal/qrcode/ -v -count=1` |
| Full suite command | `go test ./... -count=1` |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| LOGIN-01 | --width 参数传递到 QR 渲染 | unit | `go test ./internal/qrcode/ -run TestShowQRCodeFromText -v` | ❌ Wave 0 |
| LOGIN-02 | 自动检测终端宽度 | unit | `go test ./internal/qrcode/ -run TestResolveTargetWidth -v` | ❌ Wave 0 |
| LOGIN-03 | 本地生成 QR 码（无 HTTP） | unit | `go test ./internal/qrcode/ -run TestGenerateQRCodeString -v` | ❌ Wave 0 |
| LOGIN-04 | 最小宽度限制 | unit | `go test ./internal/qrcode/ -run TestClampWidth -v` | ❌ Wave 0 |

### Sampling Rate

- **Per task commit:** `go test ./internal/qrcode/ -v -count=1`
- **Per wave merge:** `go test ./... -count=1`
- **Phase gate:** Full suite green before `/gsd-verify-work`

### Wave 0 Gaps

- [ ] `internal/qrcode/qrcode_test.go` — 需新增 `TestShowQRCodeFromText`、`TestResolveTargetWidth`、`TestClampWidth` 测试
- [ ] 现有测试 `TestImageToStringContainsANSIBlocks` 和 `TestCalcQRCodeScaleHeightLimit` 需更新以适配参数化后的 `imageToString` 签名

## Sources

### Primary (HIGH confidence)

- `internal/qrcode/qrcode.go` — 当前实现全文，所有函数签名和逻辑
- `internal/handler/auth.go:359-414` — `pollDeviceTokenWithQRCode` 调用点
- `cmd/login.go` — login 命令定义
- `internal/dto/login.go` — LoginReq 结构体
- `/Users/wxnacy/go/pkg/mod/github.com/boombuler/barcode@v1.0.2/qr/encoder.go` — `qr.Encode` 函数签名：`func Encode(content string, level ErrorCorrectionLevel, mode Encoding) (barcode.Barcode, error)`
- `/Users/wxnacy/go/pkg/mod/github.com/boombuler/barcode@v1.0.2/qr/qrcode.go` — `qrcode` 实现 `image.Image` 接口（Bounds, At, ColorModel）
- `go.mod` / `go.sum` — 依赖版本确认

### Secondary (MEDIUM confidence)

- `.planning/codebase/ARCHITECTURE.md` — 系统架构、组件职责、数据流
- `.planning/codebase/STACK.md` — 技术栈、关键依赖

### Tertiary (LOW confidence)

- 无

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — 所有库已在项目中，版本已确认
- Architecture: HIGH — 基于现有代码结构分析，模式清晰
- Pitfalls: HIGH — 基于代码审查发现的实际问题（ANSI 双字符、参数化影响）

**Research date:** 2026-06-08
**Valid until:** 2026-07-08（30 天，依赖版本稳定）
