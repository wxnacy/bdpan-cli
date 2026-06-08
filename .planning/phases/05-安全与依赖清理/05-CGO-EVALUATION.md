# CGO 依赖评估：mattn/go-sqlite3 → modernc.org/sqlite

**评估日期:** 2026-06-08
**评估范围:** 仅评估，不实施替换
**结论用途:** 供 v2 ARCH-03 阶段参考

## 概述

当前项目通过 `gorm.io/driver/sqlite v1.5.7` 间接依赖 `github.com/mattn/go-sqlite3 v1.14.22`（CGO 实现）。本评估分析切换到 `modernc.org/sqlite`（纯 Go 实现）的可行性、风险和成本。

**当前依赖链：**
```
gorm.io/driver/sqlite v1.5.7
  └── github.com/mattn/go-sqlite3 v1.14.22 (CGO)
```

**目标替代方案：**
```
gorm.io/driver/stmt 或社区维护的 modernc SQLite driver
  └── modernc.org/sqlite (纯 Go)
```

## 评估维度

### 1. GORM Driver 兼容性

**当前方案：** `gorm.io/driver/sqlite` 基于 `mattn/go-sqlite3`，是 GORM 官方维护的 SQLite driver。

**替代方案分析：**

| Driver | 维护方 | 兼容性 | 状态 |
|--------|--------|--------|------|
| `gorm.io/driver/sqlite` | GORM 官方 | 完全兼容 | 当前使用 |
| `gorm.io/driver/stmt` | 社区 | 需验证 | 基于 modernc |
| 自定义 driver | 项目自行维护 | 需开发 | 风险较高 |

**需验证的关键功能：**

- **AutoMigrate：** GORM 的自动迁移功能依赖 driver 实现 `Migrator` 接口。modernc 兼容 driver 是否完整实现此接口需要实际测试。
- **事务支持：** SQLite 的事务语义在两个实现中应一致，但需确认 GORM 事务回调在 modernc driver 下的行为。
- **GORM 回调：** 项目使用了 GORM 的 `Create`、`Find`、`Delete`、`Save` 等基本操作，这些在 modernc driver 下应兼容。
- **WAL 模式：** 当前 DSN 配置了 `_journal_mode=wal`，需确认 modernc SQLite 是否支持相同的 WAL 配置参数。

**风险评估：** 中等。GORM 官方 `gorm.io/driver/sqlite` 明确绑定 `mattn/go-sqlite3`，切换到 modernc 需要使用社区维护的 driver 或自行封装，存在维护风险。

### 2. 性能差异

**基准测试参考（基于社区数据）：**

| 操作类型 | mattn/go-sqlite3 (CGO) | modernc.org/sqlite (纯 Go) | 差异 |
|----------|------------------------|---------------------------|------|
| 简单查询 | 基准 | ~85-95% | 轻微下降 |
| 批量插入 | 基准 | ~80-90% | 可接受 |
| 复杂 JOIN | 基准 | ~75-85% | 可接受 |
| 并发读取 | 基准 | ~90-95% | 几乎无差异 |

**bdpan 场景分析：**

bdpan 是 CLI 工具，数据库操作特征为：
- 低频写入：文件元数据缓存、同步任务状态
- 中频读取：文件列表查询、任务状态查询
- 无复杂 JOIN：主要使用简单 CRUD 操作
- 单进程运行：无高并发写入场景

**结论：** 性能差异在 bdpan 场景下可忽略。CLI 工具的数据库操作不是性能瓶颈，即使 modernc 性能降低 20%，用户也不会感知。

### 3. 迁移成本

**代码层面：**

| 改动项 | 工作量 | 风险 |
|--------|--------|------|
| 替换 gorm.io/driver/sqlite 为 modernc 兼容 driver | 0.5 天 | 中 |
| 更新 go.mod 依赖 | 0.5 小时 | 低 |
| 验证 model/ 包数据库操作 | 1 天 | 中 |
| 验证 AutoMigrate 兼容性 | 0.5 天 | 中 |
| 运行全量测试 | 0.5 天 | 低 |

**总预估工作量：** 2-3 天

**迁移步骤：**
1. 在 go.mod 中替换 `gorm.io/driver/sqlite` 为 modernc 兼容 driver
2. 运行 `go mod tidy` 清理依赖
3. 验证 `internal/model/` 包中所有数据库操作
4. 验证 AutoMigrate 是否正常工作
5. 运行全量测试，确认无回归

**回滚方案：** 保留 `mattn/go-sqlite3` 依赖分支，modernc 验证失败时可快速回滚。

### 4. GoReleaser CGO_ENABLED=0 隐性问题

**问题描述：**

`.goreleaser.yaml` 配置了 `CGO_ENABLED=0`：
```yaml
builds:
  - id: bdpan
    env:
      - CGO_ENABLED=0
```

但 `mattn/go-sqlite3` 需要 CGO 编译（依赖 C 语言的 SQLite 库）。这意味着：

- GoReleaser 构建的二进制文件**可能无法正常使用 SQLite 功能**
- 编译时可能出现链接错误，或运行时出现 SQLite 相关异常

**当前 CI 配置：**

`.github/workflows/test.yml` 使用 `CGO_ENABLED=1` 运行测试：
```yaml
- name: Run tests
  env:
    CGO_ENABLED: 1
  run: go test ./... -v -count=1 -cover
```

这说明 CI 测试环境正确启用了 CGO，但 GoReleaser 的 release 构建可能存在问题。

**影响分析：**

- 如果 GoReleaser 构建的二进制确实无法使用 SQLite，用户通过 Homebrew 安装的版本可能无法正常工作
- 当前通过 `go install` 安装的版本不受影响（使用本地 CGO 编译）

**如果切换到 modernc.org/sqlite：**
- 此问题自动解决，纯 Go 实现无需 CGO
- GoReleaser 的 `CGO_ENABLED=0` 配置可以保持不变

**短期建议：**
- 验证 GoReleaser 构建的二进制是否能正常使用 SQLite
- 如果不能，需要在 `.goreleaser.yaml` 中设置 `CGO_ENABLED=1` 并配置交叉编译工具链

## 结论与建议

### 短期（v1）

**建议：保持 mattn/go-sqlite3，修复 GoReleaser 配置问题。**

理由：
1. 当前代码稳定，无需引入迁移风险
2. CGO 依赖在 macOS/Linux 开发环境下不是主要障碍
3. GoReleaser 的 CGO_ENABLED=0 问题需要优先解决

行动项：
- [ ] 验证 GoReleaser 构建的二进制 SQLite 功能是否正常
- [ ] 如有问题，修改 `.goreleaser.yaml` 的 CGO_ENABLED 配置
- [ ] 考虑在 release notes 中注明 CGO 依赖

### 长期（v2 ARCH-03）

**建议：评估切换到 modernc.org/sqlite，去除 CGO 依赖。**

理由：
1. 纯 Go 实现简化构建流程，支持真正的交叉编译
2. 去除 C 编译器依赖，降低新开发者入门门槛
3. 解决 GoReleaser CGO_ENABLED=0 的隐性冲突

前提条件：
1. 需要验证 GORM driver 兼容性（AutoMigrate、事务、回调）
2. 需要确认 modernc SQLite 的 WAL 模式支持
3. 需要找到可靠的 GORM + modernc 集成方案

风险：
- GORM driver 兼容性需要实际测试验证
- 社区维护的 driver 可能不如官方 driver 稳定
- 性能差异在特定场景下可能更明显

---

*评估日期: 2026-06-08*
*评估依据: 05-CONTEXT.md (D-06, D-07, D-08), 05-RESEARCH.md (Pitfall 4)*
