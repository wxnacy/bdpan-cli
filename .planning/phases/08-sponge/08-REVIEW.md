---
phase: 08-sponge
reviewed: 2026-06-08T16:40:00Z
depth: standard
files_reviewed: 2
files_reviewed_list:
  - internal/config/bdpan-cli.go
  - internal/config/bdpan-cli_test.go
findings:
  critical: 1
  warning: 2
  info: 1
  total: 4
status: issues_found
---

# Phase 08: Code Review Report

**Reviewed:** 2026-06-08T16:40:00Z
**Depth:** standard
**Files Reviewed:** 2
**Status:** issues_found

## Summary

本阶段将 `Show()` 函数从外部依赖 `github.com/go-dev-frame/sponge/pkg/conf` 迁移为内置实现，使用 `gopkg.in/yaml.v3` 进行 YAML 序列化并隐藏敏感字段。新增 `bdpan-cli_test.go` 测试文件覆盖基本场景。

发现 1 个关键缺陷：`append(defaultHiddenFields, hiddenFields...)` 会在特定条件下修改全局 `defaultHiddenFields` 切片的底层数据，导致隐藏字段列表在多次调用间被污染。另有 2 个警告和 1 个信息级发现。

## Critical Issues

### CR-01: append 操作污染全局 defaultHiddenFields 切片

**File:** `internal/config/bdpan-cli.go:28`
**Issue:** 第 28 行 `allHidden := append(defaultHiddenFields, hiddenFields...)` 存在 Go 切片的经典陷阱。`defaultHiddenFields` 是包级变量，初始化为 `[]string{"dsn", "password", "pwd"}`，其底层数组容量为 3。当 `hiddenFields` 传入 0 或 1 个元素时，`append` 不会超出当前容量，而是直接修改原底层数组。这会导致：

1. `defaultHiddenFields` 在每次调用 `Show()` 并传入额外字段时被永久污染
2. 后续不传参数的 `Show()` 调用也会隐藏本不该隐藏的字段
3. 污染效果是累积的且不可逆（除非重新初始化包变量）

复现示例：
```go
Show("token")   // defaultHiddenFields 变为 ["dsn", "password", "pwd", "token"]
Show("secret")  // defaultHiddenFields 变为 ["dsn", "password", "pwd", "token", "secret"]
Show()           // 此时 token 和 secret 也会被隐藏
```

**Fix:**
```go
allHidden := make([]string, len(defaultHiddenFields), len(defaultHiddenFields)+len(hiddenFields))
copy(allHidden, defaultHiddenFields)
allHidden = append(allHidden, hiddenFields...)
```

或者更简洁的方式：
```go
allHidden := append([]string{}, defaultHiddenFields...)
allHidden = append(allHidden, hiddenFields...)
```

## Warnings

### WR-01: 测试辅助函数 resetConfigState() 未重置 defaultHiddenFields

**File:** `internal/config/config_test.go:12-15`
**Issue:** `resetConfigState()` 重置了 `config` 和 `initOnce`，但未重置 `defaultHiddenFields`。如果 CR-01 的切片污染在某个测试中被触发，后续测试会看到被污染的隐藏字段列表，导致测试结果不稳定或掩盖真实缺陷。

**Fix:** 在 `resetConfigState()` 中增加对 `defaultHiddenFields` 的重置：
```go
func resetConfigState() {
    config = nil
    initOnce = sync.Once{}
    defaultHiddenFields = []string{"dsn", "password", "pwd"}
}
```

### WR-02: len(allHidden) == 0 检查为死代码

**File:** `internal/config/bdpan-cli.go:29-31`
**Issue:** 第 29 行 `if len(allHidden) == 0` 永远不会为 true，因为 `defaultHiddenFields` 始终包含 3 个元素，`allHidden` 至少有 3 个元素。这段死代码误导读者认为存在所有隐藏字段为空的路径。

**Fix:** 删除该条件分支：
```go
lines := strings.Split(string(data), "\n")
for i, line := range lines {
    // ... 隐藏字段替换逻辑
}
```

## Info

### IN-01: cmd/config.go 未使用 Show() 函数，敏感字段隐藏功能实际未生效

**File:** `internal/config/bdpan-cli.go` (Show 函数) vs `cmd/config.go:21`
**Issue:** `bdpan config` 命令（`cmd/config.go`）直接调用 `yaml.Marshal(cfg)` 输出配置，并未使用 `Show()` 函数。这意味着 `Show()` 中实现的敏感字段隐藏逻辑在实际 CLI 命令中从未生效。当前 `Show()` 的唯一非测试调用者是 `examples/test/main.go`。

如果敏感字段隐藏是预期功能，`cmd/config.go` 应使用 `Show()` 替代直接 marshal；如果不是预期功能，则 `Show()` 和 `defaultHiddenFields` 属于死代码。

**Fix:** 若敏感字段隐藏是预期行为，修改 `cmd/config.go`：
```go
Run: func(cmd *cobra.Command, args []string) {
    fmt.Print(config.Show())
},
```

---

_Reviewed: 2026-06-08T16:40:00Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
