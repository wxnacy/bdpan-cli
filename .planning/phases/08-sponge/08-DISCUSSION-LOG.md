# Phase 8: sponge 框架移除 - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-06-08
**Phase:** 8-sponge 框架移除
**Areas discussed:** Show 函数替代方案, 敏感字段处理, 输出格式, examples 清理

---

## Show 函数替代方案

| Option | Description | Selected |
|--------|-------------|----------|
| yaml.Marshal (推荐) | 用 gopkg.in/yaml.v3 的 Marshal 将 Config 结构体序列化为 YAML 字符串，项目已依赖此库，零新增依赖 | ✓ |
| json.MarshalIndent | 用 encoding/json 的 MarshalIndent 序列化为 JSON，输出更紧凑但不如 YAML 可读 | |
| 自定义反射实现 | 用 reflect 包遍历结构体字段，手动拼接 key-value 输出，完全不依赖外部库但代码量较大 | |

**User's choice:** yaml.Marshal (推荐)
**Notes:** 使用项目已有的 yaml.v3 库，零新增依赖

---

## 敏感字段处理

| Option | Description | Selected |
|--------|-------------|----------|
| 保留隐藏功能 (推荐) | 保留 hiddenFields 参数，用 strings.Replace 将敏感字段值替换为 ******，保持向后兼容 | ✓ |
| 移除隐藏功能 | 移除 hiddenFields 参数，Show() 始终输出完整配置。当前代码中未实际传入 hiddenFields，简化接口 | |
| struct tag 标记 | 用 struct tag (如 secret:"true") 标记敏感字段，自动隐藏，无需手动传参 | |

**User's choice:** 保留隐藏功能 (推荐)
**Notes:** 保持接口兼容，虽然当前未使用但保留扩展性

---

## 输出格式

| Option | Description | Selected |
|--------|-------------|----------|
| YAML 格式 (推荐) | 用 yaml.Marshal 输出标准 YAML，与当前 conf.Show() 行为一致，保持向后兼容 | ✓ |
| 自定义 key-value 格式 | 自定义格式化输出，用 reflect 遍历字段拼接为易读的 key: value 格式，不依赖 YAML 库 | |

**User's choice:** YAML 格式 (推荐)
**Notes:** 保持与当前 conf.Show() 行为一致

---

## examples 清理

| Option | Description | Selected |
|--------|-------------|----------|
| 更新示例 (推荐) | 更新 examples/test/main.go 中的 config.Show() 调用，确保使用新的替代实现 | ✓ |
| 删除示例 | 删除 examples/test/main.go，它只是测试用的临时文件，不是正式文档 | |

**User's choice:** 更新示例 (推荐)
**Notes:** 保留示例文件，确保新实现正常工作

---

## Claude's Discretion

- 测试策略：可选编写 Show() 函数的单元测试
- yaml.Marshal 输出格式细微差异可接受

## Deferred Ideas

None — discussion stayed within phase scope
