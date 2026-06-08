# Phase 7: chroma v2 统一 - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-06-08
**Phase:** 7-chroma v2 统一
**Areas discussed:** API 适配策略, 验证策略, 依赖清理

---

## API 适配策略

| Option | Description | Selected |
|--------|-------------|----------|
| 直接替换导入路径 | 仅修改 import 路径，编译报错时再逐个修复 API 差异 | |
| 先调研 v2 API 差异 | 先研究 v1→v2 的 API 变化，制定完整适配清单后再动手 | ✓ |
| 你来决定 | 根据实际情况灵活处理 | |

**User's choice:** 先调研 v2 API 差异
**Notes:** 用户希望在动手之前先了解 v1→v2 的 API 变化，确保迁移过程可控

---

## 验证策略

| Option | Description | Selected |
|--------|-------------|----------|
| 编译 + 手动测试 | 确保编译通过，手动预览一个代码文件验证高亮正常 | |
| 编译 + 自动化测试 | 编写单元测试验证 highlight() 函数输出 | ✓ |
| 你来决定 | 根据实际情况灵活处理 | |

**User's choice:** 编译 + 自动化测试
**Notes:** 需要编写单元测试验证 highlight() 函数，确保语法高亮功能正常

---

## 依赖清理

| Option | Description | Selected |
|--------|-------------|----------|
| go mod tidy + 检查 go.mod | 运行 go mod tidy 后检查 go.mod 中不再包含 chroma v1 | ✓ |
| 额外验证 go.sum | 同时检查 go.sum 中 v1 相关条目是否清除 | |
| 你来决定 | 根据实际情况灵活处理 | |

**User's choice:** go mod tidy + 检查 go.mod (Recommended)
**Notes:** 标准清理流程，确保 v1 依赖彻底移除

---

## Claude's Discretion

- 如果 v2 API 变化很小（仅 import 路径），可直接替换无需额外调研
- 测试文件放在 `internal/terminal/fileContent_test.go`

## Deferred Ideas

None — discussion stayed within phase scope
