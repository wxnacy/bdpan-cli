# bdpan-cli

## What This Is

百度网盘命令行客户端，支持文件管理、上传下载、同步备份等核心功能。面向需要高效管理百度网盘文件的技术用户，提供终端下的完整网盘操作体验。

## Core Value

**稳定可靠的百度网盘 CLI 工具** — 所有核心功能（登录、文件操作、上传下载）必须稳定可用，用户体验优先于功能扩展。

## Current Milestone: v1.3 TBD

**Goal:** TBD — 待规划

## Current State

**v1.2 命令增强** — 已于 2026-06-09 发布

- logout 命令完整实现（确认提示、access.json 删除、AuthHandler 重置、数据库清理）
- 二维码 Kitty Graphics Protocol 终端图片渲染，手机扫码可识别
- 三级降级链：Kitty → iTerm2 → 半块字符
- --width 参数 + 终端自动检测
- termui 死代码清理

**v1.1 构建优化** — 已于 2026-06-08 发布

- SQLite 纯 Go 驱动替换（glebarez/sqlite）
- chroma v2 统一（消除 v1/v2 重复依赖）
- sponge 框架移除（用 yaml.Marshal 替代 conf.Show）

**v1.0 技术债务清理** — 已于 2026-06-08 发布

- 消除 9 处 panic，统一错误处理
- 建立日志分层规范，~70 处日志输出统一
- handler/model/taskstore 包测试覆盖（35.4%/58.4%/84.8%）
- GitHub Actions CI 自动测试
- 巨型文件拆分（file.go 1152行→4文件，bdpan.go 1604行→5文件）
- config 初始化统一为 Init() 唯一入口
- 敏感文件权限加固为 0600
- 废弃 API (io/ioutil) 已清除

**技术栈:** Go 1.24 + Cobra CLI + SQLite + Bubble Tea TUI

## Requirements

### Validated

- ✓ 消除 panic，改为 error 返回 — v1.0
- ✓ cmd 层统一错误处理 — v1.0
- ✓ 拼写错误修复 — v1.0
- ✓ 日志分层规范 — v1.0
- ✓ logger 包替代 fmt.Printf — v1.0
- ✓ --verbose 参数控制 — v1.0
- ✓ handler/model/taskstore 测试覆盖 — v1.0
- ✓ 表驱动测试模式 — v1.0
- ✓ GitHub Actions CI — v1.0
- ✓ 巨型文件拆分 — v1.0
- ✓ config 初始化统一 — v1.0
- ✓ 废弃 API 替换 — v1.0
- ✓ 敏感文件权限 0600 — v1.0
- ✓ SQLite 并发安全性评估 — v1.0
- ✓ go.mod 清理 — v1.0
- ✓ TODO 注释清理 — v1.0
- ✓ CGO 依赖评估 — v1.0
- ✓ 替换 mattn/go-sqlite3 为纯 Go SQLite 驱动 — v1.1
- ✓ 统一 chroma 为 v2 版本 — v1.1
- ✓ 移除 sponge 框架依赖 — v1.1
- ✓ logout 命令实现 — v1.2
- ✓ 二维码 Kitty 图片协议显示 — v1.2
- ✓ --width 参数 + 终端自动检测 — v1.2
- ✓ termui 死代码清理 — v1.2

### Active

- [ ] 引入依赖注入框架（wire 或类似方案）
- [ ] 接口抽象外部依赖，便于测试（部分完成于 Phase 3）
- [ ] 缓存过期策略
- [ ] 批量操作事务支持
- [ ] 更丰富的错误上下文信息

### Out of Scope

- 新 CLI 命令 — 优先保证现有功能质量
- Windows 支持 — 资源有限，专注 macOS/Linux

## Key Decisions

| 决策 | 理由 | 状态 |
|------|------|------|
| 技术债务优先 | 代码质量是长期维护基础 | ✓ Good |
| 持续改进模式 | 不设截止日期，稳步推进 | ✓ Good |
| 测试驱动重构 | 先加测试再重构，保证稳定性 | ✓ Good |
| 接口抽象+依赖注入 | handler 层外部 SDK 调用通过接口注入 | ✓ Good |
| 表驱动测试 | testify/require + t.Run，统一测试风格 | ✓ Good |
| 切换纯 Go SQLite | 消除 CGO 编译瓶颈，统一 chroma v2 | ✓ v1.1 |
| Kitty 图片协议显示二维码 | ANSI 字符渲染密度不足，终端图片协议效果最佳 | ✓ v1.2 |
| 下载百度 API QR 码图片 | 本地 qr.Encode 编码内容不对，直接下载原始图片更可靠 | ✓ v1.2 |
| logout 白名单机制 | token 过期时仍需执行 logout，绕过认证拦截 | ✓ v1.2 |

## Constraints

- **兼容性**: 保持现有 CLI 接口不变 — 用户依赖当前命令格式
- **依赖**: Go 1.24+ — 使用现代 Go 特性
- **平台**: macOS/Linux 优先 — Windows 支持有限

## Evolution

This document evolves at phase transitions and milestone boundaries.

**After each phase transition** (via `/gsd-transition`):
1. Requirements invalidated? → Move to Out of Scope with reason
2. Requirements validated? → Move to Validated with phase reference
3. New requirements emerged? → Add to Active
4. Decisions to log? → Add to Key Decisions
5. "What This Is" still accurate? → Update if drifted

**After each milestone** (via `/gsd-complete-milestone`):
1. Full review of all sections
2. Core Value check — still the right priority?
3. Audit Out of Scope — reasons still valid?
4. Update Context with current state

---
*最后更新: 2026-06-09 after v1.2 milestone*
