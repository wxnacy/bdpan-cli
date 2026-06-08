# Phase 10: 二维码显示优化 - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-06-08
**Phase:** 10-二维码显示优化
**Areas discussed:** 宽度参数与自动检测, 最小宽度限制, 本地 QR 生成方案, 遗留代码清理

---

## 宽度参数与自动检测

### Q1: --width 参数的单位

| Option | Description | Selected |
|--------|-------------|----------|
| 终端列数（推荐） | 类似 --width 60 表示二维码占终端 60 列 | ✓ |
| QR 模块数 | 指定 QR 码模块数（如 --width 33 表示 33x33 模块） | |

**User's choice:** 终端列数（推荐）

### Q2: 默认宽度计算

| Option | Description | Selected |
|--------|-------------|----------|
| 终端宽度的 2/3（推荐） | 终端 120 列时默认用 80 列 | |
| 保持 80 列固定默认 | 始终默认 80 列，兼容现有行为 | |
| 尽可能宽 | 尽可能宽但不贴边 | |

**User's choice:** 自定义 — 默认高度一半，尽量缩小白边
**Notes:** 用户指出当前二维码高度几乎和终端高度相同，有大量白边。希望默认高度约为终端一半。

### Q3: 静区大小

| Option | Description | Selected |
|--------|-------------|----------|
| 1-2 模块（推荐） | 保留 1-2 模块的静区，足够扫码识别 | ✓ |
| 无静区 | 完全去除静区 | |
| 保持 4 模块 | 保留标准 4 模块静区 | |

**User's choice:** 1-2 模块（推荐）

---

## 最小宽度限制

### Q4: 最小宽度

| Option | Description | Selected |
|--------|-------------|----------|
| 30 列（推荐） | 低于 30 列时二维码太密，手机扫码器难以识别 | ✓ |
| 20 列 | 更宽松的下限 | |
| 40 列 | 更保守的下限 | |

**User's choice:** 30 列（推荐）

---

## 本地 QR 生成方案

### Q5: 生成方式

| Option | Description | Selected |
|--------|-------------|----------|
| 纯本地生成（推荐） | 用 boombuler/barcode 从 URL 字符串本地生成，完全跳过 HTTP 下载 | ✓ |
| 本地优先 + HTTP 降级 | 保留 HTTP 下载作为 fallback | |

**User's choice:** 纯本地生成（推荐）

### Q6: 接口变更方式

| Option | Description | Selected |
|--------|-------------|----------|
| 修改现有函数签名（推荐） | ShowQRCodeWithCallback 参数从 imageURL 改为 qrText | |
| 新增函数，保留旧接口 | 新增 ShowQRCodeFromText 函数 | ✓ |

**User's choice:** 新增函数，保留旧接口

---

## 遗留代码清理

### Q7: 清理方式

| Option | Description | Selected |
|--------|-------------|----------|
| 删除死代码 + 移除 termui（推荐） | 删除 ShowByUrl/ShowByUrlWithSize，移除 termui 依赖 | ✓ |
| 标记 deprecated | 保留函数但标记 deprecated | |
| 保持现状 | 不动这些代码 | |

**User's choice:** 删除死代码 + 移除 termui（推荐）

---

## Claude's Discretion

无 — 所有决策已由用户明确指定

## Deferred Ideas

无 — 讨论完全在阶段范围内
