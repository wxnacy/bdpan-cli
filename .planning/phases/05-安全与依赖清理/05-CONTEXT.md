# Phase 5: 安全与依赖清理 - Context

**Gathered:** 2026-06-08
**Status:** Ready for planning

<domain>
## Phase Boundary

提升敏感文件安全性（access.json、credential.json 权限从 0644 改为 0600），评估 SQLite 并发安全性和 CGO 依赖替代方案，清理 go.mod 注释掉的 replace 指令和 TODO 注释。

**范围限制：** 不涉及功能开发、架构重构（Phase 4 已完成）、性能优化、新依赖引入。

**Requirements:** SEC-01, SEC-02, SEC-03, DEP-01, DEP-02, DEP-03

**验收标准:**
- access.json 权限为 0600
- credential.json 权限为 0600
- 无注释掉的 replace 指令
- 无遗留 TODO 注释
- SQLite 并发安全性评估文档化
- CGO 依赖替代方案评估文档化

</domain>

<decisions>
## Implementation Decisions

### 文件权限策略（SEC-01, SEC-02）

- **D-01:** 直接修改 `access.go:57` 和 `credential.go:66` 的 `os.WriteFile` 权限参数 `0o644` → `0o600`，不提取工具函数
- **D-02:** 仅修改写入权限，不处理已存在的旧文件（用户选择不自动修复已有文件）
- **D-03:** 不检查目录权限，scope 仅限文件级别

### SQLite 并发安全（SEC-03）

- **D-04:** 保持当前 SQLite 配置不变（WAL 模式 + `_busy_timeout=5000` + `check_same_thread=false`），CLI 工具并发写入场景有限，风险可接受
- **D-05:** 加强 `config.go` 的 `GetDBFile()` 函数注释，说明 WAL + busy_timeout + check_same_thread=false 在 CLI 场景下的安全性依据

### CGO 依赖评估（DEP-03）

- **D-06:** 仅评估 `modernc.org/sqlite`（纯 Go SQLite）的可行性和风险，不实施替换
- **D-07:** 评估内容包括：GORM driver 兼容性（gorm.io/driver/sqlite vs gorm.io/driver/stmt）、性能差异、迁移成本、GoReleaser CGO_ENABLED=0 的隐性问题
- **D-08:** 评估结论记录在 CONTEXT.md 中供 v2 ARCH-03 参考，不写入代码

### TODO 清理（DEP-02）

- **D-09:** 逐一评估 5 处 TODO 注释，不盲目删除
- **D-10:** 对于"可以删除"的 TODO（`update.go:213`、`model.go:271`），确认上下文后删除注释和对应的死代码
- **D-11:** 对于"更新帮助文档"的 TODO（`filelist.go:242`、`fileContent.go:153`、`input.go:128`），顺便补充相关命令的帮助文档，然后删除 TODO 注释

### go.mod 清理（DEP-01）

- **D-12:** 删除 `go.mod` 底部 4 行注释掉的 replace 指令（指向开发者本地路径的注释）

### Claude's Discretion

无 — 所有决策均由用户明确选择。

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### 项目架构与规范
- `.planning/codebase/ARCHITECTURE.md` — 系统分层架构、组件职责、数据流
- `.planning/codebase/CONVENTIONS.md` — 代码规范、命名规范
- `.planning/codebase/CONCERNS.md` — 已知技术债务（#7 Access Token 明文存储、#8 SQLite 并发安全性、#13 CGO 依赖）

### 需求与路线图
- `.planning/REQUIREMENTS.md` — SEC-01, SEC-02, SEC-03, DEP-01, DEP-02, DEP-03 需求定义
- `.planning/ROADMAP.md` — Phase 5 目标和验收标准
- `.planning/PROJECT.md` — 项目核心价值和约束

### 关键源文件
- `internal/config/access.go` — SaveAccess 函数使用 0o644，需改为 0o600
- `internal/config/credential.go` — SaveCredential 函数使用 0o644，需改为 0o600
- `internal/config/config.go:131-146` — GetDBFile() 函数，需加强 SQLite 安全性注释
- `go.mod:130-136` — 4 行注释掉的 replace 指令，需删除

### TODO 注释位置
- `internal/terminal/filelist.go:242` — TODO: 更新帮助文档
- `internal/terminal/update.go:213` — TODO: 可以删除的地方
- `internal/terminal/fileContent.go:153` — TODO: 更新帮助文档
- `internal/terminal/model.go:271` — TODO: 已经在 fileListModel 渲染之前设置光标，理论上可以删除这里的设置
- `internal/terminal/input.go:128` — TODO: 更新帮助文档

### CGO 依赖评估参考
- `go.mod` — github.com/mattn/go-sqlite3 v1.14.22（indirect，通过 gorm.io/driver/sqlite）
- `.goreleaser.yaml` — CGO_ENABLED=0 构建配置
- `.github/workflows/test.yml` — CGO_ENABLED=1 测试配置

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `internal/config/access.go` — SaveAccess/GetAccess 函数，直接修改权限参数即可
- `internal/config/credential.go` — SaveCredential/GetCredential 函数，同上
- `internal/config/config.go` — GetDBFile() 函数已有详细注释，只需加强安全性说明

### Established Patterns
- **os.WriteFile**: 项目统一使用 `os.WriteFile` 写入文件，权限参数直接传入
- **注释风格**: 中文注释，技术术语保留英文（如 WAL、busy_timeout）
- **帮助文档**: cmd/ 层的 cobra 命令通过 Long 字段定义帮助文本

### Integration Points
- `internal/config/access.go` — 被 handler/auth.go 调用保存 token
- `internal/config/credential.go` — 被 handler/auth.go 调用保存 app 凭证
- `internal/config/config.go` — 被整个项目调用获取数据库 DSN

</code_context>

<specifics>
## Specific Ideas

- 用户明确要求"直接改常量"，不提取安全写入函数
- 用户明确要求"仅修改写入权限"，不自动修复已有文件
- 用户明确要求"加强现有注释"，说明 SQLite 安全性
- 用户明确要求"仅评估不实施"CGO 替换，记录结论供后续参考
- 用户明确要求"逐一评估后处理"TODO，不盲目删除
- 用户明确要求"顺便补充帮助文档"，对于"更新帮助文档"类 TODO

</specifics>

<deferred>
## Deferred Ideas

- CGO 依赖替换（modernc.org/sqlite）— 记录评估结论，具体实施留给 v2 ARCH-03
- 已有敏感文件权限自动修复 — 可作为后续改进
- 目录权限检查（~/.local/share/bdpan/ 设为 0700）— 可作为后续改进

</deferred>

---

*Phase: 5-安全与依赖清理*
*Context gathered: 2026-06-08*
