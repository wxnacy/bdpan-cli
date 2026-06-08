# Feature Research

**Domain:** 百度网盘 CLI 工具 — 登录体验优化与账户管理
**Researched:** 2026-06-08
**Confidence:** HIGH

## Feature Landscape

### Table Stakes (Users Expect These)

功能缺失会让产品感觉不完整。

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| 二维码清晰可扫 | 用户必须能一次扫码成功，否则体验极差 | LOW | 当前实现已使用 ANSI 背景色块+静区，主要优化空间在尺寸自适应 |
| 登录状态持久化 | 用户不希望每次使用都重新登录 | LOW | 已实现 access.json 存储 token，含过期时间判断 |
| 登出功能 | 用户需要切换账号或清除凭证 | LOW | 标准 CLI 工具必备，当前缺失 |

### Differentiators (Competitive Advantage)

功能能提升产品竞争力，与 Core Value 对齐。

| Feature | Value Proposition | Complexity | Notes |
|---------|-------------------|------------|-------|
| 终端二维码自适应缩放 | 在不同终端尺寸下都能清晰显示，无需用户手动调整 | MEDIUM | 已有 detectQRMaxRows 和 calcQRCodeScale 实现，可进一步优化参数 |
| 二维码大小可配置 | 高级用户可通过参数微调二维码大小，适应特殊终端 | LOW | 新增 `--qr-size` 参数，传递给 ShowQRCodeWithCallback |
| 登出时可选保留凭证 | 用户可能只想清除 token 但保留 AppKey 等配置 | LOW | `--keep-credential` 参数 |

### Anti-Features (Commonly Requested, Often Problematic)

看起来好但实际会带来问题的功能。

| Feature | Why Requested | Why Problematic | Alternative |
|---------|---------------|-----------------|-------------|
| 二维码装饰边框 | 视觉美观 | 边框可能干扰扫码器定位，增加误识别概率 | 已移除，使用静区代替 |
| 过大的二维码 | 认为越大越容易扫 | 超出终端宽度会换行，导致二维码变形无法识别 | 自适应缩放 + 合理默认值 |
| 自动刷新 token | 避免用户重新登录 | 需要后台进程或 cron，增加复杂度 | 保持当前过期提示 + 重新登录流程 |

## Feature Dependencies

```
logout 命令
    └──requires──> config.Access 清除逻辑
    └──requires──> config.Credential 可选清除逻辑

二维码优化
    └──requires──> 现有 qrcode 包（已实现）
    └──enhances──> login 命令用户体验
```

### Dependency Notes

- **logout 命令 requires config.Access 清除逻辑:** 需要在 config 包中新增 ClearAccess() 函数，删除 access.json 文件或清空内容
- **logout 命令 requires config.Credential 可选清除逻辑:** 可选功能，需要新增 ClearCredential() 函数
- **二维码优化 enhances login 命令:** 优化后的二维码显示会直接提升登录体验，无需修改 login 命令本身

## MVP Definition

### Launch With (v1.2)

最小可用版本 — 验证核心价值所需。

- [ ] logout 命令 — 基础登出功能，清除 access.json，用户可重新登录
- [ ] 二维码尺寸参数 — 支持 `--qr-width` 和 `--qr-height` 参数微调显示大小

### Add After Validation (v1.x)

核心验证通过后添加。

- [ ] logout --keep-credential — 保留凭证只清除 token
- [ ] 二维码自动检测最佳尺寸 — 根据终端 DPI 和字体大小自动计算

### Future Consideration (v2+)

延迟到产品成熟后再考虑。

- [ ] 多账号管理 — 支持保存和切换多个账号配置
- [ ] 二维码主题适配 — 自动检测终端背景色，切换黑白/白黑模式

## Feature Prioritization Matrix

| Feature | User Value | Implementation Cost | Priority |
|---------|------------|---------------------|----------|
| logout 命令（基础） | HIGH | LOW | P1 |
| 二维码尺寸参数 | MEDIUM | LOW | P1 |
| logout --keep-credential | MEDIUM | LOW | P2 |
| 二维码自动检测最佳尺寸 | LOW | MEDIUM | P3 |

**Priority key:**
- P1: Must have for launch
- P2: Should have, add when possible
- P3: Nice to have, future consideration

## Competitor Feature Analysis

| Feature | gh (GitHub CLI) | aws-cli | Our Approach |
|---------|-----------------|---------|--------------|
| 二维码登录 | 浏览器自动打开 | 不适用（命令行凭证） | 终端内显示二维码，无需浏览器 |
| 登出功能 | `gh auth logout` | `aws logout` | `bdpan logout`，清除本地 token |
| 登录状态查看 | `gh auth status` | `aws sts get-caller-identity` | `bdpan login` 显示当前用户信息 |

## 实现细节分析

### logout 命令

**当前状态：** 未实现

**实现路径：**

1. 新增 `cmd/logout.go` — Cobra 命令定义
2. 新增 `config.ClearAccess()` — 清除 access.json
3. 可选：`config.ClearCredential()` — 清除 credential.json

**关键代码位置：**
- `internal/config/access.go` — Access 结构体和 SaveAccess/GetAccess
- `internal/config/credential.go` — Credential 结构体和 SaveCredential/GetCredential
- `cmd/root.go` — 根命令注册

**实现复杂度：** LOW

**依赖：**
- 无外部依赖
- 复用现有 config 包

### 二维码显示优化

**当前状态：** 已实现基础版本，使用 ANSI 背景色块渲染，支持终端高度自适应

**现有实现分析：**
- `internal/qrcode/qrcode.go` — 核心渲染逻辑
- `downloadAndConvertQRCode()` — 下载图片并转换
- `imageToString()` — 图片转 ANSI 字符串
- `calcQRCodeScale()` — 计算缩放比例
- `detectQRMaxRows()` — 检测终端可用行数

**优化空间：**

1. **参数化显示尺寸** — 新增 `--qr-width` 和 `--qr-height` 参数
   - 当前硬编码 `targetWidth = 80`，`maxRows` 从终端检测
   - 可通过 Cobra 参数传递，覆盖默认值

2. **优化缩放算法** — 当前取宽高约束的较大值，可能导致二维码过小
   - 可改为取较小值，在宽度和高度之间找平衡

3. **终端宽度检测** — 当前只检测高度，宽度硬编码为 80
   - 可使用 `term.GetSize()` 同时获取宽度

**关键代码位置：**
- `internal/qrcode/qrcode.go:310-365` — imageToString 函数
- `internal/qrcode/qrcode.go:400-425` — calcQRCodeScale 函数
- `internal/qrcode/qrcode.go:373-392` — detectQRMaxRows 函数
- `cmd/login.go` — 调用入口

**实现复杂度：** LOW-MEDIUM

**依赖：**
- `golang.org/x/term` — 终端尺寸检测（已引入）
- `github.com/charmbracelet/bubbletea` — TUI 框架（已引入）

## Sources

- 项目源码分析：`internal/qrcode/qrcode.go`、`internal/handler/auth.go`、`internal/config/`
- Go CLI 最佳实践：Cobra 命令设计模式
- QR code terminal rendering: ANSI escape sequences, block characters

---
*Feature research for: bdpan-cli v1.2 命令增强*
*Researched: 2026-06-08*
