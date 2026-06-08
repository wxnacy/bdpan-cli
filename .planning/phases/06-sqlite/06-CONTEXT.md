# Phase 6: SQLite 驱动替换 - Context

**Gathered:** 2026-06-08
**Status:** Ready for planning

<domain>
## Phase Boundary

将项目中的 CGO SQLite 驱动 (`gorm.io/driver/sqlite` / `mattn/go-sqlite3`) 替换为纯 Go 实现 (`github.com/glebarez/sqlite`)，消除 CGO 编译瓶颈。目标：clean build 从 ~25s 降至 ~12s。

</domain>

<decisions>
## Implementation Decisions

### 驱动选择
- **D-01:** 使用 `github.com/glebarez/sqlite` 作为替代驱动（基于 modernc.org/sqlite 的 GORM 封装）
- **D-02:** 不使用 `gorm.io/driver/sqlitecs` 或直接 `modernc.org/sqlite`，glebarez/sqlite 社区活跃且 API 与当前驱动最接近

### DSN 参数
- **D-03:** 移除 `check_same_thread=false`（mattn/go-sqlite3 专用参数，纯 Go 驱动不需要）
- **D-04:** 保留其他参数：`_journal_mode=wal`、`_synchronous=normal`、`_busy_timeout=5000`、`_foreign_keys=on`、`mode=rwc`

### 数据库兼容性
- **D-05:** 直接兼容现有 bdpan.db 文件，不添加迁移检查。modernc.org/sqlite 能正常读取 mattn/go-sqlite3 创建的数据库文件

### Claude's Discretion
- 测试策略：复用现有 model/taskstore 测试，新增构建时间验证
- GoReleaser 配置已设置 `CGO_ENABLED=0`，切换后本地与 release 构建行为一致

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### 数据库层
- `internal/model/init.go` — SQLite 初始化逻辑，DSN 参数，连接池配置，AutoMigrate
- `internal/model/test_helper.go` — 测试数据库初始化，同样使用 sqlite 驱动
- `internal/config/config.go` (L131-153) — `GetDBFile()` 函数，DSN 拼接逻辑

### 驱动对比
- `go.mod` — 当前依赖 `gorm.io/driver/sqlite v1.5.7`
- `.goreleaser.yaml` — 构建配置，已设置 `CGO_ENABLED=0`

### 测试覆盖
- `internal/model/*_test.go` — model 包测试
- `internal/taskstore/store_test.go` — taskstore 测试

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `model.InitTestDB()` — 测试专用数据库初始化，需同步修改驱动引用
- `model.InitSqlite()` — 生产数据库初始化，主要修改点
- `config.GetDBFile()` — DSN 拼接，需移除 `check_same_thread=false`

### Established Patterns
- GORM ORM 模式：所有数据库操作通过 `gorm.DB` 进行
- 连接池配置：`SetMaxOpenConns(2)`, `SetMaxIdleConns(2)` — 保持不变
- PRAGMA 兜底：WAL, synchronous, busy_timeout, foreign_keys — 保持不变
- AutoMigrate：表结构自动迁移 — 保持不变

### Integration Points
- `internal/model/init.go:62` — `gorm.Open(sqlite.Open(dbFile), ...)` 主要替换点
- `internal/model/test_helper.go:32` — `gorm.Open(sqlite.Open(dsn), ...)` 测试替换点
- `internal/config/config.go:152` — DSN 字符串拼接，需清理参数

</code_context>

<specifics>
## Specific Ideas

无特定要求 — 使用 glebarez/sqlite 的标准 API 即可。

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope

</deferred>

---

*Phase: 6-SQLite 驱动替换*
*Context gathered: 2026-06-08*
