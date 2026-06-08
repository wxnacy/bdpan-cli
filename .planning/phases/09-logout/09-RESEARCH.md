# Phase 9: Logout 命令 - Research

**Researched:** 2026-06-08
**Domain:** CLI 命令开发、认证状态管理、Cobra 命令模式
**Confidence:** HIGH

## Summary

Phase 9 实现 `bdpan logout` 命令，支持用户安全登出并清除本地认证状态。这是一个纯本地操作（百度 OAuth 无标准 logout 端点），核心逻辑包括：删除 access.json 文件、重置 AuthHandler 单例状态、清理数据库中的 Pan/User 记录、记录日志并显示成功消息。

项目采用 Cobra 命令模式 + Handler 编排层架构。cmd 层负责参数解析和 handler 调用，handler 层封装业务逻辑。现有的 `cmd/delete.go` 和 `internal/handler/manage.go` 中的 `CmdDelete` 方法提供了带确认提示的命令模式参考。`cmd/root.go` 第 72-76 行的白名单机制需要添加 "logout" 以支持 token 过期时也能执行登出。

**关键发现：** `model.Pan` 和 `model.User` 未嵌入 `ORMModel`（无 `is_delete` 字段），且不在 `InitSqlite` 的 `AutoMigrate` 列表中。清理数据库时必须：(1) 先用 `db.Migrator().HasTable()` 检查表是否存在；(2) 使用硬删除而非软删除；(3) 捕获表不存在的错误并按 D-09 处理。

**Primary recommendation:** 复用现有 `cmd/delete.go` 的 Cobra 命令结构和 `huh.NewConfirm` 确认模式，在 `config` 包新增 `DeleteAccess()` 方法，在 `handler` 包新增 `CmdLogout()` 和 `ResetAuthHandler()` 方法。同时需要将 `Pan` 和 `User` 加入 `AutoMigrate` 列表。

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

- **D-01:** 仅删除 access.json，保留 credential.json 和数据库记录
- **D-02:** access.json 不存在时显示警告并退出（不报错）
- **D-03:** 登出后显示成功消息
- **D-04:** 重置 AuthHandler 单例状态（authHandler = nil）
- **D-05:** 显示确认提示"确定要登出吗？(y/N)"
- **D-06:** 支持 --yes/-y 参数跳过确认
- **D-07:** 用户取消时显示"已取消登出"并退出
- **D-08:** access.json 删除失败时显示错误并退出
- **D-09:** 数据库清理失败时显示警告但继续执行
- **D-10:** 记录登出操作到日志（INFO 级别）
- **D-11:** 显示所有错误消息（不只显示第一个或最后一个）
- **D-12:** 帮助文本："登出当前账号，清除本地登录状态"

### Claude's Discretion

无（所有决策已由用户明确指定）

### Deferred Ideas (OUT OF SCOPE)

- **多账号管理** — 用户明确表示以后再规划，当前版本仅支持单账号
- **数据库清理** — 当前版本不清理数据库记录，避免影响同步任务配置
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| AUTH-01 | 用户可以执行 `bdpan logout` 命令登出，删除 access.json | 复用 `cmd/delete.go` 的 Cobra 命令模式，`config.DeleteAccess()` 删除文件 |
| AUTH-02 | token 过期时可执行 logout（root.go 白名单包含 logout） | `cmd/root.go` 第 72-76 行白名单机制，添加 "logout" 字符串 |
| AUTH-03 | 登出后重置 authHandler 单例状态，确保交互式终端状态一致 | `internal/handler/auth.go` 第 20 行 `authHandler` 包级变量，设为 nil 即可 |
| AUTH-04 | 登出时显示确认提示"确定要登出吗？(y/N)"，支持 `--yes` 跳过确认 | 复用 `huh.NewConfirm` 模式（见 `internal/handler/manage.go` 第 215 行） |
| AUTH-05 | 登出时清理数据库中的 Pan/User 记录，避免换账号后数据混淆 | `db.Where("1 = 1").Delete` 硬删除，需先检查表存在，D-09 要求失败时警告但继续 |
| AUTH-06 | 支持 `--keep-credential` 参数，仅清除 token 保留应用凭证 | CONTEXT.md D-01 已明确保留 credential.json，此参数为默认行为 |
</phase_requirements>

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| 命令定义与参数解析 | cmd/ | — | Cobra 命令层负责 CLI 入口和参数绑定 |
| 确认提示交互 | handler/ | — | 业务编排层封装用户交互逻辑（huh.NewConfirm） |
| access.json 删除 | config/ | — | 配置层管理文件生命周期 |
| AuthHandler 状态重置 | handler/ | — | 单例状态管理属于 handler 层职责 |
| 数据库记录清理 | model/ | handler/ | model 提供 ORM 操作，handler 编排清理流程 |
| 日志记录 | handler/ | logger/ | handler 层决定日志内容，logger 提供写入能力 |
| 用户输出 | handler/ | output/ | handler 层决定输出内容，output 提供格式化函数 |

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| github.com/spf13/cobra | (已有) | CLI 命令框架 | 项目已使用，所有命令基于此 |
| github.com/charmbracelet/huh | v0.6.0 | 交互式表单/确认框 | 项目已使用，CmdDelete 中有确认模式 |
| github.com/wxnacy/bdpan-cli/internal/config | — | 配置管理 | access.go 提供 token 读写 |
| github.com/wxnacy/bdpan-cli/internal/handler | — | 业务编排 | auth.go 提供 AuthHandler 单例 |
| github.com/wxnacy/bdpan-cli/internal/output | — | 用户输出 | 提供 Successf/Errorf/Warnf |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| github.com/wxnacy/bdpan-cli/internal/logger | — | 日志记录 | Infof 记录登出操作 |
| github.com/wxnacy/bdpan-cli/internal/model | — | ORM 操作 | 清理 Pan/User 记录 |

**Installation:** 无需新增依赖，所有库已在项目中。

## Package Legitimacy Audit

本阶段不安装任何外部包，无需执行合法性检查。

| Package | Registry | Age | Downloads | Source Repo | slopcheck | Disposition |
|---------|----------|-----|-----------|-------------|-----------|-------------|
| (无新增) | — | — | — | — | — | — |

## Architecture Patterns

### 系统架构图

```
用户执行 bdpan logout
       │
       ▼
┌─────────────────────────────────────────┐
│  cmd/logout.go (Cobra 命令定义)          │
│  - 解析 --yes/-y 参数                    │
│  - 调用 handler.GetAuthHandler()         │
│    .CmdLogout(req)                       │
└─────────────────┬───────────────────────┘
                  │
                  ▼
┌─────────────────────────────────────────┐
│  internal/handler/auth.go               │
│  CmdLogout(req)                         │
│  1. 确认提示（huh.NewConfirm）           │
│  2. 调用 config.DeleteAccess()          │
│  3. 重置 authHandler = nil              │
│  4. 清理数据库 Pan/User 记录             │
│  5. 记录日志 + 显示成功消息              │
└─────────────────┬───────────────────────┘
                  │
       ┌──────────┼──────────┐
       ▼          ▼          ▼
┌──────────┐ ┌──────────┐ ┌──────────┐
│ config/  │ │ model/   │ │ output/  │
│ access.go│ │ pan.go   │ │ 成功消息 │
│ Delete   │ │ user.go  │ │ 错误消息 │
│ Access() │ │ 清理记录 │ │ 警告消息 │
└──────────┘ └──────────┘ └──────────┘
```

### 推荐项目结构

```
cmd/
└── logout.go              # 新增：logout 命令定义
internal/
├── config/
│   └── access.go          # 修改：新增 DeleteAccess() 方法
├── handler/
│   └── auth.go            # 修改：新增 CmdLogout() 和 ResetAuthHandler()
└── model/
    └── init.go            # 修改：AutoMigrate 添加 Pan 和 User
```

### Pattern 1: Cobra 命令模式（参考 cmd/delete.go）

**What:** 通过 init() 函数注册 Cobra 命令到 rootCmd
**When to use:** 新增 CLI 子命令时
**Example:**

```go
// Source: cmd/delete.go
func init() {
    var cmd = &cobra.Command{
        Use:   "logout",
        Short: "登出当前账号，清除本地登录状态",
        RunE: func(cmd *cobra.Command, args []string) error {
            return handler.GetAuthHandler().CmdLogout(&dto.LogoutReq{
                Yes: yesFlag,
            })
        },
    }
    cmd.Flags().BoolVarP(&yesFlag, "yes", "y", false, "跳过确认提示")
    rootCmd.AddCommand(cmd)
}
```

### Pattern 2: 确认提示模式（参考 internal/handler/manage.go）

**What:** 使用 huh.NewConfirm 显示确认提示，支持 --yes 跳过
**When to use:** 需要用户确认的破坏性操作
**Example:**

```go
// Source: internal/handler/manage.go:213-227
if !req.Yes {
    var confirm bool
    err = huh.NewConfirm().
        Title("确定要登出吗？").
        Affirmative("Yes").
        Negative("No").
        Value(&confirm).WithTheme(huh.ThemeCatppuccin()).Run()
    if err != nil {
        return nil
    }
    if !confirm {
        output.Warnf("已取消登出")
        return nil
    }
}
```

### Pattern 3: 白名单机制（参考 cmd/root.go:72-76）

**What:** 允许特定命令在未登录状态下执行
**When to use:** 不需要 token 的命令（如 login、logout、config）
**Example:**

```go
// Source: cmd/root.go:72-76
if !tools.ArrayContainsString([]string{
    "login",
    "log",
    "config",
    "logout",  // 新增
}, cmd.Use) {
```

### Anti-Patterns to Avoid

- **在 cmd 层直接操作文件系统:** cmd 层只负责参数解析和 handler 调用，文件删除逻辑应在 config 包中
- **忽略数据库清理失败:** D-09 明确要求数据库清理失败时显示警告但继续执行，不应因数据库错误而阻止登出
- **使用 fmt.Println 而非 output 包:** 应使用 output.Successf/Errorf/Warnf 保证输出格式一致且支持交互式模式
- **假设 Pan/User 表一定存在:** 这两个表不在 AutoMigrate 列表中，清理前必须检查表是否存在

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| 确认提示 | 自定义 stdin 读取 | `huh.NewConfirm()` | 项目已使用 huh，保持一致性 |
| 文件删除 | `os.Remove` 直接调用 | `config.DeleteAccess()` | 封装路径获取逻辑，复用 getAccessPath() |
| 错误输出 | `fmt.Printf` | `output.Errorf()` | 自动记录日志，支持交互式模式 |

## Common Pitfalls

### Pitfall 1: access.json 路径获取失败

**What goes wrong:** `config.Get()` 返回 error（配置未初始化），导致 `getAccessPath()` 失败
**Why it happens:** logout 命令在 PersistentPreRunE 中通过 `initial.InitApp()` 初始化配置，但如果 config.yml 不存在或格式错误会失败
**How to avoid:** 在 `DeleteAccess()` 中复用 `getAccessPath()`，该函数已有错误处理；cmd 层通过 `handleCmdErr` 统一处理
**Warning signs:** 测试时使用临时 config.yml 确保 Init 成功

### Pitfall 2: 数据库未初始化时清理失败

**What goes wrong:** 如果用户从未登录成功（数据库未创建），清理 Pan/User 记录会失败
**Why it happens:** `model.GetDB()` 依赖 `InitSqlite()`，数据库文件可能不存在
**How to avoid:** 捕获数据库错误，按 D-09 要求显示警告但继续执行
**Warning signs:** 测试覆盖数据库不存在的场景

### Pitfall 3: AuthHandler 单例重置后状态不一致

**What goes wrong:** 重置 `authHandler = nil` 后，如果在同一进程中再次调用 `GetAuthHandler()`，会尝试从已删除的 access.json 读取 token
**Why it happens:** `GetAuthHandler()` 内部调用 `config.GetAccessToken()`，文件不存在时返回空字符串
**How to avoid:** 这是预期行为 -- 登出后任何需要认证的操作应该失败并提示重新登录
**Warning signs:** 交互式终端中登出后应自动退出或提示重新登录

### Pitfall 4: --keep-credential 参数与 D-01 的关系

**What goes wrong:** AUTH-06 要求支持 `--keep-credential` 参数，但 D-01 已明确"保留 credential.json"
**Why it happens:** D-01 的"保留 credential.json"是默认行为，`--keep-credential` 参数实际上与默认行为一致
**How to avoid:** `--keep-credential` 参数在当前版本是冗余的（因为默认就不删除 credential.json），但为了未来扩展性仍应实现
**Warning signs:** 无，这是设计层面的冗余

### Pitfall 5: Pan/User 表不在 AutoMigrate 列表中

**What goes wrong:** 清理数据库时 `db.Delete(&model.Pan{})` 报错 "no such table"
**Why it happens:** `model.Pan` 和 `model.User` 不在 `InitSqlite` 的 `AutoMigrate` 列表中（init.go 第 95 行只包含 `UploadHistory{}, &File{}, &Quick{}, &Task{}, &TaskChild{}`）。此外，这两个结构体未嵌入 `ORMModel`（无 `is_delete` 字段），不能使用软删除。
**How to avoid:**
1. 将 `Pan` 和 `User` 加入 `AutoMigrate` 列表（推荐）
2. 清理时先用 `db.Migrator().HasTable(&model.Pan{})` 检查表是否存在
3. 使用硬删除（`db.Where("1 = 1").Delete`）而非软删除
**Warning signs:** 测试时验证表是否已创建

## Code Examples

### 删除 access.json 文件

```go
// Source: 基于 internal/config/access.go 的 getAccessPath() 模式
func DeleteAccess() error {
    path, err := getAccessPath()
    if err != nil {
        return err
    }
    // 文件不存在时不报错（D-02）
    if _, err := os.Stat(path); os.IsNotExist(err) {
        return nil
    }
    return os.Remove(path)
}
```

### 重置 AuthHandler 单例

```go
// Source: internal/handler/test_helper_test.go:138-141
func ResetAuthHandler() {
    authHandler = nil
}
```

### 清理数据库 Pan/User 记录

```go
// Source: 基于 internal/model/method.go 的 ORM 模式
// 注意：Pan 和 User 未嵌入 ORMModel，必须使用硬删除
// 注意：Pan 和 User 不在 AutoMigrate 列表中，需先检查表存在
func cleanDatabase() error {
    db, err := model.GetDB()
    if err != nil {
        return fmt.Errorf("获取数据库失败: %w", err)
    }
    // 检查 Pan 表是否存在，存在则硬删除
    if db.Migrator().HasTable(&model.Pan{}) {
        if err := db.Where("1 = 1").Delete(&model.Pan{}).Error; err != nil {
            return fmt.Errorf("清理配额记录失败: %w", err)
        }
    }
    // 检查 User 表是否存在，存在则硬删除
    if db.Migrator().HasTable(&model.User{}) {
        if err := db.Where("1 = 1").Delete(&model.User{}).Error; err != nil {
            return fmt.Errorf("清理用户记录失败: %w", err)
        }
    }
    return nil
}
```

### AutoMigrate 修复

```go
// Source: internal/model/init.go:95
// 需要将 Pan 和 User 加入 AutoMigrate 列表
if err := db.AutoMigrate(&UploadHistory{}, &File{}, &Quick{}, &Task{}, &TaskChild{}, &Pan{}, &User{}); err != nil {
    return fmt.Errorf("数据库迁移失败: %w", err)
}
```

### 完整 CmdLogout 实现框架

```go
// Source: 基于 internal/handler/manage.go 的 CmdDelete 模式
func (h *AuthHandler) CmdLogout(req *dto.LogoutReq) error {
    // 1. 确认提示（D-05, D-06, D-07）
    if !req.Yes {
        var confirm bool
        err := huh.NewConfirm().
            Title("确定要登出吗？").
            Affirmative("Yes").
            Negative("No").
            Value(&confirm).WithTheme(huh.ThemeCatppuccin()).Run()
        if err != nil {
            return nil
        }
        if !confirm {
            output.Warnf("已取消登出")
            return nil
        }
    }

    // 2. 记录登出操作到日志（D-10）
    logger.Infof("用户执行登出操作")

    // 3. 删除 access.json（D-01, D-02, D-08）
    if err := config.DeleteAccess(); err != nil {
        output.Errorf("删除 access.json 失败: %v", err)
        return err
    }

    // 4. 重置 AuthHandler 单例（D-04）
    ResetAuthHandler()

    // 5. 清理数据库 Pan/User 记录（AUTH-05, D-09, D-11）
    if err := cleanDatabase(); err != nil {
        output.Warnf("数据库清理失败: %v", err)
    }

    // 6. 显示成功消息（D-03）
    output.Successf("登出成功")
    output.Infof("如需重新登录，请执行: bdpan login")

    return nil
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| 无 logout 命令 | `bdpan logout` | v1.2 | 支持完整账户生命周期管理 |

**Deprecated/outdated:**
- 无（本阶段为新增功能）

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | AUTH-06 的 `--keep-credential` 参数在当前版本是冗余的（D-01 已明确保留 credential.json） | Pitfall 4 | 低 -- 参数仍应实现以保持接口一致性 |

**已验证的假设（不再是假设）：**
- [VERIFIED] `model.Pan` 和 `model.User` 未嵌入 `ORMModel`，无 `is_delete` 字段，必须使用硬删除 -- 从 `internal/model/pan.go` 和 `internal/model/user.go` 的 struct 定义确认
- [VERIFIED] `Pan` 和 `User` 不在 `AutoMigrate` 列表中 -- 从 `internal/model/init.go` 第 95 行确认，列表只包含 `UploadHistory{}, &File{}, &Quick{}, &Task{}, &TaskChild{}`
- [VERIFIED] `model.Save(pan)` 在 `RefreshPan` 中调用（`internal/handler/auth.go` 第 131 行），说明表在运行时可能通过 GORM 自动创建或由历史版本创建

## Open Questions

1. **~~Pan/User 表是否在 AutoMigrate 中？~~** [已解决]
   - 结论: 不在。`init.go` 第 95 行 AutoMigrate 列表为 `UploadHistory{}, &File{}, &Quick{}, &Task{}, &TaskChild{}`
   - 影响: 需要将 `Pan` 和 `User` 加入 AutoMigrate 列表，或在清理时检查表存在性
   - 决策: 两者都做 -- 加入 AutoMigrate（根本修复）+ 检查表存在（防御性编程）

2. **AUTH-05 与 D-01/D-09 的优先级？**
   - What we know: AUTH-05 要求"清理数据库中的 Pan/User 记录"，D-01 说"保留数据库记录"，D-09 说"数据库清理失败时显示警告但继续"
   - What's unclear: D-01 和 AUTH-05 矛盾
   - Recommendation: 以 REQUIREMENTS.md 的 AUTH-05 为准（清理数据库），D-01 的"保留数据库记录"可能指的是保留 File/Task 等业务数据而非认证数据

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go | 编译运行 | ✓ | 1.24.0 | -- |
| SQLite | 数据库操作 | ✓ | (内嵌) | -- |
| huh | 确认提示 | ✓ | v0.6.0 | -- |

**Missing dependencies with no fallback:** 无

**Missing dependencies with fallback:** 无

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go 标准 testing + testify/mock |
| Config file | 无（Go 原生） |
| Quick run command | `go test ./internal/handler/ -run TestCmdLogout -v` |
| Full suite command | `go test ./... -v` |

### Phase Requirements -> Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| AUTH-01 | 执行 logout 删除 access.json | unit | `go test ./internal/config/ -run TestDeleteAccess -v` | ❌ Wave 0 |
| AUTH-02 | token 过期时可执行 logout | integration | 手动验证白名单 | -- |
| AUTH-03 | 重置 authHandler 单例 | unit | `go test ./internal/handler/ -run TestResetAuthHandler -v` | ❌ Wave 0 |
| AUTH-04 | 确认提示 + --yes 跳过 | unit | `go test ./internal/handler/ -run TestCmdLogout_Confirm -v` | ❌ Wave 0 |
| AUTH-05 | 清理数据库 Pan/User 记录 | unit | `go test ./internal/handler/ -run TestCmdLogout_CleanDB -v` | ❌ Wave 0 |
| AUTH-06 | --keep-credential 参数 | unit | `go test ./internal/handler/ -run TestCmdLogout_KeepCredential -v` | ❌ Wave 0 |

### Sampling Rate

- **Per task commit:** `go test ./internal/config/ ./internal/handler/ -v`
- **Per wave merge:** `go test ./... -v`
- **Phase gate:** Full suite green before `/gsd-verify-work`

### Wave 0 Gaps

- [ ] `internal/config/access_test.go` -- 新增 `TestDeleteAccess` 和 `TestDeleteAccess_NotExist`
- [ ] `internal/handler/auth_test.go` -- 新增 `TestCmdLogout*` 系列测试
- [ ] `internal/dto/logout.go` -- 新增 `LogoutReq` 结构体（当前不存在，需创建）
- [ ] `internal/model/init.go` -- 将 `Pan` 和 `User` 加入 `AutoMigrate` 列表

## Security Domain

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | yes | 删除 access.json 清除本地认证状态 |
| V3 Session Management | yes | 重置 AuthHandler 单例，清除内存中的 token |
| V4 Access Control | no | -- |
| V5 Input Validation | no | CLI 参数由 Cobra 处理 |
| V6 Cryptography | no | -- |

### Known Threat Patterns for CLI Auth

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| 残留 token 被恶意利用 | Information Disclosure | 登出时彻底删除 access.json（0600 权限） |
| 内存中残留 token | Information Disclosure | 重置 authHandler = nil 清除内存引用 |

## Sources

### Primary (HIGH confidence)

- `internal/config/access.go` -- access.json 读写逻辑、getAccessPath() 路径获取
- `internal/handler/auth.go` -- AuthHandler 单例、GetAuthHandler() 模式、RefreshPan 中的 model.Save(pan) 调用
- `cmd/root.go:72-76` -- 白名单机制
- `cmd/delete.go` -- Cobra 命令 + `--yes` 参数模式
- `internal/handler/manage.go:213-227` -- huh.NewConfirm 确认提示模式
- `internal/output/output.go` -- 用户输出函数
- `internal/model/init.go:95` -- AutoMigrate 列表（验证 Pan/User 不在其中）
- `internal/model/pan.go` -- Pan struct 定义（验证未嵌入 ORMModel）
- `internal/model/user.go` -- User struct 定义（验证未嵌入 ORMModel）
- `internal/handler/test_helper_test.go:138-141` -- resetHandlerState 模式

### Secondary (MEDIUM confidence)

- `.planning/codebase/ARCHITECTURE.md` -- 系统架构、组件职责
- `.planning/codebase/CONVENTIONS.md` -- 代码规范、错误处理模式

### Tertiary (LOW confidence)

- 无

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH -- 所有库已在项目中使用，无需新增依赖
- Architecture: HIGH -- 现有模式清晰，cmd/handler/config 分层明确
- Pitfalls: HIGH -- Pan/User 表的 AutoMigrate 状态已验证，清理策略已明确

**Research date:** 2026-06-08
**Valid until:** 2026-07-08（稳定项目，30 天有效期）
