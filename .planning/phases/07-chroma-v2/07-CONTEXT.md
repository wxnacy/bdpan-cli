# Phase 7: chroma v2 统一 - Context

**Gathered:** 2026-06-08
**Status:** Ready for planning

<domain>
## Phase Boundary

将 `internal/terminal/fileContent.go` 中的 chroma v1 调用迁移到 v2，消除重复依赖，减少编译包数 ~27 个。目标：go.mod 中不再包含 `github.com/alecthomas/chroma`（v1），代码文件语法高亮功能正常。

</domain>

<decisions>
## Implementation Decisions

### API 适配策略
- **D-01:** 先调研 chroma v2 的 API 差异，制定完整适配清单后再动手修改
- **D-02:** 重点关注 `Tokenise` → `Tokenize`、`lexers.Get()` 返回值变化、`styles.Fallback` 是否保留等 API 变化
- **D-03:** 如果 v2 API 有 breaking change，逐个适配，确保功能等价

### 验证策略
- **D-04:** 编译通过是基本要求
- **D-05:** 编写自动化测试验证 `highlight()` 函数输出，确保语法高亮功能正常
- **D-06:** 测试应覆盖：lexer 匹配、style 获取、formatter 输出

### 依赖清理
- **D-07:** 运行 `go mod tidy` 清理未使用的依赖
- **D-08:** 验证 go.mod 中不再包含 `github.com/alecthomas/chroma`（v1）
- **D-09:** v2 应从 indirect 变为 direct 依赖

### Claude's Discretion
- 如果 v2 API 变化很小（仅 import 路径），可直接替换无需额外调研
- 测试文件放在 `internal/terminal/fileContent_test.go`

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### chroma 使用点
- `internal/terminal/fileContent.go` — 唯一使用 chroma 的文件，包含 `highlight()` 函数和 `NewFileContent()` 函数
- `internal/terminal/fileContent.go:25-41` — `highlight()` 函数，使用 `lexers.Get()`、`styles.Get()`、`formatters.Get()`
- `internal/terminal/fileContent.go:49` — `lexers.Match()` 调用，用于文件类型检测

### 依赖管理
- `go.mod` — 当前包含 v1 (`github.com/alecthomas/chroma v0.10.0`) 和 v2 (`github.com/alecthomas/chroma/v2 v2.14.0 // indirect`)
- `go.sum` — 依赖校验文件

### 相关依赖
- `github.com/charmbracelet/glamour` — Markdown 渲染库，已使用 chroma v2（间接依赖来源）

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `highlight()` 函数 — 核心语法高亮逻辑，需要迁移
- `NewFileContent()` 函数 — 文件预览入口，调用 `highlight()`

### Established Patterns
- chroma v1 API 模式：`lexers.Get()` → `lexer.Tokenise()` → `styles.Get()` → `formatters.Get()` → `formatter.Format()`
- 错误处理：函数返回 `(string, error)` 或 `(*FileContent, error)`

### Integration Points
- `internal/terminal/fileContent.go:10-12` — 3 个 v1 import 语句，需要改为 v2
- `go.mod` — 需要清理 v1 依赖，v2 变为 direct

</code_context>

<specifics>
## Specific Ideas

无特定要求 — 使用 chroma v2 的标准 API 即可，保持功能等价。

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope

</deferred>

---

*Phase: 7-chroma v2 统一*
*Context gathered: 2026-06-08*
