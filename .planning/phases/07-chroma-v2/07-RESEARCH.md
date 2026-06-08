# Phase 7: chroma v2 统一 - Research

**Researched:** 2026-06-08
**Domain:** Go 依赖迁移 — chroma 语法高亮库 v1 → v2
**Confidence:** HIGH

## Summary

本阶段的核心任务是将 `internal/terminal/fileContent.go` 中的 chroma v1 import 迁移到 v2。经过对 Go module cache 中两个版本源码的直接比对，发现 **v1 和 v2 的 API 完全一致** — 方法名（`Tokenise`、`Get`、`Match`、`Fallback`、`Format`）、函数签名、返回类型均无变化。唯一需要修改的是 import 路径：`github.com/alecthomas/chroma` → `github.com/alecthomas/chroma/v2`。

项目中只有 `internal/terminal/fileContent.go` 一个文件使用了 chroma v1。chroma v2 已经作为间接依赖存在于 go.mod 中（来源：`charmbracelet/glamour`），因此迁移不会引入新依赖，只是将 v2 从 `indirect` 变为 `direct`。

**Primary recommendation:** 直接替换 3 个 import 路径，无需任何 API 适配。这是一个纯机械替换任务。

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| R2 | 将 `internal/terminal/fileContent.go` 中的 chroma v1 调用改为 v2；go.mod 中不再包含 v1；语法高亮功能正常；编译包数减少 ~27 个 | 已验证 v1/v2 API 完全一致，仅需替换 import 路径。`terminal256` formatter 在 v2 中已注册。`go mod tidy` 可自动清理 v1 依赖。 |
</phase_requirements>

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| 语法高亮渲染 | CLI 终端层 (internal/terminal) | — | fileContent.go 中的 `highlight()` 函数负责将代码渲染为终端 ANSI 转义序列 |
| 依赖管理 | Go Modules (go.mod) | — | go.mod 声明依赖，go mod tidy 清理未使用依赖 |

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| github.com/alecthomas/chroma/v2 | v2.14.0 | 代码语法高亮（lexer/style/formatter） | Go 生态中最主流的语法高亮库，已被 glamour 等项目广泛采用 |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| chroma/v2 | 保持 chroma v1 | 无意义 — v2 已是间接依赖，统一后减少 ~27 个编译包 |

**Installation:** 无需额外安装，v2 已在 go.mod 中作为 indirect 依赖存在。

**Version verification:**
```bash
# 当前 go.mod 中已存在
github.com/alecthomas/chroma/v2 v2.14.0 // indirect
```
[VERIFIED: go.mod 直接确认]

## Package Legitimacy Audit

> 本阶段不安装任何新外部包。chroma/v2 已在项目依赖树中（通过 glamour 间接引入）。无需运行 slopcheck。

| Package | Registry | Age | Downloads | Source Repo | slopcheck | Disposition |
|---------|----------|-----|-----------|-------------|-----------|-------------|
| github.com/alecthomas/chroma/v2 | Go Modules | 8+ 年 | 大量 | github.com/alecthomas/chroma | N/A | 已在依赖中，无需审计 |

**Packages removed due to slopcheck [SLOP] verdict:** none（无新包安装）
**Packages flagged as suspicious [SUS]:** none

## Architecture Patterns

### 迁移模式：Import 路径替换

**What:** 将 chroma v1 的 import 路径替换为 v2，API 调用保持不变
**When to use:** 当两个大版本的 API 完全兼容，仅 module path 不同时
**Example:**

```go
// 迁移前（v1）
import (
    "github.com/alecthomas/chroma/formatters"
    "github.com/alecthomas/chroma/lexers"
    "github.com/alecthomas/chroma/styles"
)

// 迁移后（v2）
import (
    "github.com/alecthomas/chroma/v2/formatters"
    "github.com/alecthomas/chroma/v2/lexers"
    "github.com/alecthomas/chroma/v2/styles"
)
```

### API 兼容性验证（源码级别）

经过直接比对 Go module cache 中 v0.10.0 和 v2.14.0 的源码：

| API | v1 (v0.10.0) | v2 (v2.14.0) | 变化 |
|-----|-------------|-------------|------|
| `lexers.Get(name)` | `func Get(name string) chroma.Lexer` | `func Get(name string) chroma.Lexer` | 无变化 |
| `lexers.Match(filename)` | `func Match(filename string) chroma.Lexer` | `func Match(filename string) chroma.Lexer` | 无变化 |
| `lexer.Tokenise()` | `Tokenise(options *TokeniseOptions, text string) (Iterator, error)` | `Tokenise(options *TokeniseOptions, text string) (Iterator, error)` | 无变化 |
| `lexer.Config()` | `Config() *Config` | `Config() *Config` | 无变化 |
| `styles.Get(name)` | `func Get(name string) *chroma.Style` | `func Get(name string) *chroma.Style` | 无变化 |
| `styles.Fallback` | `var Fallback = SwapOff` | `var Fallback = Registry["swapoff"]` | 实现细节变化，API 不变 |
| `formatters.Get("terminal256")` | 已注册 | 已注册（`var TTY256 = Register("terminal256", ...)`） | 无变化 |
| `formatter.Format()` | `Format(w io.Writer, style *Style, iterator Iterator) error` | `Format(w io.Writer, style *Style, iterator Iterator) error` | 无变化 |

[VERIFIED: Go module cache 中 v0.10.0 和 v2.14.0 源码直接比对]

### Anti-Patterns to Avoid

- **不要尝试重命名 `Tokenise` 为 `Tokenize`：** v2 仍然使用英式拼写 `Tokenise`，不是美式拼写 `Tokenize`
- **不要修改 `highlight()` 函数的逻辑：** API 完全兼容，只需改 import 路径
- **不要手动编辑 go.sum：** 让 `go mod tidy` 自动处理

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| 依赖清理 | 手动删除 go.mod/go.sum 条目 | `go mod tidy` | 自动分析依赖图，避免误删 |

## Common Pitfalls

### Pitfall 1: 假设 v2 API 有 breaking change
**What goes wrong:** 花时间调研不存在的 API 差异
**Why it happens:** 通常大版本升级会有 breaking change，但 chroma v2 例外
**How to avoid:** 直接替换 import，编译验证即可
**Warning signs:** 编译报错才需要进一步调查

### Pitfall 2: 忘记运行 go mod tidy
**What goes wrong:** go.mod 中仍残留 v1 依赖
**Why it happens:** 只改了代码没清理依赖
**How to avoid:** 修改代码后立即运行 `go mod tidy`
**Warning signs:** `grep "alecthomas/chroma " go.mod`（注意空格，排除 v2）仍显示 v1

### Pitfall 3: 遗漏 indirect → direct 转换
**What goes wrong:** v2 在 go.mod 中仍标记为 `// indirect`
**Why it happens:** `go mod tidy` 会自动处理，但需要确认
**How to avoid:** 检查 go.mod 中 v2 行不再有 `// indirect` 注释
**Warning signs:** `grep "chroma/v2" go.mod` 显示 `// indirect`

## Code Examples

### 迁移后的 fileContent.go import 块

```go
// Source: internal/terminal/fileContent.go — 迁移后
import (
    "bytes"
    "fmt"
    "os"
    "net/http"
    "strings"

    "github.com/alecthomas/chroma/v2/formatters"
    "github.com/alecthomas/chroma/v2/lexers"
    "github.com/alecthomas/chroma/v2/styles"
    // ... 其他 import 不变
)
```

### highlight() 函数 — 无需修改

```go
// Source: internal/terminal/fileContent.go:25-41 — API 完全兼容，无需改动
func highlight(lexerName, code string) (string, error) {
    lexer := lexers.Get(lexerName)
    iterator, err := lexer.Tokenise(nil, code)
    if err != nil {
        return "", err
    }
    style := styles.Get("dracula")
    if style == nil {
        style = styles.Fallback
    }
    formatter := formatters.Get("terminal256")
    var buf bytes.Buffer
    if err := formatter.Format(&buf, style, iterator); err != nil {
        return "", err
    }
    return buf.String(), nil
}
```

### NewFileContent() 中的 lexers.Match() — 无需修改

```go
// Source: internal/terminal/fileContent.go:49 — API 完全兼容
lexer := lexers.Match(filePath)
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| chroma v1 (`github.com/alecthomas/chroma`) | chroma v2 (`github.com/alecthomas/chroma/v2`) | v2 发布后 | 项目中 v1 和 v2 共存，编译了两套 lexer 子包 |

**Deprecated/outdated:**
- chroma v1: 已被 v2 取代，本项目中仅因历史原因残留

## Assumptions Log

> 所有关键发现均通过 Go module cache 源码直接比对验证，无 [ASSUMED] 声明。

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| — | 无 | — | — |

**If this table is empty:** All claims in this research were verified or cited — no user confirmation needed.

## Open Questions (RESOLVED)

1. **`go mod tidy` 是否会自动将 v2 从 indirect 变为 direct？** — **RESOLVED: 是的，`go mod tidy` 会自动处理 indirect→direct 转换，这是 Go modules 的标准行为。当代码中直接 import `chroma/v2` 时，`go mod tidy` 会自动将该依赖从 `indirect` 升级为 `direct`。**

## Environment Availability

> 本阶段无外部依赖需求，仅修改 Go 代码和依赖文件。

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go toolchain | 编译验证 | ✓ | 1.24.0 (go.mod) | — |
| go mod tidy | 依赖清理 | ✓ | (Go 内置) | — |

**Missing dependencies with no fallback:** 无
**Missing dependencies with fallback:** 无

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go 标准库 `testing` + `github.com/stretchr/testify v1.10.0` |
| Config file | none — Go 原生测试 |
| Quick run command | `go test ./internal/terminal/ -run TestHighlight -v` |
| Full suite command | `go test ./... -count=1` |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| R2 | highlight() 函数输出正确的 ANSI 高亮文本 | unit | `go test ./internal/terminal/ -run TestHighlight -v` | ❌ Wave 0 |
| R2 | NewFileContent() 正确检测文件类型并高亮 | unit | `go test ./internal/terminal/ -run TestNewFileContent -v` | ❌ Wave 0 |
| R2 | 编译通过（无 v1 依赖） | build | `go build ./cmd/bdpan` | ✅ 现有 |
| R2 | go.mod 不含 v1 | verification | `! grep -q 'alecthomas/chroma ' go.mod` | ✅ 现有 |

### Sampling Rate
- **Per task commit:** `go build ./cmd/bdpan && go test ./internal/terminal/ -v`
- **Per wave merge:** `go test ./... -count=1`
- **Phase gate:** `go build ./cmd/bdpan` + `! grep -q 'alecthomas/chroma ' go.mod` + `go test ./internal/terminal/ -v`

### Wave 0 Gaps
- [ ] `internal/terminal/fileContent_test.go` — 需要新建，覆盖 `highlight()` 和 `NewFileContent()` 函数
- [ ] 测试用例需要一个临时文件来验证 `NewFileContent()` 的文件类型检测逻辑

## Sources

### Primary (HIGH confidence)
- Go module cache: `~/go/pkg/mod/github.com/alecthomas/chroma@v0.10.0/` — v1 源码直接比对
- Go module cache: `~/go/pkg/mod/github.com/alecthomas/chroma/v2@v2.14.0/` — v2 源码直接比对
- 项目 go.mod — 依赖版本确认

### Secondary (MEDIUM confidence)
- WebSearch: chroma v1→v2 迁移指南（Tokenise 未改名的结论已通过源码验证）

### Tertiary (LOW confidence)
- 无

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — chroma/v2 已在项目依赖中，版本确认
- Architecture: HIGH — 仅一个文件受影响，API 完全兼容已通过源码验证
- Pitfalls: HIGH — 任务简单直接，风险极低

**Research date:** 2026-06-08
**Valid until:** 2026-07-08（chroma v2 API 稳定，30 天有效期）
