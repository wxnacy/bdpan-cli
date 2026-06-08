# Kitty 图形协议研究 — 终端内显示真实二维码图片

**Research Date:** 2026-06-08
**Domain:** 终端图形协议 (Kitty Graphics Protocol / iTerm2 / Sixel)
**Confidence:** HIGH

## Summary

当前二维码渲染方案（ANSI 背景色块 → Unicode 半块字符）虽然密度提升了 4 倍，但终端字符的物理尺寸限制导致二维码仍然过小，手机难以扫描。Kitty 图形协议允许在终端内直接渲染像素级图片（PNG/JPEG），二维码将以真实图片尺寸显示，扫描率将大幅提升。

**核心发现：** 用户当前使用的终端是 **Ghostty**（`TERM=xterm-ghostty`, `TERM_PROGRAM=ghostty`），原生支持 Kitty 图形协议。这意味着可以直接使用 Kitty 协议显示二维码图片，无需降级到字符渲染。

**推荐方案：** 优先使用 Kitty 协议显示 PNG 图片，不支持时降级到现有的半块字符方案。

---

## 1. Kitty 图形协议规范

### 1.1 基本原理

Kitty 图形协议使用 APC（Application Program Command）转义序列在终端内嵌入图片数据。终端接收后以像素级精度渲染图片，而非字符。

### 1.2 转义序列格式

```
\x1b_G<控制参数>;<base64数据>\x1b\\
```

- `\x1b_G` — APC 起始标记（ESC + `_` + `G`）
- `<控制参数>` — 逗号分隔的 key=value 对
- `;` — 控制参数与数据的分隔符
- `<base64数据>` — base64 编码的图片数据
- `\x1b\\` — APC 结束标记（ESC + `\`）

### 1.3 关键控制参数

| 参数 | 含义 | 值 |
|------|------|-----|
| `a` | Action | `T` = 传输并显示, `t` = 仅传输, `d` = 删除 |
| `f` | Format | `100` = PNG, `32` = RGBA, `24` = RGB |
| `t` | Transmission type | `d` = 直接内联数据, `f` = 文件路径, `t` = 临时文件 |
| `m` | More data | `0` = 最后一块, `1` = 还有更多数据（分块传输） |
| `s` | Width (pixels) | 图片宽度 |
| `v` | Height (pixels) | 图片高度 |
| `i` | Image ID | 图片标识符（用于删除/复用） |
| `p` | Placement ID | 放置标识符 |
| `c` | Columns | 显示宽度（终端列数） |
| `r` | Rows | 显示高度（终端行数） |
| `z` | Z-index | 层级（负数=文字下方） |
| `q` | Quiet | `1` = 静默模式（不发送响应） |
| `o` | Compression | `z` = zlib 压缩 |

### 1.4 最简显示 PNG 代码

```go
// 步骤 1: 将 PNG 数据 base64 编码
encoded := base64.StdEncoding.EncodeToString(pngData)

// 步骤 2: 发送转义序列
// a=T: 传输并显示
// f=100: PNG 格式
// t=d: 直接内联数据
// s=宽度,v=高度: 图片像素尺寸
// q=1: 静默模式
fmt.Printf("\x1b_Ga=T,f=100,t=d,s=%d,v=%d,q=1;%s\x1b\\", width, height, encoded)
```

### 1.5 分块传输（大图片）

由于终端对单次传输有大小限制，大图片需要分块传输：

```go
// 第一块: m=1 表示还有更多数据
fmt.Printf("\x1b_Ga=T,f=100,t=d,s=%d,v=%d,m=1,q=1;%s\x1b\\", w, h, chunk1)

// 中间块: m=1
fmt.Printf("\x1b_Gm=1;%s\x1b\\", chunkN)

// 最后一块: m=0 表示传输结束
fmt.Printf("\x1b_Gm=0;%s\x1b\\", lastChunk)
```

每块的 base64 数据建议不超过 4096 字符。

### 1.6 清理图片

```go
// 删除所有图片放置（保留数据）
fmt.Print("\x1b_Ga=d\x1b\\")

// 删除特定图片并释放内存
fmt.Printf("\x1b_Ga=d,i=%d\x1b\\", imageID)

// 删除所有图片并释放内存
fmt.Print("\x1b_Ga=D\x1b\\")
```

### 1.7 控制显示尺寸

```go
// 显示为 20 列 x 15 行的终端区域
fmt.Printf("\x1b_Ga=T,f=100,t=d,c=20,r=15,q=1;%s\x1b\\", encoded)
```

---

## 2. Go 库对比

### 2.1 推荐库：`dolmen-go/kittyimg`

| 属性 | 值 |
|------|-----|
| 仓库 | [github.com/dolmen-go/kittyimg](https://github.com/dolmen-go/kittyimg) |
| Stars | 39 |
| 状态 | **Production ready** |
| 许可证 | Apache 2.0 |
| 依赖 | 仅 Go 标准库 |
| 维护 | 活跃 (2021-2026) |

**API：**

```go
import "github.com/dolmen-go/kittyimg"

// 方式 1: 从 image.Image 显示（最适合我们，因为 boombuler/barcode 返回 image.Image）
err := kittyimg.Fprintln(os.Stdout, qrCodeImage)

// 方式 2: 从 PNG 文件/io.Reader 转码显示
err := kittyimg.Transcode(os.Stdout, pngReader)

// 方式 3: 可复用编码器（多次显示时更高效）
var enc kittyimg.Encoder
err := enc.Encode(os.Stdout, img1)
err = enc.Encode(os.Stdout, img2)
```

**优点：**
- API 极简，3 个函数即可完成所有操作
- 自动处理分块传输（4096 字符块）
- 自动处理 zlib 压缩（`o=z`）
- 对 PNG 格式直接传输原始字节（`f=100`），不重新编码
- 对非 PNG 格式自动转换为 RGBA（`f=32`）
- 零外部依赖

**内部实现亮点：**
- `payloadWriter` — 处理 base64 编码和 4096 字符分块
- `zlibPayloadWriter` — 在 payload 上层添加 zlib 压缩
- 对 PNG 输入直接透传原始文件数据，避免重新编码开销

### 2.2 多协议库：`BourgeoisBear/rasterm`

| 属性 | 值 |
|------|-----|
| 仓库 | [github.com/BourgeoisBear/rasterm](https://github.com/BourgeoisBear/rasterm) |
| Stars | 111 |
| 许可证 | — |
| 依赖 | `golang.org/x/term` |

**支持的协议：** Kitty / iTerm2 / Sixel

**API：**

```go
import "github.com/BourgeoisBear/rasterm"

// Kitty 协议显示
opts := rasterm.KittyImgOpts{DstCols: 40, DstRows: 40}
err := rasterm.KittyWriteImage(os.Stdout, img, opts)

// iTerm2 协议显示
err := rasterm.ItermWriteImage(os.Stdout, img)

// 终端能力检测
isKitty := rasterm.IsKittyCapable()
isIterm := rasterm.IsItermCapable()
```

**优点：**
- 多协议支持（Kitty + iTerm2 + Sixel）
- 终端检测逻辑完善（基于环境变量）
- 有详细的终端响应特征表

**缺点：**
- API 比 kittyimg 复杂
- 依赖 `golang.org/x/term`（项目已有此依赖）

### 2.3 全功能绑定：`SerenaFontaine/kgp`

| 属性 | 值 |
|------|-----|
| 仓库 | [github.com/SerenaFontaine/kgp](https://github.com/SerenaFontaine/kgp) |
| Stars | 0 |
| 许可证 | — |
| 依赖 | 仅 Go 标准库 |

**API（流式构建器）：**

```go
import "github.com/SerenaFontaine/kgp"

// 传输并显示
cmd := kgp.NewTransmitDisplay().
    Format(kgp.FormatPNG).
    TransmitDirect(pngData).
    Build()
fmt.Print(cmd.Encode())

// 从 image.Image
cmd, _ := kgp.TransmitImage(img)
fmt.Print(cmd.Encode())
```

**优点：**
- 完整协议覆盖（动画、Z-index、裁剪、缩放）
- 类型安全的流式 API
- 零依赖

**缺点：**
- Stars 为 0，社区验证不足
- API 较重，对简单场景过度设计

### 2.4 库推荐总结

| 场景 | 推荐库 | 理由 |
|------|--------|------|
| 仅显示 QR 码 | `dolmen-go/kittyimg` | API 最简，production-ready，零依赖 |
| 需要多终端支持 | `BourgeoisBear/rasterm` | Kitty + iTerm2 + Sixel 三协议 |
| 需要高级功能 | `SerenaFontaine/kgp` | 完整协议覆盖 |

**本项目推荐：`dolmen-go/kittyimg`** — 我们只需要在 Kitty 兼容终端显示一张 PNG 图片，kittyimg 的 3 个函数完全够用。

---

## 3. 终端图片协议对比

### 3.1 协议特性对比

| 特性 | Kitty Graphics | iTerm2 Inline | Sixel |
|------|---------------|---------------|-------|
| 色彩深度 | 真彩色 (24/32bit) | 真彩色 | 256 色 |
| Alpha 透明 | 支持 | 不支持 | 不支持 |
| 格式 | PNG/RGB/RGBA | PNG/JPEG/GIF | Sixel |
| 压缩 | zlib | 无 | 无 |
| 分块传输 | 支持 | 不需要 | 不需要 |
| 位置控制 | 精确（像素/单元格） | 有限 | 无 |
| Z-index 层级 | 支持 | 不支持 | 不支持 |
| 动画 | 支持 | GIF | 不支持 |

### 3.2 终端支持矩阵

| 终端 | macOS | Kitty | iTerm2 | Sixel |
|------|:-----:|:-----:|:------:|:-----:|
| **Ghostty** | Y | **Y** | — | — |
| **Kitty** | Y | **Y** | — | — |
| **iTerm2** | Y | — | **Y** | Y |
| **WezTerm** | Y | **Y** | **Y** | **Y** |
| **Rio** | Y | — | **Y** | Y |
| **macOS Terminal** | Y | — | — | — |
| **Alacritty** | Y | — | — | — |
| **Hyper** | Y | — | — | — |

### 3.3 macOS 用户终端分布

- **Ghostty** — 支持 Kitty 协议（用户当前终端）
- **Kitty** — 原生支持
- **iTerm2** — 支持 iTerm2 协议（macOS 最流行终端之一）
- **WezTerm** — 同时支持 Kitty 和 iTerm2
- **macOS Terminal.app** — 不支持任何图片协议
- **Alacritty** — 不支持任何图片协议

---

## 4. 终端检测方案

### 4.1 环境变量检测

```go
// detectTerminalProtocol 检测当前终端支持的图片协议
func detectTerminalProtocol() string {
    // 1. Kitty 协议检测
    if os.Getenv("KITTY_WINDOW_ID") != "" {
        return "kitty"
    }
    if strings.Contains(os.Getenv("TERM"), "ghostty") {
        return "kitty"  // Ghostty 支持 Kitty 协议
    }
    if os.Getenv("TERM_PROGRAM") == "ghostty" {
        return "kitty"
    }
    if os.Getenv("TERM_PROGRAM") == "wezterm" {
        return "kitty"  // WezTerm 支持 Kitty 协议
    }

    // 2. iTerm2 协议检测
    if os.Getenv("LC_TERMINAL") == "iTerm2" {
        return "iterm2"
    }
    if os.Getenv("TERM_PROGRAM") == "iTerm.app" {
        return "iterm2"
    }
    if os.Getenv("TERM_PROGRAM") == "wezterm" {
        return "iterm2"  // WezTerm 也支持 iTerm2
    }
    if os.Getenv("TERM_PROGRAM") == "rio" {
        return "iterm2"
    }

    // 3. 不支持
    return ""
}
```

### 4.2 关键环境变量

| 变量 | Kitty | Ghostty | iTerm2 | WezTerm |
|------|-------|---------|--------|---------|
| `TERM` | `xterm-kitty` | `xterm-ghostty` | — | — |
| `TERM_PROGRAM` | — | `ghostty` | `iTerm.app` | `wezterm` |
| `KITTY_WINDOW_ID` | 有值 | — | — | — |
| `LC_TERMINAL` | — | — | `iTerm2` | — |

### 4.3 CSI 查询（高级检测）

发送 `\x1b[0c` 查询终端设备属性，解析响应判断终端类型：

```
Kitty:   \x1b[?62;c
Ghostty: \x1b[?62;22c
iTerm2:  \x1b[?62;4c
WezTerm: \x1b[?65;4;6;18;22c
```

此方法更可靠但实现复杂，需要 raw mode 读取响应。**建议优先使用环境变量检测，CSI 查询作为增强。**

---

## 5. 最小可行实现

### 5.1 核心代码

```go
package qrcode

import (
    "bytes"
    "encoding/base64"
    "fmt"
    "image"
    "image/png"
    "os"
    "strings"

    "github.com/boombuler/barcode"
    "github.com/boombuler/barcode/qr"
)

// kittyImageProtocol 定义终端图片协议类型
type imageProtocol int

const (
    protocolNone    imageProtocol = iota
    protocolKitty                // Kitty Graphics Protocol
    protocolIterm2               // iTerm2 Inline Images
)

// detectImageProtocol 检测当前终端支持的图片协议
func detectImageProtocol() imageProtocol {
    // Kitty 协议
    if os.Getenv("KITTY_WINDOW_ID") != "" {
        return protocolKitty
    }
    term := os.Getenv("TERM")
    termProg := os.Getenv("TERM_PROGRAM")
    if strings.Contains(term, "ghostty") || termProg == "ghostty" {
        return protocolKitty
    }
    if termProg == "wezterm" {
        return protocolKitty
    }

    // iTerm2 协议
    if os.Getenv("LC_TERMINAL") == "iTerm2" {
        return protocolIterm2
    }
    if termProg == "iTerm.app" {
        return protocolIterm2
    }
    if termProg == "rio" {
        return protocolIterm2
    }

    return protocolNone
}

// generateQRCodeImage 从文本生成 QR 码图片
func generateQRCodeImage(text string, size int) (image.Image, error) {
    qrCode, err := qr.Encode(text, qr.M, qr.Auto)
    if err != nil {
        return nil, err
    }
    if size > 0 {
        qrCode, err = barcode.Scale(qrCode, size, size)
        if err != nil {
            return nil, err
        }
    }
    return qrCode, nil
}

// imageToKittySequence 将图片转换为 Kitty 协议转义序列
func imageToKittySequence(img image.Image) (string, error) {
    var buf bytes.Buffer
    if err := png.Encode(&buf, img); err != nil {
        return "", err
    }

    bounds := img.Bounds()
    w := bounds.Dx()
    h := bounds.Dy()

    encoded := base64.StdEncoding.EncodeToString(buf.Bytes())
    return fmt.Sprintf("\x1b_Ga=T,f=100,t=d,s=%d,v=%d,q=1;%s\x1b\\", w, h, encoded), nil
}

// imageToIterm2Sequence 将图片转换为 iTerm2 协议转义序列
func imageToIterm2Sequence(img image.Image) (string, error) {
    var buf bytes.Buffer
    if err := png.Encode(&buf, img); err != nil {
        return "", err
    }

    encoded := base64.StdEncoding.EncodeToString(buf.Bytes())
    return fmt.Sprintf("\x1b]1337;File=inline=1;size=%d:%s\a", buf.Len(), encoded), nil
}
```

### 5.2 集成到现有 ShowQRCodeFromText

```go
func ShowQRCodeFromText(text string, timeout time.Duration, width int,
    successChan <-chan bool, cancelChan chan<- bool, timeoutChan chan<- bool) error {

    // 1. 计算实际显示宽度
    targetWidth := resolveTargetWidth(width)

    // 2. 检测终端图片协议
    protocol := detectImageProtocol()

    var qrStr string
    var err error

    if protocol == protocolKitty || protocol == protocolIterm2 {
        // 使用图片协议显示
        imgSize := targetWidth * 8  // 假设每列 8 像素
        img, err := generateQRCodeImage(text, imgSize)
        if err != nil {
            return err
        }
        if protocol == protocolKitty {
            qrStr, err = imageToKittySequence(img)
        } else {
            qrStr, err = imageToIterm2Sequence(img)
        }
    } else {
        // 降级到字符渲染
        qrStr, err = generateQRCodeStringWithConfig(text, targetWidth, 2)
    }

    if err != nil {
        return err
    }

    // 3. 启动 Bubble Tea 交互式展示（复用 qrModel）
    m := qrModel{
        qrCode:    qrStr,
        remaining: int(timeout / time.Second),
        totalTime: int(timeout / time.Second),
    }
    // ... 与现有逻辑相同
}
```

### 5.3 使用 kittyimg 库的简化版本

```go
import (
    "github.com/dolmen-go/kittyimg"
    "github.com/boombuler/barcode/qr"
)

func showQRCodeWithKitty(text string, size int) error {
    // 1. 生成 QR 码
    qrCode, err := qr.Encode(text, qr.M, qr.Auto)
    if err != nil {
        return err
    }
    qrCode, _ = barcode.Scale(qrCode, size, size)

    // 2. 使用 kittyimg 直接显示（自动处理分块、压缩等）
    return kittyimg.Fprintln(os.Stdout, qrCode)
}
```

---

  6. Bubble Tea 集成问题

### 6.1 关键挑战

Bubble Tea 接管了终端的 raw mode 和屏幕渲染。直接向 stdout 写入 Kitty 转义序列可能与 Bubble Tea 的渲染循环冲突。

### 6.2 解决方案

**方案 A：在 Bubble Tea 外部显示图片**

在启动 Bubble Tea 程序之前，先显示 Kitty 图片，然后启动 Bubble Tea 仅处理倒计时和交互。

```go
func ShowQRCodeFromText(text string, timeout time.Duration, width int, ...) error {
    protocol := detectImageProtocol()

    // 在 Bubble Tea 之前显示图片
    if protocol == protocolKitty {
        img, _ := generateQRCodeImage(text, width*8)
        kittyimg.Fprintln(os.Stdout, img)
        fmt.Println()  // 空行分隔
    }

    // 然后启动 Bubble Tea 只处理倒计时
    m := countdownModel{remaining: int(timeout / time.Second)}
    p := tea.NewProgram(m)
    // ...
}
```

**方案 B：在 View() 中输出转义序列**

将图片转义序列作为字符串传递给 qrModel，在 View() 中输出。这需要测试是否与 Bubble Tea 渲染兼容。

```go
type qrModel struct {
    qrCode    string  // 可以是字符渲染或 Kitty 转义序列
    imageMode bool    // 是否使用图片模式
    // ...
}

func (m qrModel) View() string {
    // ...
    if m.imageMode {
        // 图片模式：输出转义序列 + 提示文字
        return lipgloss.JoinVertical(lipgloss.Center,
            titleStyle.Render("BDPan 登录"),
            m.qrCode,  // Kitty 转义序列
            hintStyle.Render(fmt.Sprintf("...")),
        )
    }
    // 字符模式：现有逻辑
    // ...
}
```

**方案 C：使用 Alternate Screen Buffer**

利用 Kitty 协议的 `z` 参数将图片放在文字下方，或使用 `\x1b[?1049h` 进入 alternate screen。

### 6.3 推荐方案

**方案 A** 最安全——在 Bubble Tea 之外处理图片显示，避免与 TUI 框架冲突。倒计时交互仍由 Bubble Tea 处理。

---

## 7. Fallback 策略

### 7.1 降级链

```
Kitty Graphics Protocol (最高质量)
    ↓ 不支持
iTerm2 Inline Images (高质量)
    ↓ 不支持
Unicode 半块字符 (现有方案，兼容所有终端)
```

### 7.2 实现

```go
func renderQRCode(text string, targetWidth int) (string, bool, error) {
    // bool 表示是否为图片模式（需要特殊处理清理）

    protocol := detectImageProtocol()

    switch protocol {
    case protocolKitty:
        img, err := generateQRCodeImage(text, targetWidth*8)
        if err != nil {
            return "", false, err
        }
        seq, err := imageToKittySequence(img)
        return seq, true, err

    case protocolIterm2:
        img, err := generateQRCodeImage(text, targetWidth*8)
        if err != nil {
            return "", false, err
        }
        seq, err := imageToIterm2Sequence(img)
        return seq, true, err

    default:
        // 字符渲染降级
        str, err := generateQRCodeStringWithConfig(text, targetWidth, 2)
        return str, false, err
    }
}
```

---

## 8. 安全与清理

### 8.1 图片数据生命周期

Kitty 协议中，传输的图片数据会保留在终端内存中，直到：
- 程序退出（终端自动清理）
- 显式发送删除命令

### 8.2 退出时清理

在 Bubble Tea 退出前发送清理命令：

```go
// 删除所有图片并释放内存
fmt.Print("\x1b_Ga=D\x1b\\")
```

### 8.3 多次调用

如果 `ShowQRCodeFromText` 可能被多次调用，应使用 Image ID 管理：

```go
const qrImageID = 42

// 显示
fmt.Printf("\x1b_Ga=T,f=100,t=d,i=%d,q=1;%s\x1b\\", qrImageID, encoded)

// 删除
fmt.Printf("\x1b_Ga=d,i=%d\x1b\\", qrImageID)
```

---

## 9. 依赖评估

### 9.1 不使用第三方库的实现

对于简单场景（只显示 PNG），可以不引入任何第三方库，直接实现约 80 行代码：

```go
func writeKittyImage(w io.Writer, img image.Image) error {
    var buf bytes.Buffer
    if err := png.Encode(&buf, img); err != nil {
        return err
    }

    bounds := img.Bounds()
    encoded := base64.StdEncoding.EncodeToString(buf.Bytes())

    // 分块发送（每块 4096 字符）
    const chunkSize = 4096
    first := true
    for len(encoded) > 0 {
        end := chunkSize
        if end > len(encoded) {
            end = len(encoded)
        }
        chunk := encoded[:end]
        encoded = encoded[end:]

        if first {
            fmt.Fprintf(w, "\x1b_Ga=T,f=100,t=d,s=%d,v=%d,m=1,q=1;%s\x1b\\",
                bounds.Dx(), bounds.Dy(), chunk)
            first = false
        } else if len(encoded) == 0 {
            fmt.Fprintf(w, "\x1b_Gm=0;%s\x1b\\", chunk)
        } else {
            fmt.Fprintf(w, "\x1b_Gm=1;%s\x1b\\", chunk)
        }
    }
    return nil
}
```

### 9.2 使用 kittyimg 库

```go
go get github.com/dolmen-go/kittyimg@latest
```

优点：自动处理分块、压缩、格式检测。代码量减少到 1 行调用。

### 9.3 推荐

**使用 `dolmen-go/kittyimg`**：
- 生产就绪，维护活跃
- 零外部依赖
- API 极简
- 自动处理所有边缘情况

---

## 10. 与 Phase 10 计划的关系

当前 Phase 10 计划（10-01-PLAN.md, 10-02-PLAN.md）专注于字符渲染优化。Kitty 协议支持可以作为 **Phase 10 的扩展**或 **新 Phase** 实现：

| 选项 | 范围 | 工作量 |
|------|------|--------|
| A: 纯 Phase 10 扩展 | 在现有 `ShowQRCodeFromText` 中加入协议检测和图片渲染 | 中 |
| B: Phase 10 后新 Phase | 先完成字符渲染优化，再单独做图片协议支持 | 小 |
| C: 独立功能 | 作为可选的 `--image` 参数，不影响现有流程 | 最小 |

**推荐选项 A**：在 `ShowQRCodeFromText` 入口处检测协议，支持则用图片渲染，不支持则降级到字符渲染。改动集中在 `internal/qrcode/qrcode.go`，不需要新文件。

---

## Sources

### Primary (HIGH confidence)

- [Kitty Graphics Protocol 官方规范](https://sw.kovidgoyal.net/kitty/graphics-protocol/) — 协议完整规范
- [dolmen-go/kittyimg 源码](https://github.com/dolmen-go/kittyimg) — `print.go`, `payload.go` 完整实现
- [BourgeoisBear/rasterm 源码](https://github.com/BourgeoisBear/rasterm) — `kitty.go`, `iterm_wez.go`, `term_misc.go`
- [SerenaFontaine/kgp 源码](https://github.com/SerenaFontaine/kgp) — 完整协议绑定

### Secondary (MEDIUM confidence)

- [iTerm2 Inline Images 文档](https://iterm2.com/documentation-images.html) — iTerm2 协议规范
- rasterm README 中的终端特性矩阵和环境变量检测表

### Tertiary (LOW confidence)

- WebSearch 结果中的库推荐（已通过 GitHub API 验证存在性和 Stars）

---

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | Ghostty 支持 Kitty Graphics Protocol | Section 1, 3 | 如果不支持则需要降级到 iTerm2 或字符渲染 |
| A2 | `dolmen-go/kittyimg` 的 Fprintln 可以在 Bubble Tea 外部正常工作 | Section 6 | 可能需要改为手动构建转义序列 |
| A3 | 每列约 8 像素的 QR 码尺寸足够手机扫描 | Section 5 | 需要实测验证，可能需要调整 |
| A4 | base64 编码的 QR 码 PNG 数据通常 < 4096 字符（单块传输） | Section 5 | QR 码图片很小，大概率不需要分块 |

---

## Metadata

**Confidence breakdown:**
- Kitty 协议规范: HIGH — 基于官方文档和 3 个独立 Go 实现交叉验证
- Go 库评估: HIGH — 直接阅读源码，API 和实现均确认
- 终端检测: HIGH — 基于 rasterm 的终端响应特征表和用户实际环境验证
- Bubble Tea 集成: MEDIUM — 方案 A 理论可行，需实测验证

**Research date:** 2026-06-08
**Valid until:** 2026-07-08（30 天，协议和库版本稳定）
