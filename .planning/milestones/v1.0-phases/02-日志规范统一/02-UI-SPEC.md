---
phase: 2
slug: 日志规范统一
status: draft
shadcn_initialized: false
preset: none
created: 2026-06-07
---

# Phase 2 — UI Design Contract (Terminal Output)

> 终端输出与日志格式的视觉和交互契约。由 gsd-ui-researcher 生成，gsd-ui-checker 验证。

---

## Design System

本项目为 Go CLI 工具，无前端 UI。"Design System" 指终端输出规范。

| Property | Value |
|----------|-------|
| Tool | none（纯终端输出） |
| Preset | not applicable |
| Component library | none |
| Icon library | none（使用 Unicode 符号） |
| Font | 用户终端默认等宽字体 |

---

## 终端输出分层

Phase 2 核心视觉契约：建立用户输出与调试日志的清晰分层。

### output 包输出（用户可见）

| 函数 | 符号前缀 | 前缀色 | 用途 |
|------|----------|--------|------|
| `output.Infof` | ` ` (无前缀) | 默认色 | 信息性消息（操作进度、状态说明） |
| `output.Successf` | `✓` | 绿色 | 操作成功确认 |
| `output.Errorf` | `✗` | 红色 | 操作失败提示 |
| `output.Warnf` | `⚠` | 黄色 | 可恢复警告 |

### logger 包输出（调试可见）

| 函数 | 用途 | 显示条件 |
|------|------|----------|
| `logger.Debugf` | 函数入口/出口、参数值、API 请求/响应详情 | `--verbose` 开启时 |
| `logger.Infof` | 关键业务节点、操作结果记录 | 始终（终端），始终（文件） |
| `logger.Warnf` | 可恢复错误、降级处理 | 始终（终端），始终（文件） |
| `logger.Errorf` | 不可恢复错误、异常详情 | 始终（终端），始终（文件） |

---

## 日志格式

### 终端输出格式

终端日志使用简化格式，适合人类阅读：

```
MM-DD HH:MM:SS [LEVEL] 消息内容
```

**示例：**
```
06-07 12:00:00 [INFO] 命令执行耗时: 1.2s
06-07 12:00:01 [ERRO] 命令执行失败: 网络超时
```

**规范：**
- 日期格式：`MM-DD HH:MM:SS`（不含年份，节省终端宽度）
- 级别标签：固定 4 字符，右对齐：`DEBG`、`INFO`、`WARN`、`ERRO`
- 级别与消息之间：1 个空格
- 消息内容：中文，无尾部换行符（由 logger 包自动添加）

### 日志文件格式

日志文件使用完整格式，包含调用位置：

```
YYYY-MM-DD HH:MM:SS [LEVEL] package/file.go:123 消息内容
```

**示例：**
```
2026-06-07 12:00:00 [INFO] handler/auth.go:157 用户登录成功
2026-06-07 12:00:01 [DEBG] handler/file.go:173 请求参数: path=/test
```

**规范：**
- 日期格式：`YYYY-MM-DD HH:MM:SS`（完整日期）
- 级别标签：4 字符，与终端一致
- 调用位置：`package/file.go:line` 格式，位于级别标签与消息之间
- 存储路径：`~/.local/share/bdpan/logs/`
- 轮转策略：按日期轮转，保留 7 天

---

## 用户输出格式

### output 包消息格式

output 包函数输出到终端的消息格式：

```
{符号} 消息内容
```

**示例：**
```
✓ 文件夹下载完成: /path/to/dir
✗ 下载已取消
⚠ 登录过期，请重新登录: bdpan login
开始下载文件...
```

**规范：**
- 符号与消息之间：1 个空格
- 无时间戳（output 包专注于用户操作反馈）
- 无级别标签（用户不需要看到 [INFO] 等标签）
- 换行：每条消息独占一行

### 操作进度消息

操作进行中的消息使用无符号前缀：

```
正在查找文件: /path/to/file
开始下载文件夹...
开始进行同步操作
```

---

## Spacing Scale

终端输出无像素间距概念。以下为行间距和缩进规范：

| Token | 值 | 用途 |
|-------|-----|------|
| 换行 | `\n` | 消息间分隔 |
| 空行 | `\n\n` | 段落间分隔 |
| 缩进 | 2 个空格 | 嵌套信息缩进 |

**异常：** 无

---

## Typography

终端输出使用用户终端的等宽字体配置。无额外排版规范。

| Role | 说明 |
|------|------|
| Body | 终端默认等宽字体，通常 12-14px |
| Emphasis | 使用 ANSI 粗体转义码（可选） |

---

## Color

终端颜色使用 ANSI 转义码，由 logrus 框架自动处理。

| Role | ANSI 色 | 用途 |
|------|---------|------|
| Debug | 灰色 | 调试信息（仅 --verbose） |
| Info | 默认色 | 一般信息 |
| Warn | 黄色 | 警告信息 |
| Error | 红色 | 错误信息 |
| Success | 绿色 | 操作成功（output.Successf） |

**注意：** 颜色输出依赖终端支持。在不支持颜色的终端中，应降级为纯文本。

---

## Copywriting Contract

| Element | Copy |
|---------|------|
| 操作成功 | `✓ {操作描述}完成: {目标}` |
| 操作失败 | `✗ {操作描述}失败: {原因}` |
| 操作警告 | `⚠ {警告信息}` |
| 操作进度 | `{动词}{名词}...`（如：`开始下载文件...`） |
| 登录提示 | `请先登录: bdpan login` |
| 登录过期 | `登录过期，请重新登录: bdpan login` |
| 错误详情引导 | `详情请查看日志: bdpan log` |
| 正常退出 | `GoodBye` |

**动词规范：**
- 开始操作：`开始{动词}{名词}...`
- 进行中：`正在{动词}{名词}: {目标}`
- 完成：`✓ {名词}{动词}完成: {目标}`
- 失败：`✗ {名词}{动词}失败: {原因}`

---

## Registry Safety

不适用。本项目无前端组件库依赖。

| Registry | Blocks Used | Safety Gate |
|----------|-------------|-------------|
| none | none | not applicable |

---

## --verbose 行为契约

| 模式 | 终端输出 | 日志文件 |
|------|----------|----------|
| CLI 模式（默认） | Info 及以上 | 所有级别 |
| CLI 模式 + `--verbose` | Debug 及以上 | 所有级别 |
| 交互式模式 | 无终端日志 | 所有级别 |

**规则：**
- `--verbose` 仅控制终端日志级别，不影响日志文件
- output 包输出始终显示，不受 `--verbose` 影响
- 交互式模式下日志只写文件，不输出到终端

---

## Checker Sign-Off

- [ ] Dimension 1 Copywriting: PASS
- [ ] Dimension 2 Visuals: PASS
- [ ] Dimension 3 Color: PASS
- [ ] Dimension 4 Typography: PASS
- [ ] Dimension 5 Spacing: PASS
- [ ] Dimension 6 Registry Safety: PASS

**Approval:** pending

---

## Pre-Populated From

| Source | Decisions Used |
|--------|---------------|
| CONTEXT.md | 16 个决策（D-01 至 D-16） |
| REQUIREMENTS.md | 3 个需求（LOG-01, LOG-02, LOG-03） |
| ROADMAP.md | Phase 2 目标和验收标准 |
| components.json | not applicable（无前端） |
| User input | 0（所有决策已在 CONTEXT.md 中明确） |

---

*Phase: 2-日志规范统一*
*UI-SPEC 生成: 2026-06-07*
