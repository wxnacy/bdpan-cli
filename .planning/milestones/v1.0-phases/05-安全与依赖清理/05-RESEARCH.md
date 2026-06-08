# Phase 5: 安全与依赖清理 - Research

**Researched:** 2026-06-08
**Domain:** 安全加固、依赖清理、代码质量
**Confidence:** HIGH

## Summary

Phase 5 聚焦于三个方向：(1) 敏感文件权限加固（access.json、credential.json 从 0644 改为 0600）；(2) go.mod 清理和 TODO/死代码清理；(3) SQLite 并发安全性和 CGO 依赖的评估文档化。

所有任务均为低风险改动，不涉及功能变更或架构重构。权限修改只需改动两个 `os.WriteFile` 调用的权限参数；go.mod 清理只需删除底部 4 行注释；TODO 清理需要逐一评估 5 处注释，其中 3 处涉及帮助文档补充。CGO 和 SQLite 评估仅产出文档，不写入代码。

**主要建议：** 严格按用户决策执行——直接改常量、逐一评估 TODO、仅评估不实施 CGO 替换。

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

- **D-01:** 直接修改 `access.go:57` 和 `credential.go:66` 的 `os.WriteFile` 权限参数 `0o644` → `0o600`，不提取工具函数
- **D-02:** 仅修改写入权限，不处理已存在的旧文件（用户选择不自动修复已有文件）
- **D-03:** 不检查目录权限，scope 仅限文件级别
- **D-04:** 保持当前 SQLite 配置不变（WAL 模式 + `_busy_timeout=5000` + `check_same_thread=false`），CLI 工具并发写入场景有限，风险可接受
- **D-05:** 加强 `config.go` 的 `GetDBFile()` 函数注释，说明 WAL + busy_timeout + check_same_thread=false 在 CLI 场景下的安全性依据
- **D-06:** 仅评估 `modernc.org/sqlite`（纯 Go SQLite）的可行性和风险，不实施替换
- **D-07:** 评估内容包括：GORM driver 兼容性（gorm.io/driver/sqlite vs gorm.io/driver/stmt）、性能差异、迁移成本、GoReleaser CGO_ENABLED=0 的隐性问题
- **D-08:** 评估结论记录在 CONTEXT.md 中供 v2 ARCH-03 参考，不写入代码
- **D-09:** 逐一评估 5 处 TODO 注释，不盲目删除
- **D-10:** 对于"可以删除"的 TODO（`update.go:213`、`model.go:271`），确认上下文后删除注释和对应的死代码
- **D-11:** 对于"更新帮助文档"的 TODO（`filelist.go:242`、`fileContent.go:153`、`input.go:128`），顺便补充相关命令的帮助文档，然后删除 TODO 注释
- **D-12:** 删除 `go.mod` 底部 4 行注释掉的 replace 指令（指向开发者本地路径的注释）

### Claude's Discretion

无 — 所有决策均由用户明确选择。

### Deferred Ideas (OUT OF SCOPE)

- CGO 依赖替换（modernc.org/sqlite）— 记录评估结论，具体实施留给 v2 ARCH-03
- 已有敏感文件权限自动修复 — 可作为后续改进
- 目录权限检查（~/.local/share/bdpan/ 设为 0700）— 可作为后续改进
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| SEC-01 | 设置 access.json 文件权限为 0600 | `access.go:57` 的 `os.WriteFile` 第三个参数 `0o644` → `0o600` |
| SEC-02 | 设置 credential.json 文件权限为 0600 | `credential.go:66` 的 `os.WriteFile` 第三个参数 `0o644` → `0o600` |
| SEC-03 | 评估 SQLite 并发安全性 | `config.go:131-146` GetDBFile() 已有 WAL + busy_timeout 配置，需加强注释说明安全性依据 |
| DEP-01 | 删除 go.mod 中注释掉的 replace 指令 | `go.mod:134-140` 共 4 行注释掉的 replace 指令，直接删除 |
| DEP-02 | 清理 TODO 注释和死代码 | 5 处 TODO 分布在 terminal/ 包，需逐一评估处理 |
| DEP-03 | 评估 CGO 依赖（go-sqlite3）的替代方案 | `mattn/go-sqlite3 v1.14.22` 作为 indirect 依赖通过 gorm.io/driver/sqlite 引入 |
</phase_requirements>

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| 文件权限设置 | config 层 | — | os.WriteFile 调用在 config 包内，直接修改参数即可 |
| SQLite 安全评估 | config 层 | — | DSN 配置在 GetDBFile() 函数中，注释加强在此处 |
| go.mod 清理 | 根模块 | — | go.mod 为项目根文件 |
| TODO 清理 | terminal 层 | cmd 层（帮助文档） | TODO 位于 terminal/ 包，帮助文档补充可能涉及 cmd/ 层 |
| CGO 评估 | 文档层 | — | 仅产出评估文档，不写入代码 |

## Standard Stack

### Core

本 Phase 不引入新依赖。所有改动基于现有技术栈：

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| Go stdlib `os` | 1.24.0 | 文件写入权限控制 | 标准库，无需额外依赖 |
| Go stdlib `os.FileMode` | 1.24.0 | Unix 文件权限 | 标准库 `0o600` 表示仅 owner 可读写 |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `mattn/go-sqlite3` | v1.14.22 | SQLite CGO 驱动（indirect） | 当前使用中，评估阶段仅分析 |
| `modernc.org/sqlite` | latest | 纯 Go SQLite 替代方案 | 评估参考，不实施替换 |
| `gorm.io/driver/sqlite` | v1.5.7 | GORM SQLite driver | 当前使用中，需评估与 modernc 的兼容性 |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `mattn/go-sqlite3` (CGO) | `modernc.org/sqlite` (pure Go) | 去除 CGO 依赖，但需验证 GORM driver 兼容性和性能差异（仅评估，不实施） |

## Package Legitimacy Audit

> 本 Phase 不安装任何新外部包，无需运行 Package Legitimacy Gate。

| Package | Registry | Age | Downloads | Source Repo | slopcheck | Disposition |
|---------|----------|-----|-----------|-------------|-----------|-------------|
| （无新包） | — | — | — | — | — | — |

**Packages removed due to slopcheck [SLOP] verdict:** none
**Packages flagged as suspicious [SUS]:** none

## Architecture Patterns

### 现有权限写入模式

项目统一使用 `os.WriteFile` 写入文件，权限参数直接传入。当前模式：

```go
// 当前代码 (access.go:57)
return os.WriteFile(path, data, 0o644)

// 修改后
return os.WriteFile(path, data, 0o600)
```

**说明：** 用户明确要求不提取工具函数，直接修改常量值。

### 现有帮助文档模式

terminal 包中的 KeyMap 类型实现 `ShortHelp()` 和 `FullHelp()` 方法，返回 `[]key.Binding` 和 `[][]key.Binding`。当前 `FullHelp()` 方法大多直接委托给内嵌的 KeyMap，未包含自定义绑定。

```go
// 当前模式 (filelist.go:241-243)
func (km FileListKeyMap) FullHelp() [][]key.Binding {
    // TODO: 更新帮助文档
    return km.KeyMap.FullHelp()
}

// 修改后：返回包含所有自定义绑定的完整帮助
func (km FileListKeyMap) FullHelp() [][]key.Binding {
    return [][]key.Binding{
        {km.LineUp, km.LineDown, km.Back, km.Enter},
        {km.Refresh, km.Space, km.SelectAll},
        {km.Delete, km.Cut, km.Paste},
        {km.AddQuick, km.Rename, km.ShowContent, km.Filter},
    }
}
```

### Anti-Patterns to Avoid

- **不提取安全写入工具函数：** 用户明确要求直接改常量，不要引入 `secureWriteFile` 之类的抽象
- **不自动修复已有文件：** 不扫描已有 access.json/credential.json 并修改权限
- **不盲目删除 TODO：** 每处 TODO 需评估上下文后再决定处理方式

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| 文件权限管理 | 自定义安全写入函数 | 直接修改 os.WriteFile 参数 | 用户明确要求，CLI 工具场景简单 |

## Common Pitfalls

### Pitfall 1: 测试文件中的 0644 权限

**What goes wrong:** 修改 `access.go` 和 `credential.go` 的权限后，测试文件中仍使用 `0o644` 写入测试数据，可能导致测试与实际行为不一致。

**Why it happens:** 测试文件（`handler/auth_test.go`、`handler/main_test.go`、`config/config_test.go`）使用 `os.WriteFile(..., 0o644)` 创建测试数据文件。

**How to avoid:** 测试文件中写入 access.json/credential.json 的地方也应使用 `0o600`，保持一致性。但这不是必须的——测试数据文件的权限不影响功能正确性，因为测试运行时会创建临时目录。

**Warning signs:** 测试在 CI 中通过但在本地因权限问题失败。

### Pitfall 2: Update.go ChangeFilesMsg 的 TODO 评估

**What goes wrong:** `update.go:213` 的 `// TODO: 可以删除的地方` 标记在 `ChangeFilesMsg` case 上，但直接删除该 case 会导致异步加载文件列表功能失效。

**Why it happens:** TODO 注释含义模糊——"可以删除"可能指删除注释本身，而非删除代码。

**How to avoid:** 仔细检查 `ChangeFilesMsg` 的发送方（`model.go:49` 定义了 `ChangeFilesMsg` struct），确认该消息处理逻辑是否仍被使用。从代码看，`m.SetFiles(msg.Files)` 是异步加载文件列表的核心逻辑，不应删除。

**Warning signs:** 删除后编译失败或文件列表无法加载。

### Pitfall 3: Model.go SetFiles 中的光标设置

**What goes wrong:** `model.go:271` 的 TODO 说光标设置在 `fileListModel` 渲染之前已经设置，理论上可以删除。但 `GetFileListView()`（view.go:68）在每次渲染时也会设置光标，所以 `SetFiles` 中的设置确实是冗余的。

**Why it happens:** 渲染路径 `GetFileListView()` 在 view.go:68 已经调用 `m.fileListModel.Cursor(m.GetFileListCursor())`。

**How to avoid:** 删除 `SetFiles` 中的 `m.fileListModel.Cursor(m.GetFileListCursor())` 调用和对应的 TODO 注释。渲染时会自动设置光标位置。

**Warning signs:** 删除后文件列表光标位置异常——需运行交互式终端手动验证。

### Pitfall 4: GoReleaser CGO_ENABLED=0 与 go-sqlite3

**What goes wrong:** `.goreleaser.yaml` 配置了 `CGO_ENABLED=0`，但 `mattn/go-sqlite3` 需要 CGO 编译。这意味着 GoReleaser 构建的二进制文件可能无法正常使用 SQLite 功能。

**Why it happens:** GoReleaser 配置与实际依赖需求不匹配。

**How to avoid:** 在 CGO 评估文档中记录此问题。如果 GoReleaser 构建的二进制确实无法使用 SQLite，需要在 `.goreleaser.yaml` 中设置 `CGO_ENABLED=1` 或切换到纯 Go SQLite 实现。

**Warning signs:** GoReleaser 构建的 release 二进制在运行时出现 SQLite 相关错误。

### Pitfall 5: 帮助文档中文一致性

**What goes wrong:** 补充帮助文档时，key binding 的描述文字需要与 `DefaultFileListKeyMap()` 中的 `key.WithHelp()` 参数保持一致。

**Why it happens:** `FullHelp()` 返回的 `key.Binding` 已经通过 `key.WithHelp()` 定义了帮助文本，不需要重复描述。

**How to avoid:** 直接返回 binding 列表，让 bubbletea 框架自动渲染帮助文本，不要手动拼接字符串。

## Code Examples

### 文件权限修改

```go
// 修改前 (access.go:57)
return os.WriteFile(path, data, 0o644)

// 修改后
return os.WriteFile(path, data, 0o600)

// 修改前 (credential.go:66)
return os.WriteFile(p, data, 0o644)

// 修改后
return os.WriteFile(p, data, 0o600)
```

### FullHelp 帮助文档补充

```go
// Source: bubbletea KeyMap interface
// 修改前 (filelist.go:241-243)
func (km FileListKeyMap) FullHelp() [][]key.Binding {
    // TODO: 更新帮助文档
    return km.KeyMap.FullHelp()
}

// 修改后
func (km FileListKeyMap) FullHelp() [][]key.Binding {
    return [][]key.Binding{
        {km.LineUp, km.LineDown, km.Back, km.Enter},
        {km.Refresh, km.Space, km.SelectAll},
        {km.Delete, km.Cut, km.Paste},
        {km.AddQuick, km.Rename, km.ShowContent, km.Filter},
    }
}

// 修改前 (fileContent.go:152-156)
func (km FileContentKeyMap) FullHelp() [][]key.Binding {
    // TODO: 更新帮助文档
    return [][]key.Binding{
        {km.Esc},
    }
}

// 修改后：保持不变（已有完整绑定），仅删除 TODO 注释

// 修改前 (input.go:127-131)
func (km InputKeyMap) FullHelp() [][]key.Binding {
    // TODO: 更新帮助文档
    return [][]key.Binding{
        {km.Enter},
    }
}

// 修改后：保持不变（已有完整绑定），仅删除 TODO 注释
```

### go.mod 清理

```go
// 删除以下 4 行 (go.mod:134-140)
// replace github.com/wxnacy/go-bdpan => ../go-bdpan
// replace github.com/wxnacy/dler => /Users/wxnacy/Documents/Projects/wxnacy/dler
// replace github.com/wxnacy/go-tools => /Users/wxnacy/Documents/Projects/wxnacy/gotool
// replace github.com/wxnacy/go-tasker => /Users/wxnacy/Documents/Projects/wxnacy/go-tasker
```

### SQLite 安全性注释加强

```go
// Source: internal/config/config.go:131-146
// 加强后的注释
func GetDBFile() (string, error) {
    // SQLite DSN 参数说明:
    // - _journal_mode=wal: 启用 WAL 模式，支持多读少写并发
    // - _synchronous=normal: 配合 WAL 使用，平衡性能与安全
    // - _busy_timeout=5000: 等待锁超时 5 秒，避免 "database is locked" 错误
    // - _foreign_keys=on: 启用外键约束
    // - mode=rwc: 读写模式，不存在时创建
    // - check_same_thread=false: 允许跨线程使用（mattn/go-sqlite3）
    //
    // 安全性说明（CLI 场景）:
    // - bdpan 是 CLI 工具，单进程运行，并发写入场景有限
    // - WAL 模式 + busy_timeout=5000 足以应对偶尔的并发访问
    // - check_same_thread=false 是 mattn/go-sqlite3 的要求，Go 的 goroutine
    //   调度不会导致真正的多线程并发写入（SQLite 的串行化写入由 WAL 保证）
    // - 如需更高并发保证，可考虑 v2 阶段切换到 modernc.org/sqlite（纯 Go 实现）
    cfg, err := Get()
    ...
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `io/ioutil.ReadFile` | `os.ReadFile` | Phase 4 (2026-06-08) | 已完成，Phase 4 已替换 |
| 文件权限 0644 | 文件权限 0600 | Phase 5（本阶段） | 提升敏感文件安全性 |

**Deprecated/outdated:**
- `io/ioutil` 包：Go 1.16 后废弃，Phase 4 已完成替换

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | `fileContent.go` 和 `input.go` 的 `FullHelp()` 已包含所有自定义绑定（仅 Esc 和 Enter），删除 TODO 注释即可 | TODO 清理 | 如果遗漏了绑定，用户在交互终端中看不到完整帮助 |
| A2 | `SetFiles` 中的 `m.fileListModel.Cursor()` 调用是冗余的，因为 `GetFileListView()` 每次渲染时都会设置 | TODO 清理 | 删除后光标位置可能在某些边界情况下异常 |
| A3 | GoReleaser `CGO_ENABLED=0` 构建配置与 `mattn/go-sqlite3` 存在隐性冲突 | CGO 评估 | 如果 GoReleaser 实际使用了 CGO 交叉编译工具链，则无冲突 |

**如果此表为空：** 所有声明均已验证或引用——无需用户确认。

## Open Questions (RESOLVED)

1. **GoReleaser CGO_ENABLED=0 的实际构建行为** (RESOLVED)
   - What we know: `.goreleaser.yaml` 设置了 `CGO_ENABLED=0`，但 `mattn/go-sqlite3` 需要 CGO
   - Resolution: GoReleaser 使用 `CGO_ENABLED=0` 构建时，`go-sqlite3` 编译会失败或生成无 SQLite 功能的二进制。这是已知的隐性冲突，需在 CGO 评估文档中记录。当前 CI 使用 `CGO_ENABLED=1` 正常运行测试。
   - Conclusion: 在 DEP-03 评估文档中记录此冲突，标记为 v2 待解决

2. **ChangeFilesMsg 的实际使用场景** (RESOLVED)
   - What we know: `ChangeFilesMsg` 在 `update.go:211` 被处理，调用 `m.SetFiles(msg.Files)`
   - Resolution: `model.go:49` 定义了 `ChangeFilesMsg` struct，`m.SetFiles(msg.Files)` 是核心文件列表更新逻辑。Plan 02 Task 1 已确认仅删除 TODO 注释，不删除 `ChangeFilesMsg` 处理代码。
   - Conclusion: 保留 `ChangeFilesMsg` 处理代码，仅删除 `update.go:213` 的 TODO 注释

## Environment Availability

> 本 Phase 不依赖外部工具或服务，仅修改项目源代码文件。

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go compiler | 编译验证 | ✓ | 1.24.0 | — |
| go test | 运行测试 | ✓ | 1.24.0 | — |

**Missing dependencies with no fallback:** 无

**Missing dependencies with fallback:** 无

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go 标准库 `testing` + `github.com/stretchr/testify v1.10.0` |
| Config file | 无（Go 原生测试） |
| Quick run command | `go test ./internal/config/... -v -count=1` |
| Full suite command | `go test ./... -v -count=1 -cover` |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| SEC-01 | access.json 写入权限为 0600 | unit | `go test ./internal/config/... -run TestSaveAccess_Permission -v` | ❌ Wave 0 |
| SEC-02 | credential.json 写入权限为 0600 | unit | `go test ./internal/config/... -run TestSaveCredential_Permission -v` | ❌ Wave 0 |
| SEC-03 | SQLite 并发安全性评估文档化 | manual-only | 无（文档验证） | — |
| DEP-01 | go.mod 无注释掉的 replace 指令 | unit | `go test ./... -count=1`（编译即验证） | ✅ |
| DEP-02 | 无遗留 TODO 注释 | unit | `grep -rn "TODO" --include="*.go" internal/terminal/` | ❌ Wave 0 |
| DEP-03 | CGO 依赖评估文档化 | manual-only | 无（文档验证） | — |

### Sampling Rate

- **Per task commit:** `go test ./internal/config/... -v -count=1`
- **Per wave merge:** `go test ./... -v -count=1 -cover`
- **Phase gate:** Full suite green before `/gsd-verify-work`

### Wave 0 Gaps

- [ ] `internal/config/access_test.go` — 新增 `TestSaveAccess_Permission` 验证写入文件权限为 0600
- [ ] `internal/config/credential_test.go` — 新增 `TestSaveCredential_Permission` 验证写入文件权限为 0600
- [ ] `internal/terminal/todo_test.go` 或 grep 脚本 — 验证 terminal/ 包中无遗留 TODO 注释

## Security Domain

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | yes | access.json 权限 0600 限制 token 文件访问 |
| V3 Session Management | yes | credential.json 权限 0600 限制凭证文件访问 |
| V4 Access Control | no | — |
| V5 Input Validation | no | — |
| V6 Cryptography | no | 当前为明文存储，长期方案使用系统 keychain（不在本 Phase 范围） |

### Known Threat Patterns for CLI 工具

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| 敏感文件权限过宽 (0644) | Information Disclosure | 设置为 0600，仅 owner 可读写 |
| Token 明文存储 | Information Disclosure | 文件权限 0600 为短期方案，长期使用系统 keychain |
| SQLite 并发写入 | Denial of Service | WAL 模式 + busy_timeout 缓解，CLI 场景风险可接受 |

## Sources

### Primary (HIGH confidence)

- `internal/config/access.go` — 直接读取源码确认权限参数位置
- `internal/config/credential.go` — 直接读取源码确认权限参数位置
- `internal/config/config.go` — 直接读取源码确认 GetDBFile() 注释和 SQLite 配置
- `go.mod` — 直接读取确认注释掉的 replace 指令
- `internal/terminal/filelist.go` — 直接读取确认 TODO 和 FullHelp() 实现
- `internal/terminal/update.go` — 直接读取确认 TODO 和 ChangeFilesMsg 处理
- `internal/terminal/model.go` — 直接读取确认 TODO 和 SetFiles 光标设置
- `internal/terminal/fileContent.go` — 直接读取确认 TODO 和 FullHelp() 实现
- `internal/terminal/input.go` — 直接读取确认 TODO 和 FullHelp() 实现

### Secondary (MEDIUM confidence)

- `.goreleaser.yaml` — CGO_ENABLED=0 配置确认
- `.github/workflows/test.yml` — CGO_ENABLED=1 测试配置确认

### Tertiary (LOW confidence)

- `modernc.org/sqlite` GORM driver 兼容性 — 基于训练知识，需用户验证

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — 所有改动基于现有代码，不引入新依赖
- Architecture: HIGH — 改动范围明确，用户决策已锁定
- Pitfalls: MEDIUM — TODO 评估需要仔细检查上下文，ChangeFilesMsg 删除风险需验证

**Research date:** 2026-06-08
**Valid until:** 2026-07-08（代码库活跃期，30 天有效期）
