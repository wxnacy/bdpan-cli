# Roadmap: bdpan-cli

**Created:** 2026-06-06
**Strategy:** 技术债务优先，持续改进

## Milestones

- ✅ **v1.0 技术债务清理** — Phases 1-5 (shipped 2026-06-08)
- 🔧 **v1.1 构建优化** — Phases 6-8 (active)

## Phases

<details>
<summary>✅ v1.0 技术债务清理 (Phases 1-5) — SHIPPED 2026-06-08</summary>

- [x] Phase 1: 错误处理改进 (4/4 plans) — completed 2026-06-07
- [x] Phase 2: 日志规范统一 (3/3 plans) — completed 2026-06-07
- [x] Phase 3: 测试覆盖提升 (4/4 plans) — completed 2026-06-07
- [x] Phase 4: 代码重构 (4/4 plans) — completed 2026-06-07
- [x] Phase 5: 安全与依赖清理 (2/2 plans) — completed 2026-06-08

</details>

### Phase 6: SQLite 驱动替换

- **Goal:** 替换 mattn/go-sqlite3 为纯 Go 实现，消除 CGO 编译瓶颈
- **Requirements:** R1
- **Plans:** 1/1 plans complete
- **Status:** planning

Plans:

- [x] 06-01-PLAN.md — 替换 SQLite 驱动为 glebarez/sqlite 并清理 DSN

### Phase 7: chroma v2 统一

- **Goal:** 将 chroma v1 调用迁移到 v2，消除重复依赖
- **Requirements:** R2
- **Plans:** 1/1 plans complete
- **Status:** planning

Plans:

- [x] 07-01-PLAN.md — 替换 chroma v1 import 为 v2，编写测试，清理依赖

### Phase 8: sponge 框架移除

- **Goal:** 移除 sponge 框架依赖，用标准库替代
- **Requirements:** R3
- **Plans:** 1/1 plans complete
- **Status:** planning

Plans:

- [x] 08-01-PLAN.md — 替换 conf.Show() 为 yaml.Marshal 实现，移除 sponge 依赖

## Progress

| Phase | Milestone | Plans Complete | Status | Completed |
|-------|-----------|---------------|--------|-----------|
| 1. 错误处理改进 | v1.0 | 4/4 | ✅ Complete | 2026-06-07 |
| 2. 日志规范统一 | v1.0 | 3/3 | ✅ Complete | 2026-06-07 |
| 3. 测试覆盖提升 | v1.0 | 4/4 | ✅ Complete | 2026-06-07 |
| 4. 代码重构 | v1.0 | 4/4 | ✅ Complete | 2026-06-07 |
| 5. 安全与依赖清理 | v1.0 | 2/2 | ✅ Complete | 2026-06-08 |
| 6. SQLite 驱动替换 | v1.1 | 1/1 | Complete    | 2026-06-08 |
| 7. chroma v2 统一 | v1.1 | 1/1 | Complete    | 2026-06-08 |
| 8. sponge 框架移除 | v1.1 | 1/1 | Complete    | 2026-06-08 |

---
*路线图创建: 2026-06-06*
*最后更新: 2026-06-08 Phase 8 planning*
