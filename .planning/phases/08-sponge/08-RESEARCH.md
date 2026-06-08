# Phase 8: sponge 框架移除 - Research

**Researched:** 2026-06-08
**Domain:** Go 依赖清理、YAML 序列化
**Confidence:** HIGH

## Summary

`sponge` 框架（`github.com/go-dev-frame/sponge v1.12.7`）是一个重型全栈框架，其直接依赖包括 gin、gRPC、Redis、MongoDB、etcd、Kafka、OpenTelemetry 等数十个包。本项目仅使用了 `pkg/conf.Show()` 一个函数，用于将配置结构体序列化为 JSON 字符串并隐藏敏感字段。

**关键发现：**
- `conf.Show()` 内部使用 `json.MarshalIndent`（非 YAML），输出为 JSON 格式
- `config.Show()` 仅在 `examples/test/main.go` 中被调用，主命令 `cmd/config.go` 已独立使用 `yaml.Marshal`
- 替换方案明确：使用 `gopkg.in/yaml.v3` 的 `Marshal` 保持 YAML 输出，函数签名不变
- 需要实现敏感字段隐藏逻辑（原始实现隐藏 `dsn`、`password`、`pwd` 及 DSN 中的密码）
- `Config` 结构体已有 `yaml` 和 `json` struct tag，可直接 Marshal

**Primary recommendation:** 用 `yaml.Marshal` + 行级敏感字段替换实现 `Show()` 函数，然后 `go mod tidy` 移除 sponge。

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| 配置序列化 | API / Config | -- | 属于配置层职责，非 UI 层 |
| 敏感字段隐藏 | API / Config | -- | 安全逻辑应在序列化层处理 |

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions
- **D-01:** 使用 `gopkg.in/yaml.v3` 的 `Marshal` 替代 `conf.Show()`，项目已依赖此库，零新增依赖
- **D-02:** 实现为 `Show(hiddenFields ...string) string` 函数，保持与当前签名一致
- **D-03:** 保留 `hiddenFields` 参数功能，用 `strings.Replace` 将敏感字段值替换为 `******`
- **D-04:** 遍历 YAML 输出的 key-value 行，匹配 hiddenFields 中的 key 并替换其 value
- **D-05:** 保持 YAML 格式输出，与当前 `conf.Show()` 行为一致，确保向后兼容
- **D-06:** 更新 `examples/test/main.go` 中的 `config.Show()` 调用，确保使用新的替代实现

### Claude's Discretion
- 测试策略：可选编写 `Show()` 函数的单元测试，验证 YAML 输出和敏感字段隐藏
- 如果 `yaml.Marshal` 输出格式与 `conf.Show()` 有细微差异（如字段顺序），可接受

### Deferred Ideas (OUT OF SCOPE)
None
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| R3 | 移除 sponge 框架依赖，用标准库替代其在 internal/config/bdpan-cli.go 中的唯一用途 | 唯一使用点已确认（bdpan-cli.go:14），替换方案为 yaml.Marshal + 行级替换 |
</phase_requirements>

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `gopkg.in/yaml.v3` | v3.0.1 | YAML 序列化/反序列化 | 项目已有依赖，Go 生态标准 YAML 库 |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `strings` (stdlib) | -- | 字符串替换 | 敏感字段值替换 |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `yaml.Marshal` | `json.MarshalIndent`（如原 sponge 实现） | CONTEXT.md 锁定 D-05 要求 YAML 格式输出 |

**Installation:** 无需安装，`gopkg.in/yaml.v3` 已在 go.mod 中。

## Package Legitimacy Audit

本阶段不安装任何新外部包，无需审计。仅使用 Go 标准库和已有依赖 `gopkg.in/yaml.v3`。

## Architecture Patterns

### 替换前后对比

**替换前（sponge conf.Show）：**
```
internal/config/bdpan-cli.go
  └── Show() → conf.Show(config, hiddenFields...)
       └── json.MarshalIndent → JSON 输出
       └── hideSensitiveFields → 行级敏感字段替换
```

**替换后（标准库）：**
```
internal/config/bdpan-cli.go
  └── Show() → yaml.Marshal(config)
       └── 行级敏感字段替换（hiddenFields + 默认 dsn/password/pwd）
       └── YAML 输出
```

### Recommended Project Structure

```
internal/config/
├── bdpan-cli.go      # Show() 替换实现 + Config 结构体
├── config.go          # Init()、Get()、路径辅助函数（不改动）
├── config_test.go     # 现有 Init 测试（不改动）
├── bdpan-cli_test.go  # 新增 Show() 单元测试（可选，Claude's Discretion）
├── access.go          # 不改动
└── credential.go      # 不改动
```

### Pattern 1: YAML 序列化 + 行级敏感字段替换

**What:** 用 `yaml.Marshal` 将 Config 序列化为 YAML，然后逐行扫描匹配隐藏字段并替换值
**When to use:** 替代 sponge `conf.Show()` 的场景
**Example:**
```go
// Source: 替代 github.com/go-dev-frame/sponge/pkg/conf.Show
func Show(hiddenFields ...string) string {
    if config == nil {
        return ""
    }
    data, err := yaml.Marshal(config)
    if err != nil {
        return ""
    }

    // 默认隐藏的敏感字段
    defaultHidden := []string{"dsn", "password", "pwd"}
    allHidden := append(hiddenFields, defaultHidden...)

    lines := strings.Split(string(data), "\n")
    for i, line := range lines {
        for _, field := range allHidden {
            // 匹配 "key: value" 格式，key 可能有缩进
            if strings.Contains(line, field+":") {
                parts := strings.SplitN(line, ":", 2)
                if len(parts) == 2 {
                    lines[i] = parts[0] + ": \"******\""
                }
                break
            }
        }
    }
    return strings.Join(lines, "\n")
}
```

### Anti-Patterns to Avoid

- **直接 json.MarshalIndent 替代：** 原 sponge 实现用 JSON，但 CONTEXT.md D-05 锁定 YAML 格式输出
- **使用 reflect 遍历结构体：** 过度工程化，行级文本替换足以处理当前简单 Config 结构
- **保留 sponge import 仅用于其他函数：** 本项目仅用 `conf.Show()`，无其他调用

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| YAML 序列化 | 自定义序列化器 | `yaml.Marshal` | 标准库，项目已有依赖 |

## Common Pitfalls

### Pitfall 1: 忽略原 conf.Show 的 DSN 密码隐藏逻辑
**What goes wrong:** 新实现只处理 hiddenFields 参数，忘记原 sponge 实现自动隐藏 dsn/password/pwd 和 DSN 格式密码
**Why it happens:** 原实现有两个隐藏层级：参数传入的字段 + 内置默认字段（dsn、password、pwd）+ DSN 格式匹配
**How to avoid:** 在新实现中添加默认隐藏字段列表（dsn、password、pwd），并处理 DSN 中 `:password@` 格式
**Warning signs:** 测试输出中出现明文密码

### Pitfall 2: yaml.Marshal 输出与 conf.Show 输出格式不同
**What goes wrong:** 调用方期望 JSON 格式，实际输出 YAML
**Why it happens:** 原 sponge 实现内部用 `json.MarshalIndent`，替换后改为 YAML
**How to avoid:** CONTEXT.md D-05 已接受此差异，且 `cmd/config.go` 已独立使用 `yaml.Marshal`，无调用方依赖 JSON 格式
**Warning signs:** examples/test/main.go 输出格式变化

### Pitfall 3: go mod tidy 移除错误的依赖
**What goes wrong:** `go mod tidy` 移除了 sponge，但也移除了其他仍需的依赖
**Why it happens:** sponge 的传递依赖可能被其他包间接使用
**How to avoid:** `go mod tidy` 后立即运行 `go build ./...` 和 `go test ./...` 验证
**Warning signs:** 编译失败

## Code Examples

### Show() 替换实现

```go
// Source: 替代 github.com/go-dev-frame/sponge/pkg/conf.Show
// 原始实现：conf.Show(config, hiddenFields...) → JSON 输出
// 新实现：yaml.Marshal + 行级敏感字段替换 → YAML 输出

func Show(hiddenFields ...string) string {
    if config == nil {
        return ""
    }
    data, err := yaml.Marshal(config)
    if err != nil {
        return ""
    }

    // 默认隐藏的敏感字段（与原 sponge conf.Show 一致）
    defaultHidden := []string{"dsn", "password", "pwd"}
    allHidden := append(hiddenFields, defaultHidden...)

    lines := strings.Split(string(data), "\n")
    for i, line := range lines {
        for _, field := range allHidden {
            if strings.Contains(line, field+":") {
                parts := strings.SplitN(line, ":", 2)
                if len(parts) == 2 {
                    lines[i] = parts[0] + ": \"******\""
                }
                break
            }
        }
    }
    return strings.Join(lines, "\n")
}
```

### cmd/config.go 已有模式参考

```go
// Source: /Users/wxnacy/Projects/bdpan-cli/cmd/config.go
// 已使用 yaml.Marshal 输出配置，模式一致
b, err := yaml.Marshal(cfg)
if err != nil {
    handleCmdErr(fmt.Errorf("序列化配置失败: %w", err))
    return
}
fmt.Print(string(b))
```

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | Config 结构体当前字段（App、DataDir）不含 DSN 格式的敏感值 | Common Pitfalls | 低风险 — 当前结构体无 DSN 字段，DSN 隐藏逻辑为防御性编程 |

## Open Questions

1. **Show() 测试是否必要？**
   - What we know: CONTEXT.md 标记为 Claude's Discretion（可选）
   - What's unclear: 当前 config_test.go 无 Show() 测试
   - Recommendation: 建议新增简单测试验证 YAML 输出和敏感字段隐藏，成本低

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go | 编译 | ✓ | 1.24.0 | -- |
| gopkg.in/yaml.v3 | YAML 序列化 | ✓ | v3.0.1 | -- |
| go mod tidy | 依赖清理 | ✓ | (Go 内置) | 手动编辑 go.mod |

**Missing dependencies with no fallback:** 无

**Missing dependencies with fallback:** 无

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go 标准 `testing` 包 |
| Config file | 无（Go 原生） |
| Quick run command | `go test ./internal/config/ -v -run TestShow` |
| Full suite command | `go test ./... -v` |

### Phase Requirements -> Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| R3 | Show() 输出 YAML 格式 | unit | `go test ./internal/config/ -v -run TestShow` | ❌ Wave 0 |
| R3 | Show() 隐藏敏感字段 | unit | `go test ./internal/config/ -v -run TestShow` | ❌ Wave 0 |
| R3 | go.mod 不含 sponge | build | `go build ./...` + grep go.mod | ✅ |
| R3 | 所有现有测试通过 | regression | `go test ./... -v` | ✅ |

### Sampling Rate

- **Per task commit:** `go test ./internal/config/ -v`
- **Per wave merge:** `go test ./... -v`
- **Phase gate:** `go build ./...` + `go test ./...` + `grep sponge go.mod` 返回空

### Wave 0 Gaps

- [ ] `internal/config/bdpan-cli_test.go` — 覆盖 R3 的 Show() 函数测试（可选）

## Sources

### Primary (HIGH confidence)
- `/Users/wxnacy/go/pkg/mod/github.com/go-dev-frame/sponge@v1.12.7/pkg/conf/parse.go` — 原始 `conf.Show` 实现源码，确认使用 JSON MarshalIndent
- `/Users/wxnacy/Projects/bdpan-cli/internal/config/bdpan-cli.go` — 唯一 sponge 使用点
- `/Users/wxnacy/Projects/bdpan-cli/go.mod` — 确认 sponge v1.12.7 依赖存在
- `/Users/wxnacy/Projects/bdpan-cli/cmd/config.go` — 已有 yaml.Marshal 使用模式

### Secondary (MEDIUM confidence)
- CONTEXT.md D-01 到 D-06 — 用户锁定的实现决策

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — yaml.v3 已在项目中，无需新增依赖
- Architecture: HIGH — 替换范围明确，仅一个文件一个函数
- Pitfalls: HIGH — 原始源码已审查，行为完全理解

**Research date:** 2026-06-08
**Valid until:** 2026-07-08（稳定技术，无快速变化）
