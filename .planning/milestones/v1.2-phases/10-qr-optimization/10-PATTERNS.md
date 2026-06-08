# Phase 10: 二维码显示优化 - Pattern Map

**Mapped:** 2026-06-08
**Files analyzed:** 6
**Analogs found:** 6 / 6

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|---|---|---|---|---|
| `internal/qrcode/qrcode.go` | utility | transform | self (existing) | exact -- 修改已有文件 |
| `internal/qrcode/qrcode_test.go` | test | request-response | self (existing) | exact -- 扩展已有测试 |
| `cmd/login.go` | config | request-response | `cmd/download.go` | exact |
| `internal/dto/login.go` | model | CRUD | `internal/dto/file.go` (DownloadReq) | exact |
| `internal/handler/auth.go` | controller | event-driven | self (existing) | exact -- 修改已有调用点 |
| `go.mod` / `go.sum` | config | -- | 手动 `go mod tidy` | -- |

## Pattern Assignments

### `internal/qrcode/qrcode.go` (utility, transform)

**Analog:** self -- `/Users/wxnacy/Projects/bdpan-cli/internal/qrcode/qrcode.go`

本文件是主要修改目标。以下是需要修改/新增的关键区域和具体代码摘录。

**Imports (lines 1-20) -- 需删除 termui 相关导入:**
```go
// 当前 imports 包含 termui（需删除这两行）：
import (
    // ... 其他保持不变 ...
    ui "github.com/gizak/termui/v3"       // <-- 删除
    "github.com/gizak/termui/v3/widgets"   // <-- 删除
    // ... 其他保持不变 ...
)
```

**需删除的死代码 -- `ShowByUrl` (lines 52-54):**
```go
// 删除整个函数
func ShowByUrl(uri string, timeout time.Duration) error {
    return ShowByUrlWithSize(uri, timeout, 100, 50)
}
```

**需删除的死代码 -- `ShowByUrlWithSize` (lines 57-93):**
```go
// 删除整个函数，它使用了 termui 的 widgets.Image
func ShowByUrlWithSize(uri string, timeout time.Duration, width, height int) error {
    // ... 全部删除 ...
}
```

**ANSI 常量 (lines 95-103) -- 保持不变:**
```go
const (
    ansiReset = "\x1b[0m"
    ansiBlack = "\x1b[40m  "
    ansiWhite = "\x1b[47m  "
)
```

**`imageToString` 函数 (lines 310-365) -- 参数化核心修改:**
```go
// 当前签名（line 310）：
func imageToString(img image.Image, maxRows int) string {
    // 内部硬编码（line 317-318）：
    const quietZoneModules = 4
    scale := calcQRCodeScale(width, height, 80, maxRows, quietZoneModules)

// 修改后签名：
func imageToString(img image.Image, maxRows int, targetWidth int, quietZoneModules int) string {
    // 修改内部调用（原 line 318）：
    scale := calcQRCodeScale(width, height, targetWidth, maxRows, quietZoneModules)
```

**`detectQRMaxRows` 函数 (lines 373-392) -- 复用模式但需新增宽度检测函数:**
```go
// 已有终端高度检测模式（lines 373-392），可复用 term.GetSize 模式新增宽度检测：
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
    // ...
}
```

**`calcQRCodeScale` 函数 (lines 400-425) -- 需修改 targetWidth 语义:**
```go
// 当前实现（lines 400-425）：
func calcQRCodeScale(width, height, targetWidth, maxRows, quietZoneModules int) int {
    if targetWidth <= 0 {
        targetWidth = 80
    }
    scaleByWidth := width / targetWidth  // <-- 需修改
    // ...

// 修改后 -- targetWidth 现在表示终端列数，需除以 2 转换为模块数：
func calcQRCodeScale(width, height, targetWidth, maxRows, quietZoneModules int) int {
    if targetWidth <= 0 {
        targetWidth = 80
    }
    // 每模块 2 个字符（ansiBlack = "\x1b[40m  "），所以目标模块数 = targetWidth / 2
    targetModules := targetWidth / 2
    if targetModules < 1 {
        targetModules = 1
    }
    scaleByWidth := width / targetModules
    // ... 高度约束逻辑不变 ...
}
```

**`generateQRCodeString` 函数 (lines 427-435) -- 需同步更新 imageToString 调用:**
```go
// 当前实现（lines 427-435）：
func generateQRCodeString(text string) (string, error) {
    qrCode, err := qr.Encode(text, qr.M, qr.Auto)
    if err != nil {
        return "", err
    }
    return imageToString(qrCode, 0), nil  // <-- 需更新为新签名
}

// 修改后 -- 添加默认参数：
func generateQRCodeString(text string) (string, error) {
    qrCode, err := qr.Encode(text, qr.M, qr.Auto)
    if err != nil {
        return "", err
    }
    return imageToString(qrCode, 0, 80, 4), nil  // 保持默认行为兼容
}
```

**新增函数 -- `ShowQRCodeFromText` (D-07, D-08):**
```go
// 参考 ShowQRCodeWithCallback 的 channel 通信模式（lines 241-280）：
func ShowQRCodeWithCallback(imageURL string, timeout time.Duration, successChan <-chan bool, cancelChan chan<- bool, timeoutChan chan<- bool) error {
    qrStr, err := downloadAndConvertQRCode(imageURL)
    // ...
    m := qrModel{
        qrCode:    qrStr,
        remaining: int(timeout / time.Second),
        totalTime: int(timeout / time.Second),
    }
    p := tea.NewProgram(m)
    if successChan != nil {
        go func() {
            <-successChan
            p.Send(loginSuccessMsg{})
        }()
    }
    finalModel, err := p.Run()
    // ... 处理 finalModel 的 interrupted/timeout 状态 ...
}

// 新增函数 -- 复用上面的 Bubble Tea 交互模式：
func ShowQRCodeFromText(text string, timeout time.Duration, width int,
    successChan <-chan bool, cancelChan chan<- bool, timeoutChan chan<- bool) error {

    // 1. 计算实际显示宽度（新增 resolveTargetWidth 函数）
    targetWidth := resolveTargetWidth(width)

    // 2. 本地生成 QR 码字符串（复用 generateQRCodeString 的 qr.Encode 逻辑）
    qrStr, err := generateQRCodeStringWithConfig(text, targetWidth, 2) // 静区 2 模块 (D-03)
    if err != nil {
        return err
    }

    // 3. 启动 Bubble Tea 交互式展示（与 ShowQRCodeWithCallback 完全相同的模式）
    m := qrModel{
        qrCode:    qrStr,
        remaining: int(timeout / time.Second),
        totalTime: int(timeout / time.Second),
    }
    p := tea.NewProgram(m)
    if successChan != nil {
        go func() {
            <-successChan
            p.Send(loginSuccessMsg{})
        }()
    }
    finalModel, err := p.Run()
    if err != nil {
        return err
    }
    if fm, ok := finalModel.(qrModel); ok {
        if fm.interrupted {
            if cancelChan != nil {
                cancelChan <- true
            }
        } else if fm.timeout {
            if timeoutChan != nil {
                timeoutChan <- true
            }
        }
    }
    return nil
}
```

**新增函数 -- `resolveTargetWidth` (D-02, D-04, D-05):**
```go
// 参考 detectQRMaxRows 的终端检测模式（lines 373-392）：
func resolveTargetWidth(userWidth int) int {
    if userWidth > 0 {
        return clampWidth(userWidth)
    }
    // D-02: 默认宽度 = 终端高度的一半
    _, termH, err := term.GetSize(int(os.Stdout.Fd()))
    if err != nil || termH <= 0 {
        return 40 // 安全默认值
    }
    defaultWidth := termH / 2
    return clampWidth(defaultWidth)
}

// D-04/D-05: 最小宽度 30 列，静默提升
func clampWidth(w int) int {
    if w < 30 {
        return 30
    }
    return w
}
```

**新增函数 -- `generateQRCodeStringWithConfig`:**
```go
// 从 generateQRCodeString (lines 427-435) 扩展，支持宽度和静区参数：
func generateQRCodeStringWithConfig(text string, targetWidth int, quietZoneModules int) (string, error) {
    qrCode, err := qr.Encode(text, qr.M, qr.Auto)
    if err != nil {
        return "", err
    }
    maxRows := detectQRMaxRows()
    return imageToString(qrCode, maxRows, targetWidth, quietZoneModules), nil
}
```

**需删除的死代码 -- `downloadAndConvertQRCode` (lines 283-296):**
```go
// 当 ShowQRCodeWithCallback 改为调用本地生成后，此函数变为死代码，应删除
func downloadAndConvertQRCode(imageURL string) (string, error) {
    // ... 全部删除 ...
}
```

**需修改 -- `ShowQRCodeWithCallback` (lines 241-280) 内部实现:**
```go
// 当前（line 242）：调用 HTTP 下载
qrStr, err := downloadAndConvertQRCode(imageURL)

// 修改后：改为调用本地生成（保持函数签名不变，D-07 兼容）
qrStr, err := generateQRCodeString(imageURL)
```

---

### `internal/qrcode/qrcode_test.go` (test, request-response)

**Analog:** self -- `/Users/wxnacy/Projects/bdpan-cli/internal/qrcode/qrcode_test.go`

**现有测试结构 (lines 1-41):**
```go
package qrcode

import (
    "image"
    "image/color"
    "strings"
    "testing"
)

func TestImageToStringContainsANSIBlocks(t *testing.T) {
    img := image.NewRGBA(image.Rect(0, 0, 2, 2))
    img.Set(0, 0, color.Black)
    img.Set(1, 0, color.White)
    img.Set(0, 1, color.White)
    img.Set(1, 1, color.Black)

    out := imageToString(img, 10)  // <-- 需更新为新签名：imageToString(img, 10, 80, 4)
    // ...
}

func TestCalcQRCodeScaleHeightLimit(t *testing.T) {
    scale := calcQRCodeScale(200, 200, 80, 20, 4)  // <-- targetWidth 语义变更后需调整期望值
    // ...
}
```

**需新增的测试（参考现有测试的 assertion 模式）:**

1. `TestShowQRCodeFromText` -- 验证本地生成 QR 码字符串非空
2. `TestResolveTargetWidth` -- 验证 userWidth>0 返回 clampWidth(userWidth)，userWidth=0 返回终端高度一半
3. `TestClampWidth` -- 验证 w<30 返回 30，w>=30 返回 w
4. `TestGenerateQRCodeStringWithConfig` -- 验证不同 targetWidth 和 quietZoneModules 的输出

**需更新的现有测试:**
- `TestImageToStringContainsANSIBlocks`: `imageToString(img, 10)` -> `imageToString(img, 10, 80, 4)`
- `TestCalcQRCodeScaleHeightLimit`: `calcQRCodeScale(200, 200, 80, 20, 4)` -> 调整期望值（因 targetWidth 语义从模块数变为列数）

---

### `cmd/login.go` (config, request-response)

**Analog:** `/Users/wxnacy/Projects/bdpan-cli/cmd/download.go`

**下载命令的 Flag 定义模式 (download.go lines 14, 38-44) -- 直接绑定到结构体字段:**
```go
var downloadReq = dto.NewDownloadReq()

func init() {
    downloadCmd.Flags().StringVarP(&downloadReq.OutputDir, "output-dir", "d", "~/Downloads", "保存目录。默认为当前目录")
    downloadCmd.Flags().StringVarP(&downloadReq.OutputPath, "output-path", "o", "", "保存地址。覆盖已存在文件，优先级比 --output-dir 高")
    downloadCmd.Flags().BoolVar(&downloadReq.IsSync, "sync", false, "是否同步进行")
    downloadCmd.Flags().BoolVarP(&downloadReq.IsRecursion, "recursion", "r", false, "是否递归下载")
    rootCmd.AddCommand(downloadCmd)
}
```

**备份命令的 Flag 定义模式 (backup.go lines 9, 27-29):**
```go
var backupReq = dto.NewBackupReq()

func init() {
    backupCmd.Flags().StringVarP(&backupReq.Local, "local", "l", "", "本地文件夹")
    rootCmd.AddCommand(backupCmd)
}
```

**当前 login.go (lines 1-25) -- 无 Flag 定义:**
```go
package cmd

import (
    "github.com/spf13/cobra"
    "github.com/wxnacy/bdpan-cli/internal/dto"
    "github.com/wxnacy/bdpan-cli/internal/handler"
)

var loginCmd = &cobra.Command{
    Use:   "login",
    Short: "登录网盘",
    Long:  ``,
    Run: func(cmd *cobra.Command, args []string) {
        req := dto.NewLoginReq()
        req.GlobalReq = *GetGlobalReq()
        err := handler.GetAuthHandler().CmdLogin(req)
        handleCmdErr(err)
    },
}

func init() {
    rootCmd.AddCommand(loginCmd)
}
```

**修改后 login.go -- 添加 --width 参数（使用 IntVarP 直接绑定，与 download.go 模式一致）:**
```go
// 需新增包级变量（参考 download.go line 14: var downloadReq = dto.NewDownloadReq()）
var loginReq = dto.NewLoginReq()

var loginCmd = &cobra.Command{
    Use:   "login",
    Short: "登录网盘",
    Long:  ``,
    // Run 函数中使用 loginReq 替代局部变量
    Run: func(cmd *cobra.Command, args []string) {
        loginReq.GlobalReq = *GetGlobalReq()
        err := handler.GetAuthHandler().CmdLogin(loginReq)
        handleCmdErr(err)
    },
}

// init 中使用 IntVarP 直接绑定到 loginReq.Width（与 download.go 的 StringVarP 模式一致）
func init() {
    loginCmd.Flags().IntVarP(&loginReq.Width, "width", "w", 0, "二维码显示宽度（列数），0 表示自动检测")
    rootCmd.AddCommand(loginCmd)
}
```

---

### `internal/dto/login.go` (model, CRUD)

**Analog:** `/Users/wxnacy/Projects/bdpan-cli/internal/dto/file.go` -- `DownloadReq`

**DownloadReq 字段定义模式 (file.go lines 12-18):**
```go
type DownloadReq struct {
    GlobalReq
    OutputDir   string
    OutputPath  string
    IsSync      bool
    IsRecursion bool
}
```

**当前 LoginReq (login.go lines 1-9):**
```go
func NewLoginReq() *LoginReq {
    return &LoginReq{}
}

type LoginReq struct {
    GlobalReq
}
```

**修改后 LoginReq -- 添加 Width 字段:**
```go
func NewLoginReq() *LoginReq {
    return &LoginReq{}
}

type LoginReq struct {
    GlobalReq
    Width int  // 二维码显示宽度（列数），0 表示自动检测
}
```

---

### `internal/handler/auth.go` (controller, event-driven)

**Analog:** self -- `/Users/wxnacy/Projects/bdpan-cli/internal/handler/auth.go`

**调用点 -- `pollDeviceTokenWithQRCode` (lines 359-414):**

当前调用（line 391）：
```go
go func() {
    if err := qrcode.ShowQRCodeWithCallback(deviceCode.QrcodeURL, qrDisplayTime, successChan, cancelChan, timeoutChan); err != nil {
        uiErrChan <- err
    }
}()
```

修改后 -- 切换到 `ShowQRCodeFromText`，传递 width 参数：
```go
go func() {
    if err := qrcode.ShowQRCodeFromText(deviceCode.QrcodeURL, qrDisplayTime, width, successChan, cancelChan, timeoutChan); err != nil {
        uiErrChan <- err
    }
}()
```

**参数传递链 -- 需在 `loginByCredential` 和 `pollDeviceTokenWithQRCode` 中传递 width:**

当前 `loginByCredential` (line 275) 签名：
```go
func (h *AuthHandler) loginByCredential() error {
```

修改后 -- 需传递 width：
```go
func (h *AuthHandler) loginByCredential(width int) error {
    // ...
    return h.pollDeviceTokenWithQRCode(appKey, secretKey, deviceCode, width)
}
```

当前 `pollDeviceTokenWithQRCode` (line 359) 签名：
```go
func (h *AuthHandler) pollDeviceTokenWithQRCode(appKey, secretKey string, deviceCode *bdpan.GetDeviceCodeRes) error {
```

修改后：
```go
func (h *AuthHandler) pollDeviceTokenWithQRCode(appKey, secretKey string, deviceCode *bdpan.GetDeviceCodeRes, width int) error {
```

当前 `CmdLogin` (line 246) 调用：
```go
err := h.loginByCredential()
```

修改后：
```go
err := h.loginByCredential(req.Width)
```

---

### `go.mod` / `go.sum` (config)

**操作:** 删除死代码后执行 `go mod tidy`，自动移除 `github.com/gizak/termui/v3 v3.1.0` (go.mod line 13)。

**验证:** `go mod tidy` 后检查 `go.sum` 不再包含 `gizak/termui` 条目。

---

## Shared Patterns

### Terminal Size Detection
**Source:** `internal/qrcode/qrcode.go` lines 373-392 (`detectQRMaxRows`)
**Apply to:** `resolveTargetWidth` 新函数
```go
// 复用 term.GetSize 模式：
h := 0
if _, termH, err := term.GetSize(int(os.Stdout.Fd())); err == nil {
    h = termH
}
```

### Cobra Flag Definition (VarP 直接绑定模式)
**Source:** `cmd/download.go` lines 14, 38-44
**Apply to:** `cmd/login.go` 的 `--width` 参数
```go
// 包级变量 + IntVarP 直接绑定到结构体字段（与 StringVarP/BoolVarP 模式一致）：
var loginReq = dto.NewLoginReq()
loginCmd.Flags().IntVarP(&loginReq.Width, "width", "w", 0, "二维码显示宽度（列数），0 表示自动检测")
```

### DTO Field Addition
**Source:** `internal/dto/file.go` lines 12-18 (`DownloadReq`)
**Apply to:** `internal/dto/login.go` 的 `LoginReq`
```go
// 嵌入 GlobalReq + 自定义字段：
type LoginReq struct {
    GlobalReq
    Width int
}
```

### Bubble Tea QR Model Interaction
**Source:** `internal/qrcode/qrcode.go` lines 241-280 (`ShowQRCodeWithCallback`)
**Apply to:** `ShowQRCodeFromText` 新函数
```go
// 完全复用 channel 通信 + tea.Program 启动 + finalModel 状态检查模式
m := qrModel{...}
p := tea.NewProgram(m)
go func() { <-successChan; p.Send(loginSuccessMsg{}) }()
finalModel, err := p.Run()
// ... 处理 interrupted/timeout ...
```

## No Analog Found

Files with no close match in the codebase (planner should use RESEARCH.md patterns instead):

| File | Role | Data Flow | Reason |
|---|---|---|---|
| -- | -- | -- | 所有文件均有对应 analog |

## Metadata

**Analog search scope:** `cmd/`, `internal/qrcode/`, `internal/dto/`, `internal/handler/`, `go.mod`
**Files scanned:** 10
**Pattern extraction date:** 2026-06-08
