# Phase 10: 二维码显示优化 - Context

**Gathered:** 2026-06-08
**Status:** Ready for planning

<domain>
## Phase Boundary

优化 login 命令的二维码渲染，使其清晰可扫描、尺寸可配置、适配不同终端环境。具体包括：
- 添加 `--width` 参数控制二维码显示宽度（终端列数）
- 自动检测终端尺寸，动态调整二维码大小（替代硬编码 80 列）
- 使用 boombuler/barcode 本地生成二维码，跳过 HTTP 下载环节
- 设置最小宽度限制，确保二维码可扫描
- 清理遗留死代码和 termui 依赖

</domain>

<decisions>
## Implementation Decisions

### 宽度参数与自动检测
- **D-01:** `--width` 参数单位为终端列数（如 `--width 60` 表示 60 列）
- **D-02:** 默认宽度 = 终端高度的一半对应的列数（不再撑满终端），缩小白边
- **D-03:** 静区（quiet zone）从 4 模块缩减为 1-2 模块，减少空间浪费

### 最小宽度限制
- **D-04:** 最小宽度为 30 列，低于此值自动提升到 30 列
- **D-05:** 低于最小宽度时静默提升（不警告用户），因为这是自动检测场景

### 本地 QR 生成
- **D-06:** 纯本地生成，使用 boombuler/barcode 从 URL 字符串直接生成 QR 码，完全跳过 HTTP 下载
- **D-07:** 新增 `ShowQRCodeFromText` 函数，保留旧 `ShowQRCodeWithCallback` 接口兼容
- **D-08:** `ShowQRCodeFromText` 接受文本内容（URL 字符串）和 timeout，内部本地生成 ANSI 字符渲染

### 遗留代码清理
- **D-09:** 删除 `ShowByUrl` 和 `ShowByUrlWithSize` 死代码（无调用方）
- **D-10:** 移除 `termui` 依赖（`github.com/gizak/termui/v3`），仅被死代码使用

### Claude's Discretion
- 无（所有决策已由用户明确指定）

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### 需求文档
- `.planning/REQUIREMENTS.md` — LOGIN-01 ~ LOGIN-04 需求定义
- `.planning/ROADMAP.md` — Phase 10 成功标准

### 现有实现
- `internal/qrcode/qrcode.go` — 当前二维码渲染实现（ANSI 字符 + Bubble Tea 交互）
- `internal/handler/auth.go` — 登录流程，调用 `qrcode.ShowQRCodeWithCallback`
- `cmd/login.go` — login 命令定义

### 项目架构
- `.planning/codebase/ARCHITECTURE.md` — 系统架构、组件职责、数据流
- `.planning/codebase/STACK.md` — 技术栈、关键依赖

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `internal/qrcode/qrcode.go` 的 `imageToString()` — ANSI 字符渲染核心逻辑，可复用
- `internal/qrcode/qrcode.go` 的 `calcQRCodeScale()` — scale 计算逻辑，需修改参数化
- `internal/qrcode/qrcode.go` 的 `detectQRMaxRows()` — 终端高度检测，可复用
- `internal/qrcode/qrcode.go` 的 `qrModel` — Bubble Tea 交互式 Model，可复用
- `boombuler/barcode` 已在 go.mod 中 — 可直接用于本地 QR 生成

### Established Patterns
- Bubble Tea Model-Update-View 架构 — 二维码交互式展示遵循此模式
- Handler 编排层模式 — cmd 层仅负责参数解析，handler 层调用 qrcode 包
- Cobra 命令参数定义 — `--width` 参数按现有模式添加

### Integration Points
- `cmd/login.go` — 添加 `--width` 参数定义
- `internal/handler/auth.go:391` — `pollDeviceTokenWithQRCode` 调用点，需切换到新函数
- `internal/qrcode/qrcode.go` — 主要修改文件，新增函数 + 修改默认行为

</code_context>

<specifics>
## Specific Ideas

- 用户明确要求：默认二维码高度约为终端高度的一半，不再撑满整个终端
- 用户要求尽量缩小白边（quiet zone），从 4 模块缩减到 1-2 模块
- 本地生成完全替代 HTTP 下载，不保留降级方案

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope

</deferred>

---

*Phase: 10-二维码显示优化*
*Context gathered: 2026-06-08*
