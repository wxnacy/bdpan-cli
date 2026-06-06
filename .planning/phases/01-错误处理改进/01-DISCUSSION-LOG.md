# Phase 1: 错误处理改进 - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-06-06
**Phase:** 1-错误处理改进
**Areas discussed:** panic 替代策略, cmd 层错误展示格式, 数据库初始化错误处理, 拼写错误修复范围

---

## panic 替代策略

### Q1: 运行时 panic 替换策略

| Option | Description | Selected |
|--------|-------------|----------|
| 全部 return error | 所有 panic 统一改为返回 error，由调用方逐层向上传播 | ✓ |
| 分层处理 | 初始化阶段改为 log.Fatal，运行时改为 return error | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 全部 return error
**Notes:** 用户明确要求统一策略，不区分初始化和运行时

### Q2: 无返回值函数如何传递 error

| Option | Description | Selected |
|--------|-------------|----------|
| 修改函数签名返回 error | 函数签名改为返回 (result, error) | ✓ |
| recover 中间件兜底 | 全局 RecoverMiddleware 转 panic 为友好错误 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 修改函数签名返回 error
**Notes:** 不使用 recover 中间件，保持 Go 风格

### Q3: 单例初始化函数如何处理 error

| Option | Description | Selected |
|--------|-------------|----------|
| 改为返回 error | GetRequest() 改为 GetRequest() (*Request, error) | ✓ |
| 延迟错误检查 | 保持返回 *Request，通过 .Err() 检查 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 改为返回 error
**Notes:** 调用方每次都需要检查 error

### Q4: panic 替换完成后的验证方式

| Option | Description | Selected |
|--------|-------------|----------|
| 编译 + 手动验证 | 运行 go build 和手动测试各命令 | ✓ |
| 添加单元测试 | 编写单元测试覆盖每个修改点 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 编译 + 手动验证
**Notes:** 本阶段不涉及测试任务（Phase 3）

---

## cmd 层错误展示格式

### Q1: 错误信息展示内容

| Option | Description | Selected |
|--------|-------------|----------|
| 固定前缀 + 日志指引 | "Error: {友好信息}\n详情请查看日志: bdpan log" | ✓ |
| 分类错误提示 | 根据错误类型显示不同格式 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 固定前缀 + 日志指引
**Notes:** 简洁统一，不暴露内部错误

### Q2: 错误退出码

| Option | Description | Selected |
|--------|-------------|----------|
| 错误退出码 1 | 错误时 os.Exit(1)，正常为 0 | ✓ |
| 保持退出码 0 | 所有退出都用 0 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 错误退出码 1
**Notes:** 符合 CLI 工具惯例

### Q3: 错误双重输出处理

| Option | Description | Selected |
|--------|-------------|----------|
| 分离用户输出和日志 | fmt.Println 输出友好信息，logger.Errorf 记录日志 | ✓ |
| 保持现状 | 保持 logger.Printf 同时输出 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 分离用户输出和日志
**Notes:** 职责清晰，避免重复输出

### Q4: 错误包装策略

| Option | Description | Selected |
|--------|-------------|----------|
| 统一 fmt.Errorf 包装 | 使用 fmt.Errorf("xxx: %w", err) | ✓ |
| 自定义错误类型 | 定义包含用户消息、内部消息、错误码的类型 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 统一 fmt.Errorf 包装
**Notes:** 保持与现有代码一致

---

## 数据库初始化错误处理

### Q1: InitSqlite 处理方式

| Option | Description | Selected |
|--------|-------------|----------|
| InitSqlite 返回 error | 函数签名改为返回 error | ✓ |
| log.Fatal 直接退出 | 致命错误用 log.Fatal + os.Exit | |
| 你决定 | Claude 自行决定 | |

**User's choice:** InitSqlite 返回 error
**Notes:** 统一策略，所有 panic 都改为 return error

### Q2: GetDB 错误传递

| Option | Description | Selected |
|--------|-------------|----------|
| GetDB 返回 error | GetDB() (*gorm.DB, error) | ✓ |
| init 阶段预初始化 | 保持返回 *gorm.DB，init 阶段确保成功 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** GetDB 返回 error
**Notes:** 使用包级变量 dbErr error 捕获 sync.Once 内的错误

### Q3: PRAGMA 失败处理

| Option | Description | Selected |
|--------|-------------|----------|
| 保持 Info 日志 | PRAGMA 是优化配置，失败不影响核心功能 | ✓ |
| 改为返回 error | 可能影响数据安全 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 保持 Info 日志
**Notes:** PRAGMA 失败不致命

### Q4: sync.Once 错误传递模式

| Option | Description | Selected |
|--------|-------------|----------|
| 包级 error 变量 | 用 dbErr error 捕获错误 | ✓ |
| sync.OnceFunc | 使用 Go 1.21+ 新特性 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 包级 error 变量
**Notes:** 简单有效

---

## 拼写错误修复范围

### Q1: 函数重命名方式

| Option | Description | Selected |
|--------|-------------|----------|
| 直接修正 | 不保留旧名称 | ✓ |
| 保留旧名别名 | 旧名称作为别名 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 直接修正
**Notes:** 项目内部函数，无外部依赖

### Q2: 拼写修正与 panic 修改

| Option | Description | Selected |
|--------|-------------|----------|
| 一起修改 | 拼写修正同时改 panic 为 return error | ✓ |
| 分开修改 | 先修正拼写，panic 改 error 留到统一处理 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 一起修改
**Notes:** 一次修改解决两个问题

### Q3: 拼写错误扫描范围

| Option | Description | Selected |
|--------|-------------|----------|
| 顺便扫描其他拼写错误 | 不局限于已知 3 处 | ✓ |
| 只修复已知 3 处 | 不扩大范围 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 顺便扫描其他拼写错误
**Notes:** 在修复过程中顺便扫描

---

## Claude's Discretion

无 — 所有决策均由用户明确选择。

## Deferred Ideas

无 — 讨论保持在 Phase 1 范围内。
