# Phase 8: sponge 框架移除 - Context

**Gathered:** 2026-06-08
**Status:** Ready for planning

<domain>
## Phase Boundary

移除 `go-dev-frame/sponge` 框架依赖，用标准库替代其在 `internal/config/bdpan-cli.go` 中的唯一用途 — `conf.Show()` 函数。目标：go.mod 中不再包含 `go-dev-frame/sponge`，配置文件解析功能正常，所有现有测试通过。预估收益：~1-2s 构建时间减少。

</domain>

<decisions>
## Implementation Decisions

### Show 函数替代方案
- **D-01:** 使用 `gopkg.in/yaml.v3` 的 `Marshal` 替代 `conf.Show()`，项目已依赖此库，零新增依赖
- **D-02:** 实现为 `Show(hiddenFields ...string) string` 函数，保持与当前签名一致

### 敏感字段处理
- **D-03:** 保留 `hiddenFields` 参数功能，用 `strings.Replace` 将敏感字段值替换为 `******`
- **D-04:** 遍历 YAML 输出的 key-value 行，匹配 hiddenFields 中的 key 并替换其 value

### 输出格式
- **D-05:** 保持 YAML 格式输出，与当前 `conf.Show()` 行为一致，确保向后兼容

### examples 清理
- **D-06:** 更新 `examples/test/main.go` 中的 `config.Show()` 调用，确保使用新的替代实现

### Claude's Discretion
- 测试策略：可选编写 `Show()` 函数的单元测试，验证 YAML 输出和敏感字段隐藏
- 如果 `yaml.Marshal` 输出格式与 `conf.Show()` 有细微差异（如字段顺序），可接受

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### sponge 使用点
- `internal/config/bdpan-cli.go` — 唯一使用 sponge 的文件，包含 `Show()` 函数和 `conf.Show()` 调用
- `internal/config/bdpan-cli.go:8` — `import "github.com/go-dev-frame/sponge/pkg/conf"` 语句
- `internal/config/bdpan-cli.go:13-15` — `Show()` 函数实现，调用 `conf.Show(config, hiddenFields...)`

### 调用方
- `examples/test/main.go:11` — `config.Show()` 调用，需要更新

### 依赖管理
- `go.mod:5` — `github.com/go-dev-frame/sponge v1.12.7` 依赖，需要移除
- `go.sum` — 依赖校验文件，需要 `go mod tidy` 清理

### 已有依赖
- `gopkg.in/yaml.v3` — 已在项目中使用的 YAML 库，用于替代实现

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `gopkg.in/yaml.v3` — 已有 YAML 序列化能力，直接用于替代 conf.Show()
- `Config` 结构体 — 已有 `yaml` struct tag，可直接 Marshal

### Established Patterns
- YAML 配置模式：项目使用 `gopkg.in/yaml.v3` 解析配置文件，Marshal 输出保持一致
- 函数签名保持兼容：`Show(hiddenFields ...string) string` 不变，调用方无需修改

### Integration Points
- `internal/config/bdpan-cli.go:13-15` — 替换 `conf.Show()` 为自定义实现
- `go.mod` — 移除 sponge 依赖
- `examples/test/main.go` — 验证 Show() 调用正常

</code_context>

<specifics>
## Specific Ideas

无特定要求 — 使用 yaml.Marshal 的标准 API 即可，保持功能等价。

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope

</deferred>

---

*Phase: 8-sponge 框架移除*
*Context gathered: 2026-06-08*
