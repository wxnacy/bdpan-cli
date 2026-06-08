# Phase 3: 测试覆盖提升 - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-06-07
**Phase:** 3-测试覆盖提升
**Areas discussed:** Mock 策略, 测试优先级, 表驱动测试规范, CI/CD 配置

---

## Mock 策略

### Q1: 外部依赖处理方式

| Option | Description | Selected |
|--------|-------------|----------|
| 接口 + 自定义 Mock | 定义接口抽象外部依赖，使用自定义 mock 结构体。零额外依赖，与项目现有风格一致。 | |
| testify/mock 框架 | 使用 testify/mock 框架，自动生成 mock 代码。功能丰富但引入第三方依赖。 | ✓ |
| 真实实现 + 临时环境 | 不 mock，直接使用真实实现（如真实 SQLite 数据库用临时文件）。测试更真实但速度较慢。 | |
| 你决定 | Claude 自行决定最合适的方案 | |

**User's choice:** testify/mock 框架
**Notes:** 无

### Q2: 数据库是否需要 mock

| Option | Description | Selected |
|--------|-------------|----------|
| API mock + 真实数据库 | 只 mock 外部 API（百度网盘），数据库使用真实 SQLite（临时文件）。API mock 防止网络依赖，数据库测试保证 ORM 正确性。 | ✓ |
| 全部 mock | API 和数据库都 mock，测试完全隔离，不依赖任何外部系统。 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** API mock + 真实数据库（推荐）
**Notes:** "使用这个方案，但是要建立测试环境独立的 sqlite db 文件，不要污染正式数据"

### Q3: 如何引入 mock 能力

| Option | Description | Selected |
|--------|-------------|----------|
| 接口抽象 + 依赖注入 | 为百度网盘 API 定义接口（如 FileService、AuthService），在 handler 中通过接口调用，测试时注入 mock 实现。需要小幅重构 handler 依赖注入。 | ✓ |
| 包级变量替换 | 在测试文件中直接替换包级变量（如 mock HTTP 响应），不改动生产代码结构。侵入性小但不够优雅。 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 接口抽象 + 依赖注入
**Notes:** 无

### Q4: 文件系统操作是否需要 mock

| Option | Description | Selected |
|--------|-------------|----------|
| 仅 mock 网络层 | 只 mock 网络相关函数（API 调用、HTTP 请求），文件系统操作使用临时目录。覆盖最常用场景。 | ✓ |
| 全部 mock 外部 IO | 网络和文件系统都 mock，测试完全不依赖任何外部系统。更隔离但工作量大。 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 仅 mock 网络层
**Notes:** 无

---

## 测试优先级

### Q1: 测试顺序

| Option | Description | Selected |
|--------|-------------|----------|
| handler → model → taskstore | handler 包是核心业务逻辑层，包含文件操作、认证等关键功能。Phase 4 重构前需要测试保护。 | ✓ |
| model → handler → taskstore | model 包是数据层，测试相对简单（CRUD 操作），可以先建立测试基础设施。 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** handler → model → taskstore
**Notes:** 无

### Q2: handler 包覆盖率目标

| Option | Description | Selected |
|--------|-------------|----------|
| 核心函数优先，50% 覆盖率 | 先测最关键的函数（如文件上传/下载、登录流程），覆盖率目标 50%。 | |
| 全面覆盖，70%+ 覆盖率 | 所有公开函数都测试，覆盖率目标 70%+。工作量较大但更全面。 | ✓ |
| 你决定 | Claude 自行决定 | |

**User's choice:** 全面覆盖，70%+ 覆盖率
**Notes:** 无

### Q3: 现在写测试还是等拆分后

| Option | Description | Selected |
|--------|-------------|----------|
| 等 Phase 4 拆分后再测 | handler 包已拆分完成后再测试，避免测试代码需要大量修改。Phase 4 拆分 file.go 后再测试。 | |
| 先写测试，重构时更新 | 现在就为现有代码写测试，Phase 4 重构时更新测试。测试驱动重构更安全。 | ✓ |
| 你决定 | Claude 自行决定 | |

**User's choice:** 先写测试，重构时更新
**Notes:** 无

### Q4: cmd/ 层和 terminal/ 层是否需要测试

| Option | Description | Selected |
|--------|-------------|----------|
| 只测核心三层 | 只测试 handler、model、taskstore 三个包，cmd/ 层和 terminal/ 层暂不测试。 | ✓ |
| 也测 cmd/ 层 | 也包含 cmd/ 层的命令测试（使用 Cobra 的 Execute 方法）。 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 只测核心三层
**Notes:** 无

---

## 表驱动测试规范

### Q1: 是否全面采用表驱动测试

| Option | Description | Selected |
|--------|-------------|----------|
| 全面采用，多场景必用 | 所有多场景测试函数都使用表驱动模式，统一风格。单场景函数可以不用。 | ✓ |
| 灵活使用，3+ 场景时用 | 只在需要测试 3 个以上场景时使用表驱动，否则用普通测试函数。 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 全面采用，多场景必用
**Notes:** 无

### Q2: 表驱动测试实现风格

| Option | Description | Selected |
|--------|-------------|----------|
| 标准库风格 | 使用 Go 标准库 testing 包，表结构体包含 name、input、expected 字段。与项目现有风格一致。 | |
| testify 风格 | 使用 testify/require 进行断言，表结构体更灵活。需要额外依赖。 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 你决定
**Notes:** 无

### Q3: 每个用例是否使用 t.Run() 独立运行

| Option | Description | Selected |
|--------|-------------|----------|
| 每个用例独立子测试 | 每个测试用例在独立的子测试中运行，失败不影响其他用例。清晰定位失败场景。 | ✓ |
| 顺序执行 | 所有用例在一个测试函数中顺序执行，代码更简洁但失败时定位困难。 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 每个用例独立子测试
**Notes:** 无

### Q4: 正常和错误场景是否放在同一个表中

| Option | Description | Selected |
|--------|-------------|----------|
| 统一放在一个表中 | 错误场景和正常场景放在同一个表中，通过 expectedErr 字段区分。更紧凑。 | |
| 分开两个函数 | 正常场景和错误场景分开两个测试函数。更清晰但代码量更多。 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 你决定
**Notes:** 无

---

## CI/CD 配置

### Q1: CI/CD 平台

| Option | Description | Selected |
|--------|-------------|----------|
| GitHub Actions | 使用 GitHub Actions，与项目已有的 release.yml 一致。免费、主流、配置简单。 | ✓ |
| 其他 CI 工具 | 其他 CI 工具（如 GitLab CI、CircleCI 等）。 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** GitHub Actions
**Notes:** 无

### Q2: 测试触发事件

| Option | Description | Selected |
|--------|-------------|----------|
| push + PR 触发 | 在 push 和 pull_request 事件时触发测试，确保代码变更不会破坏现有功能。 | |
| 仅 PR 触发 | 只在 PR 时触发测试，push 到主分支时不触发。减少 CI 运行次数。 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 你决定
**Notes:** 无

### Q3: CGO 处理方式

| Option | Description | Selected |
|--------|-------------|----------|
| CGO 测试 | 使用 CGO_ENABLED=1 运行测试（go-sqlite3 需要 CGO）。在 ubuntu-latest 上运行。 | |
| 纯 Go SQLite | 使用纯 Go SQLite 实现（modernc.org/sqlite），不需要 CGO。但需要修改 go.mod。 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 你决定
**Notes:** 无

### Q4: 覆盖率阈值

| Option | Description | Selected |
|--------|-------------|----------|
| 报告覆盖率，不强制阈值 | 在 CI 中生成覆盖率报告并输出到日志，不强制覆盖率阈值。 | ✓ |
| 设置阈值，低于则失败 | 设置覆盖率阈值（如 50%），低于阈值则 CI 失败。严格但可能阻碍开发。 | |
| 你决定 | Claude 自行决定 | |

**User's choice:** 报告覆盖率，不强制阈值
**Notes:** 无

---

## Claude's Discretion

- **表驱动测试实现风格**: 用户说"你决定" → Claude 选择 testify/require 断言，因为已引入 testify/mock 依赖，保持一致性
- **正常和错误场景分离**: 用户说"你决定" → Claude 选择统一在一个表中，符合 Go 社区惯例
- **测试触发事件**: 用户说"你决定" → Claude 选择 push + PR 触发，这是 Go 项目标准实践
- **CGO 处理方式**: 用户说"你决定" → Claude 选择 CGO_ENABLED=1，项目已依赖 go-sqlite3，不需要改变 SQLite 实现

## Deferred Ideas

None — discussion stayed within phase scope
