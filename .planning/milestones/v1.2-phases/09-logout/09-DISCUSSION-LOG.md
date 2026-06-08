# Phase 9: Logout 命令 - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-06-08
**Phase:** 9-Logout 命令
**Areas discussed:** 清理范围, 确认交互, 错误处理, 保留凭证选项

---

## 清理范围

### Q1: 登出时需要清理哪些数据？

| Option | Description | Selected |
|--------|-------------|----------|
| 仅清 token | 仅删除 access.json，保留 credential.json 和数据库记录（最简单，但换账号后可能看到旧数据） | ✓ |
| 清 token + 数据库 | 删除 access.json + 清理数据库 Pan/User 记录，保留 credential.json（推荐：避免换账号后数据混淆） | |
| 全部清除 | 删除 access.json + 清理数据库 + 删除 credential.json（完全清除，但需要重新输入 AppID/AppKey） | |

**User's choice:** 仅清 token
**Notes:** 用户选择最简单的方案，仅删除 access.json

### Q2: access.json 不存在时如何处理？

| Option | Description | Selected |
|--------|-------------|----------|
| 显示警告并退出 | 显示警告"未登录状态"并正常退出（推荐：容错友好） | ✓ |
| 显示错误并退出 | 显示错误"未登录，请先执行 bdpan login"并退出 | |
| 静默退出 | 静默退出，不显示任何信息 | |

**User's choice:** 显示警告并退出
**Notes:** 容错友好，不报错

### Q3: 登出后是否需要显示成功消息？

| Option | Description | Selected |
|--------|-------------|----------|
| 显示成功消息 | 显示"已成功登出"消息（推荐：明确反馈） | ✓ |
| 静默退出 | 静默退出，不显示任何信息 | |

**User's choice:** 显示成功消息
**Notes:** 需要明确反馈

### Q4: 登出后是否需要重置 AuthHandler 单例状态？

| Option | Description | Selected |
|--------|-------------|----------|
| 重置单例 | 重置 authHandler = nil，确保交互式终端状态一致（推荐：防止状态残留） | ✓ |
| 不重置 | 不重置，依赖下次登录时重新初始化 | |

**User's choice:** 重置单例
**Notes:** 防止交互式终端状态残留

---

## 确认交互

### Q1: 登出时是否需要显示确认提示？

| Option | Description | Selected |
|--------|-------------|----------|
| 显示确认提示 | 显示"确定要登出吗？(y/N)"提示，用户输入 y/yes 确认（推荐：防止误操作） | ✓ |
| 直接执行 | 直接执行登出，不显示确认提示 | |

**User's choice:** 显示确认提示
**Notes:** 防止误操作

### Q2: 是否支持 --yes 参数跳过确认提示？

| Option | Description | Selected |
|--------|-------------|----------|
| 支持 --yes | 支持 --yes/-y 参数，跳过确认直接执行（推荐：方便脚本调用） | ✓ |
| 不支持 | 不支持，必须手动确认 | |

**User's choice:** 支持 --yes
**Notes:** 方便脚本调用

### Q3: 确认提示的格式是什么？

| Option | Description | Selected |
|--------|-------------|----------|
| 标准 y/N | 标准格式："确定要登出吗？(y/N)"，默认 N（推荐：安全优先） | ✓ |
| 自定义 [y/N] | 自定义格式："确定要登出吗？[y/N]" | |

**User's choice:** 标准 y/N
**Notes:** 安全优先，默认 N

### Q4: 用户输入 n/N 或直接回车时如何处理？

| Option | Description | Selected |
|--------|-------------|----------|
| 显示取消消息 | 显示"已取消登出"并退出（推荐：明确反馈） | ✓ |
| 静默退出 | 静默退出，不显示任何信息 | |

**User's choice:** 显示取消消息
**Notes:** 需要明确反馈

---

## 错误处理

### Q1: access.json 删除失败时如何处理？

| Option | Description | Selected |
|--------|-------------|----------|
| 显示错误并退出 | 显示错误消息"删除 access.json 失败: {error}"并退出（推荐：明确错误原因） | ✓ |
| 记录日志并继续 | 记录错误到日志，继续执行其他清理操作 | |
| 重试一次 | 重试一次，如果仍然失败则显示错误并退出 | |

**User's choice:** 显示错误并退出
**Notes:** 需要明确错误原因

### Q2: 数据库清理失败时如何处理？

| Option | Description | Selected |
|--------|-------------|----------|
| 显示警告并继续 | 显示警告"数据库清理失败: {error}"但继续执行（推荐：token 已删除，登出基本完成） | ✓ |
| 显示错误并退出 | 显示错误并退出，不删除 access.json | |
| 记录日志并继续 | 记录错误到日志，静默继续 | |

**User's choice:** 显示警告并继续
**Notes:** token 已删除，登出基本完成

### Q3: 是否需要记录登出操作到日志？

| Option | Description | Selected |
|--------|-------------|----------|
| 记录到日志 | 记录 INFO 级别日志"用户执行登出操作"（推荐：便于审计） | ✓ |
| 不记录 | 不记录，静默执行 | |

**User's choice:** 记录到日志
**Notes:** 便于审计

### Q4: 登出过程中出现多个错误时如何处理？

| Option | Description | Selected |
|--------|-------------|----------|
| 显示所有错误 | 显示所有错误消息，最后退出（推荐：完整错误信息） | ✓ |
| 显示第一个错误 | 显示第一个错误后立即退出 | |
| 显示最后一个错误 | 只显示最后一个错误 | |

**User's choice:** 显示所有错误
**Notes:** 需要完整错误信息

---

## 保留凭证选项

### Q1: 是否需要 --keep-credential 参数支持保留凭证的登出？

| Option | Description | Selected |
|--------|-------------|----------|
| 支持 | 支持 --keep-credential 参数，登出时保留 credential.json（推荐：方便多账号切换） | ✓ |
| 总是保留 | 不支持，登出时总是保留 credential.json | |
| 总是删除 | 不支持，登出时总是删除 credential.json | |

**User's choice:** 支持
**Notes:** 方便多账号切换

### Q2: --keep-credential 参数的默认行为是什么？

| Option | Description | Selected |
|--------|-------------|----------|
| 默认保留 | 默认保留 credential.json，--keep-credential 参数无效（推荐：最安全） | ✓ |
| 默认删除 | 默认删除 credential.json，--keep-credential 参数保留 | |

**User's choice:** 默认保留
**Notes:** 最安全

### Q3: 登出后是否需要提示用户重新登录？

| Option | Description | Selected |
|--------|-------------|----------|
| 提示重新登录 | 显示"已成功登出，请执行 bdpan login 重新登录"（推荐：明确下一步操作） | ✓ |
| 仅显示成功 | 仅显示"已成功登出"，不提示下一步 | |

**User's choice:** 提示重新登录
**Notes:** 明确下一步操作

### Q4: 登出命令的帮助文本应该如何描述？

| Option | Description | Selected |
|--------|-------------|----------|
| 简洁描述 | "登出当前账号，清除本地登录状态"（推荐：简洁明了） | ✓ |
| 详细描述 | "登出当前账号，清除本地登录状态。使用 --keep-credential 保留应用凭证" | |

**User's choice:** 简洁描述
**Notes:** 简洁明了

---

## 后续更新

用户在讨论后明确指出：
- 默认保留 credential.json，所以 --keep-credential 参数没有用了，应该去掉
- 多账号管理作为未来功能，当前版本不实现

**最终决策：**
- 移除 --keep-credential 参数
- 默认保留 credential.json
- 多账号管理 defer 到未来版本

---

## Claude's Discretion

无（所有决策已由用户明确指定）

## Deferred Ideas

- **多账号管理** — 用户明确表示以后再规划，当前版本仅支持单账号
- **数据库清理** — 当前版本不清理数据库记录，避免影响同步任务配置
