# Requirements: v1.1 构建优化

**Milestone:** v1.1
**Goal:** 将 clean build 从 25s 降至 5-8s，增量构建从 5.7s 降至 1-2s
**Created:** 2026-06-08

## 背景

调试代理分析发现构建时间过长的三大根因：

1. **CGO 编译 (~13s)** — mattn/go-sqlite3 每次构建调用 C 编译器
2. **chroma 重复依赖 (~3-5s)** — v1 和 v2 各编译 27 个 lexer 子包
3. **重型传递依赖链** — sponge 框架仅用一个包却引入整个依赖树

## 需求

### R1: 替换 SQLite 驱动为纯 Go 实现

- **ID:** R1
- **优先级:** 高
- **预估收益:** ~13s
- **描述:** 将 `gorm.io/driver/sqlite`（mattn/go-sqlite3, CGO）替换为纯 Go 实现
- **验收标准:**
  - [ ] `go build ./cmd/bdpan` 无需 C 编译器
  - [ ] `CGO_ENABLED=0 go build ./cmd/bdpan` 成功
  - [ ] 所有现有测试通过
  - [ ] SQLite 读写功能正常（文件列表缓存、上传历史、同步任务）
  - [ ] clean build 时间降至 ~12s 或更低
- **技术方案:** 使用 `github.com/glebarez/sqlite`（基于 modernc.org/sqlite）
- **风险:** 纯 Go SQLite 性能略低，但 CLI 场景可忽略

### R2: 统一 chroma 为 v2

- **ID:** R2
- **优先级:** 中
- **预估收益:** ~3-5s
- **描述:** 将 `internal/terminal/fileContent.go` 中的 chroma v1 调用改为 v2
- **验收标准:**
  - [ ] go.mod 中不再包含 `github.com/alecthomas/chroma`（v1）
  - [ ] 代码文件语法高亮功能正常
  - [ ] 编译包数减少 ~27 个
- **技术方案:** 替换 import 路径 `chroma/` → `chroma/v2/`
- **风险:** v1/v2 API 略有差异，需适配

### R3: 移除 sponge 框架依赖

- **ID:** R3
- **优先级:** 中
- **预估收益:** ~1-2s
- **描述:** `go-dev-frame/sponge` 仅在 `internal/config/bdpan-cli.go` 使用了 `pkg/conf`，用标准库替代
- **验收标准:**
  - [ ] go.mod 中不再包含 `go-dev-frame/sponge`
  - [ ] 配置文件解析功能正常
  - [ ] 所有现有测试通过
- **技术方案:** 使用已有的 `gopkg.in/yaml.v3` 直接解析
- **风险:** 低，仅一个文件受影响

## 成功标准

| 指标 | 当前值 | 目标值 |
|------|--------|--------|
| clean build (CGO_ENABLED=0) | 12.2s | < 8s |
| clean build (CGO_ENABLED=1) | 25.5s | < 8s (CGO 不再需要) |
| 增量构建 | 5.75s | < 2s |
| 编译包数 | 579 | < 500 |

---
*创建: 2026-06-08*
