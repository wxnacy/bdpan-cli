# Phase 3: 测试覆盖提升 - Context

**Gathered:** 2026-06-07
**Status:** Ready for planning

<domain>
## Phase Boundary

为核心模块（handler、model、taskstore）添加单元测试，引入 testify 框架和表驱动测试模式，配置 GitHub Actions CI 自动测试。

**范围限制：** 不涉及 cmd/ 层测试、terminal/ 层测试、代码重构（Phase 4）、安全与依赖清理（Phase 5）。

**Requirements:** TEST-01, TEST-02, TEST-03, TEST-04, TEST-05

**验收标准:**
- handler 包测试覆盖率 > 70%
- model 包测试覆盖率 > 50%
- taskstore 包测试覆盖率 > 50%
- 表驱动测试模式全面采用
- CI 自动运行测试

</domain>

<decisions>
## Implementation Decisions

### Mock 策略

- **D-01:** 使用 testify/mock 框架进行 mock，引入第三方依赖以获得更丰富的 mock 能力
- **D-02:** 外部 API（百度网盘）使用 mock，数据库使用真实 SQLite（测试专用临时数据库文件），不污染正式数据
- **D-03:** 为外部依赖定义接口（如 FileService、AuthService），在 handler 中通过接口调用，测试时注入 mock 实现（接口抽象 + 依赖注入）
- **D-04:** 只 mock 网络层（API 调用、HTTP 请求），文件系统操作使用 t.TempDir() 临时目录

### 测试优先级

- **D-05:** 测试顺序：handler → model → taskstore，先测最核心的业务逻辑层
- **D-06:** handler 包覆盖率目标 70%+，全面覆盖所有公开函数
- **D-07:** 先为现有代码写测试，Phase 4 重构时更新测试（测试驱动重构）
- **D-08:** 只测核心三层（handler、model、taskstore），cmd/ 层和 terminal/ 层暂不测试

### 表驱动测试规范

- **D-09:** 全面采用表驱动测试模式，多场景测试函数必须使用表驱动
- **D-10:** 使用 testify/require 进行断言，与 testify/mock 保持依赖一致性
- **D-11:** 每个测试用例使用 t.Run() 独立运行子测试，清晰定位失败场景
- **D-12:** 正常场景和错误场景放在同一个表中，通过 expectedErr 字段区分

### CI/CD 配置

- **D-13:** 使用 GitHub Actions，与项目已有的 release.yml 保持一致
- **D-14:** 在 push 和 pull_request 事件时触发测试
- **D-15:** CI 环境使用 CGO_ENABLED=1（go-sqlite3 需要 CGO），在 ubuntu-latest 上运行
- **D-16:** CI 中生成覆盖率报告并输出到日志，不强制覆盖率阈值

### Claude's Discretion

- **D-10:** 表驱动测试使用 testify/require 断言 — Claude 决定，因为已引入 testify/mock 依赖，保持一致性
- **D-12:** 正常和错误场景统一在一个表中 — Claude 决定，符合 Go 社区惯例
- **D-14:** push + PR 触发 — Claude 决定，这是 Go 项目标准实践
- **D-15:** CGO_ENABLED=1 — Claude 决定，项目已依赖 go-sqlite3，不需要改变 SQLite 实现

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### 项目架构与规范
- `.planning/codebase/ARCHITECTURE.md` — 系统分层架构、组件职责、数据流
- `.planning/codebase/CONVENTIONS.md` — 代码规范、测试命名规范、断言模式
- `.planning/codebase/TESTING.md` — 现有测试框架、测试文件组织、测试缺口分析
- `.planning/codebase/STRUCTURE.md` — 目录布局、关键文件位置、命名规范

### 需求与路线图
- `.planning/REQUIREMENTS.md` — TEST-01, TEST-02, TEST-03, TEST-04, TEST-05 需求定义
- `.planning/ROADMAP.md` — Phase 3 目标和验收标准
- `.planning/PROJECT.md` — 项目核心价值和约束（测试驱动重构）

### 关键源文件（需添加测试）
- `internal/handler/file.go` — 文件操作核心（1000+ 行），需定义 FileService 接口
- `internal/handler/auth.go` — 认证核心（登录/token 管理），需定义 AuthService 接口
- `internal/handler/request.go` — 全局请求上下文（单例）
- `internal/model/init.go` — 数据库初始化（SQLite + GORM + AutoMigrate）
- `internal/model/file.go` — 文件模型 CRUD
- `internal/model/task.go` — 任务模型
- `internal/taskstore/store.go` — 任务管理核心（领取/心跳/取消/状态流转）

### 现有测试文件（参考模式）
- `internal/config/config_test.go` — 配置初始化测试（现有测试，使用标准库风格）
- `internal/qrcode/qrcode_test.go` — 二维码渲染测试（现有测试）

### CI/CD 参考
- `.github/workflows/release.yml` — 现有发布工作流（参考 GitHub Actions 配置模式）

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `internal/config/config_test.go` — 现有测试模式（resetConfigState、t.TempDir、t.Fatalf）
- `internal/qrcode/qrcode_test.go` — 现有测试模式
- `t.TempDir()` — 临时目录管理，用于测试隔离
- `os.WriteFile()` — 测试文件创建

### Established Patterns
- **单例模式**: handler 使用包级变量 + nil 检查（如 GetFileHandler()），测试时需重置状态
- **错误包装**: 代码中使用 fmt.Errorf + %w 模式，测试时需验证错误链
- **GORM 操作**: model 包使用 GORM 进行数据库操作，测试时需初始化测试数据库

### Integration Points
- `internal/handler/*.go` — 需要定义接口并注入 mock 实现
- `internal/model/init.go` — 需要提供测试专用的数据库初始化函数
- `internal/taskstore/store.go` — 需要 mock 数据库或使用测试数据库

</code_context>

<specifics>
## Specific Ideas

- 用户明确要求"testify/mock 框架"，不使用自定义 mock 或其他框架
- 用户明确要求"建立测试环境独立的 sqlite db 文件，不要污染正式数据"
- 用户明确要求"接口抽象 + 依赖注入"，需要小幅重构 handler 依赖注入
- 用户明确要求"70%+ 覆盖率"，全面覆盖 handler 包
- 用户明确要求"先写测试，重构时更新"，测试驱动重构

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope

</deferred>

---

*Phase: 3-测试覆盖提升*
*Context gathered: 2026-06-07*
