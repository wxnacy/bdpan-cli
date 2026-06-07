# Phase 2: 日志规范统一 - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-06-07
**Phase:** 2-日志规范统一
**Areas discussed:** 日志级别边界, 用户输出函数, --verbose 行为, 日志格式规范

---

## 日志级别边界

| Option | Description | Selected |
|--------|-------------|----------|
| 四级规范 (Debug/Info/Warn/Error) | Debug: 详细流程日志；Info: 关键步骤记录；Warn: 潜在问题；Error: 错误详情 | ✓ |
| 三级规范 (Debug/Info/Error) | Debug: 详细流程日志；Info: 关键步骤记录；Error: 错误详情（当前 logger 包已支持这三级） | |
| 自定义规范 | 你来定义各级别的使用场景 | |

**User's choice:** 四级规范 (Debug/Info/Warn/Error)
**Notes:** 用户选择四级规范，包含 Warn 级别

| Option | Description | Selected |
|--------|-------------|----------|
| 按场景划分 | Debug: 函数入口/出口、参数值、API 请求/响应详情；Info: 用户操作结果、关键业务节点；Warn: 可恢复错误、降级处理；Error: 不可恢复错误、异常详情 | ✓ |
| 按严重程度划分 | Debug: 开发调试信息；Info: 正常业务流程；Warn: 告警信息；Error: 错误信息 | |
| 自定义场景 | 你来定义各级别的使用场景 | |

**User's choice:** 按场景划分
**Notes:** 用户选择按场景划分，各级别有明确的使用场景

| Option | Description | Selected |
|--------|-------------|----------|
| 扩展现有 logger 包 | 在现有 logger 包中添加 Warnf 函数，保持一致性 | ✓ |
| 创建新的日志工具 | 创建新的日志工具函数，统一管理级别 | |
| 你来决定 | 你来决定实现方式 | |

**User's choice:** 扩展现有 logger 包
**Notes:** 用户选择扩展现有 logger 包，保持一致性

| Option | Description | Selected |
|--------|-------------|----------|
| 全部替换为 logger | 所有 fmt.Printf/Println 统一替换为 logger 函数，用户输出也通过 logger 控制 | |
| 分离用户输出和日志 | 用户输出保留 fmt.Println，调试日志使用 logger 函数 | ✓ |
| 你来决定 | 你来决定替换策略 | |

**User's choice:** 分离用户输出和日志
**Notes:** 用户选择分离用户输出和日志，用户输出使用 output 包，调试日志使用 logger 函数

---

## 用户输出函数

| Option | Description | Selected |
|--------|-------------|----------|
| 创建 output 包 | 创建 output.Infof/Errorf 等函数，统一用户输出格式 | ✓ |
| 直接使用 fmt | 继续使用 fmt.Println，不创建专门的输出函数 | |
| 你来决定 | 你来决定实现方式 | |

**User's choice:** 创建 output 包
**Notes:** 用户选择创建独立的 output 包

| Option | Description | Selected |
|--------|-------------|----------|
| 四级输出函数 | Infof: 普通信息；Successf: 成功信息；Errorf: 错误信息；Warnf: 警告信息 | ✓ |
| 三级输出函数 | Infof: 普通信息；Successf: 成功信息；Errorf: 错误信息 | |
| 自定义输出函数 | 你来定义输出函数 | |

**User's choice:** 四级输出函数
**Notes:** 用户选择四级输出函数，包含 Successf

| Option | Description | Selected |
|--------|-------------|----------|
| 无前缀 | 不添加前缀，直接输出用户友好的信息 | |
| 符号前缀 | 添加前缀如 ✓、✗、⚠ 等符号 | ✓ |
| 文字前缀 | 添加文字前缀如 [INFO]、[ERROR] 等 | |
| 你来决定 | 你来决定格式 | |

**User's choice:** 符号前缀
**Notes:** 用户选择符号前缀，使用 ✓、✗、⚠ 等符号

| Option | Description | Selected |
|--------|-------------|----------|
| 同时输出到终端和日志 | output 包内部调用 logger 函数，同时输出到终端和日志文件 | ✓ |
| 分离输出和日志 | output 包只输出到终端，日志通过 logger 函数单独记录 | |
| 你来决定 | 你来决定实现方式 | |

**User's choice:** 同时输出到终端和日志
**Notes:** 用户选择同时输出到终端和日志文件

---

## --verbose 行为

| Option | Description | Selected |
|--------|-------------|----------|
| Debug 级别控制 | --verbose 开启时显示 Debug 级别日志，关闭时只显示 Info 及以上 | ✓ |
| Debug+Info 级别控制 | --verbose 开启时显示 Debug 和 Info 级别日志，关闭时只显示 Warn 及以上 | |
| 你来决定 | 你来决定 --verbose 的行为 | |

**User's choice:** Debug 级别控制
**Notes:** 用户选择 Debug 级别控制

| Option | Description | Selected |
|--------|-------------|----------|
| 默认 Info 级别 | 默认只显示 Info 及以上级别日志 | ✓ |
| 默认 Warn 级别 | 默认只显示 Warn 及以上级别日志 | |
| 默认 Error 级别 | 默认只显示 Error 级别日志 | |
| 你来决定 | 你来决定默认级别 | |

**User's choice:** 默认 Info 级别
**Notes:** 用户选择默认 Info 级别

| Option | Description | Selected |
|--------|-------------|----------|
| 同时输出到终端和文件 | 日志同时输出到终端和日志文件，通过 --verbose 控制终端显示级别 | |
| 只输出到文件 | 日志只输出到日志文件，终端只显示用户输出 | |
| 你来决定 | 你来决定输出目的地 | |

**User's choice:** 根据模式决定
**Notes:** 用户明确要求根据模式决定：
- CLI 模式 + --verbose: 同时输出到终端和文件
- 交互式模式: 只输出到文件

| Option | Description | Selected |
|--------|-------------|----------|
| 文件记录所有级别 | 日志文件始终记录所有级别日志，不受 --verbose 影响 | ✓ |
| 文件也受 --verbose 控制 | 日志文件也受 --verbose 控制，只记录指定级别及以上 | |
| 你来决定 | 你来决定文件记录策略 | |

**User's choice:** 文件记录所有级别
**Notes:** 用户选择文件记录所有级别，不受 --verbose 影响

---

## 日志格式规范

| Option | Description | Selected |
|--------|-------------|----------|
| 标准格式 | 时间戳 + 级别 + 消息，如 2026-06-07 12:00:00 [INFO] 用户登录成功 | |
| 带调用位置格式 | 时间戳 + 级别 + 调用位置 + 消息，如 2026-06-07 12:00:00 [INFO] handler/auth.go:100 用户登录成功 | |
| 自定义格式 | 你来定义日志格式 | |

**User's choice:** 根据场景决定
**Notes:** 用户明确要求：
- 日志文件使用带调用位置格式
- 终端输出使用简化格式：06-07 12:00:00 [INFO] 用户消息

| Option | Description | Selected |
|--------|-------------|----------|
| 固定文件名 | 日志文件固定为 bdpan.log，不轮转 | |
| 按日期轮转 | 日志文件按日期轮转，如 bdpan-2026-06-07.log | ✓ |
| 按大小轮转 | 日志文件按大小轮转，超过 10MB 自动轮转 | |
| 你来决定 | 你来决定轮转策略 | |

**User's choice:** 按日期轮转
**Notes:** 用户选择按日期轮转

| Option | Description | Selected |
|--------|-------------|----------|
| 数据目录下 | 日志文件存储在 ~/.local/share/bdpan/logs/ 目录 | ✓ |
| 配置目录下 | 日志文件存储在配置文件目录（~/.config/bdpan-cli/logs/） | |
| 你来决定 | 你来决定日志文件路径 | |

**User's choice:** 数据目录下
**Notes:** 用户选择数据目录下，路径为 ~/.local/share/bdpan/logs/

| Option | Description | Selected |
|--------|-------------|----------|
| 保留 7 天 | 保留最近 7 天的日志文件 | ✓ |
| 保留 30 天 | 保留最近 30 天的日志文件 | |
| 不自动清理 | 不自动清理，由用户手动清理 | |
| 你来决定 | 你来决定保留策略 | |

**User's choice:** 保留 7 天
**Notes:** 用户选择保留 7 天，自动清理旧日志

---

## Claude's Discretion

无 — 所有决策均由用户明确选择。

## Deferred Ideas

None — discussion stayed within phase scope
