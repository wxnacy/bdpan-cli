# Phase 9: Logout 命令 - Context

**Gathered:** 2026-06-08
**Status:** Ready for planning

<domain>
## Phase Boundary

用户可以安全登出，清除本地认证状态，支持完整账户生命周期管理。具体包括：
- 执行 `bdpan logout` 命令删除 access.json
- 显示确认提示防止误操作
- 重置 AuthHandler 单例状态
- 记录登出操作到日志
- 显示成功消息并提示重新登录

</domain>

<decisions>
## Implementation Decisions

### 清理范围
- **D-01:** 仅删除 access.json，保留 credential.json 和数据库业务记录（File/Task/Quick 等）。认证数据（Pan/User 记录）按 AUTH-05 清理，避免换账号后数据混淆。D-01 的"数据库记录"特指业务数据，不包含认证/配额数据。
- **D-02:** access.json 不存在时显示警告并退出（不报错）
- **D-03:** 登出后显示成功消息
- **D-04:** 重置 AuthHandler 单例状态（authHandler = nil）

### 确认交互
- **D-05:** 显示确认提示"确定要登出吗？(y/N)"
- **D-06:** 支持 --yes/-y 参数跳过确认
- **D-07:** 用户取消时显示"已取消登出"并退出

### 错误处理
- **D-08:** access.json 删除失败时显示错误并退出
- **D-09:** 数据库清理失败时显示警告但继续执行
- **D-10:** 记录登出操作到日志（INFO 级别）
- **D-11:** 显示所有错误消息（不只显示第一个或最后一个）

### 帮助文本
- **D-12:** 帮助文本："登出当前账号，清除本地登录状态"

### Claude's Discretion
- 无（所有决策已由用户明确指定）

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### 项目架构
- `.planning/codebase/ARCHITECTURE.md` — 系统架构、组件职责、数据流
- `.planning/codebase/STACK.md` — 技术栈、关键依赖、配置路径
- `.planning/codebase/INTEGRATIONS.md` — 外部集成、认证流程、数据存储

### 认证相关
- `internal/config/access.go` — Access 结构体、token 管理、路径配置
- `internal/handler/auth.go` — AuthHandler 单例、登录流程
- `cmd/root.go` — 白名单机制（第 72-76 行）

### 命令模式参考
- `cmd/clean.go` — 简单命令模式参考
- `cmd/delete.go` — 带确认提示的命令模式参考

### 研究文档
- `.planning/research/SUMMARY.md` — 研究总结
- `.planning/research/PITFALLS.md` — 陷阱和注意事项

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `cmd/root.go` 白名单机制（第 72-76 行）— 需要添加 "logout"
- `internal/config/access.go` 的 Access 结构体和操作 — 复用 token 管理逻辑
- `internal/handler/auth.go` 的 AuthHandler 单例 — 需要添加重置方法
- `cmd/clean.go` 或 `cmd/delete.go` 的命令模式 — 参考 Cobra 命令结构

### Established Patterns
- Cobra 命令模式：init() 注册到 rootCmd
- Handler 编排层：cmd 层仅负责参数解析和 handler 调用
- 单例模式：GetAuthHandler() 获取实例
- 错误处理：handleCmdErr(err) 统一处理

### Integration Points
- `cmd/root.go` 的白名单 — 添加 "logout" 到无需登录即可执行的命令列表
- `internal/config/access.go` — 添加 DeleteAccess() 方法
- `internal/handler/auth.go` — 添加 CmdLogout() 和 ResetAuthHandler() 方法

</code_context>

<specifics>
## Specific Ideas

- access.json 路径由 config.yml 的 `app.accessPath` 指定，需要复用现有路径配置
- 登出后需要重置交互式终端的状态，避免状态残留
- 百度 OAuth 无标准 logout 端点，只需删除本地 token

</specifics>

<deferred>
## Deferred Ideas

- **多账号管理** — 用户明确表示以后再规划，当前版本仅支持单账号

</deferred>

---

*Phase: 9-Logout 命令*
*Context gathered: 2026-06-08*
