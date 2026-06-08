# Roadmap: bdpan-cli

**Created:** 2026-06-06
**Strategy:** 技术债务优先，持续改进

## Milestones

- ✅ **v1.0 技术债务清理** — Phases 1-5 (shipped 2026-06-08)
- ✅ **v1.1 构建优化** — Phases 6-8 (shipped 2026-06-08)
- 🚧 **v1.2 命令增强** — Phases 9-10 (in progress)

## Phases

<details>
<summary>✅ v1.0 技术债务清理 (Phases 1-5) — SHIPPED 2026-06-08</summary>

- [x] Phase 1: 错误处理改进 (4/4 plans) — completed 2026-06-07
- [x] Phase 2: 日志规范统一 (3/3 plans) — completed 2026-06-07
- [x] Phase 3: 测试覆盖提升 (4/4 plans) — completed 2026-06-07
- [x] Phase 4: 代码重构 (4/4 plans) — completed 2026-06-07
- [x] Phase 5: 安全与依赖清理 (2/2 plans) — completed 2026-06-08

</details>

<details>
<summary>✅ v1.1 构建优化 (Phases 6-8) — SHIPPED 2026-06-08</summary>

- [x] Phase 6: SQLite 驱动替换 (1/1 plans) — completed 2026-06-08
- [x] Phase 7: chroma v2 统一 (1/1 plans) — completed 2026-06-08
- [x] Phase 8: sponge 框架移除 (1/1 plans) — completed 2026-06-08

</details>

### 🚧 v1.2 命令增强 (In Progress)

**Milestone Goal:** 增强 CLI 用户体验，优化登录流程并提供完整的账户管理能力

- [x] **Phase 9: Logout 命令** - 新增 bdpan logout 命令，支持安全登出和认证状态清理 (completed 2026-06-08)
- [ ] **Phase 10: 二维码显示优化** - 优化 login 二维码渲染，支持尺寸配置和终端自适应

## Phase Details

### Phase 9: Logout 命令

**Goal**: 用户可以安全登出，清除本地认证状态，支持完整账户生命周期管理
**Depends on**: Phase 8
**Requirements**: AUTH-01, AUTH-02, AUTH-03, AUTH-04, AUTH-05, AUTH-06
**Success Criteria** (what must be TRUE):

  1. 用户执行 `bdpan logout` 成功登出，access.json 文件被删除
  2. token 过期时仍可执行 logout 命令（不被认证拦截）
  3. 登出后重启应用或重新进入交互式终端，不会保留旧的认证状态
  4. 执行 logout 时显示确认提示"确定要登出吗？(y/N)"，使用 `--yes` 参数可跳过确认
  5. 登出后以新账号登录，不会看到旧用户的配额数据（数据库 Pan/User 记录已清理）

**Plans**: 2 plans
Plans:

- [x] 09-01-PLAN.md — 实现 logout 命令：DTO、DeleteAccess、ResetAuthHandler、白名单、AutoMigrate、Cobra 命令、CmdLogout 业务逻辑
- [x] 09-02-PLAN.md — Gap closure: 修复未登录状态执行 logout 时缺少提示的问题

### Phase 10: 二维码显示优化

**Goal**: 二维码显示清晰可扫描，尺寸可配置，适配不同终端环境
**Depends on**: Phase 9
**Requirements**: LOGIN-01, LOGIN-02, LOGIN-03, LOGIN-04
**Success Criteria** (what must be TRUE):

  1. 用户可通过 `--width` 参数控制二维码显示宽度
  2. 在不同终端宽度下二维码自动适配显示（替代硬编码 80 列）
  3. 二维码在标准手机扫码器上可正常识别（本地 QR 生成方案）
  4. 设置过小的宽度值时给出合理处理，确保二维码仍可扫描

**Plans**: 3 plans
Plans:

- [x] 10-01-PLAN.md — QR 核心逻辑：参数化宽度、本地生成、死代码清理、termui 移除
- [ ] 10-02-PLAN.md — Gap closure: 半块字符渲染（4x 密度）+ lipgloss.Place 固定布局 + 默认宽度调整
- [ ] 10-03-PLAN.md — Gap closure: Kitty 图形协议支持，终端显示真实二维码图片

## Progress

**Execution Order:**
Phases execute in numeric order: 9 → 10

| Phase | Milestone | Plans Complete | Status | Completed |
|-------|-----------|---------------|--------|-----------|
| 1. 错误处理改进 | v1.0 | 4/4 | ✅ Complete | 2026-06-07 |
| 2. 日志规范统一 | v1.0 | 3/3 | ✅ Complete | 2026-06-07 |
| 3. 测试覆盖提升 | v1.0 | 4/4 | ✅ Complete | 2026-06-07 |
| 4. 代码重构 | v1.0 | 4/4 | ✅ Complete | 2026-06-07 |
| 5. 安全与依赖清理 | v1.0 | 2/2 | ✅ Complete | 2026-06-08 |
| 6. SQLite 驱动替换 | v1.1 | 1/1 | ✅ Complete | 2026-06-08 |
| 7. chroma v2 统一 | v1.1 | 1/1 | ✅ Complete | 2026-06-08 |
| 8. sponge 框架移除 | v1.1 | 1/1 | ✅ Complete | 2026-06-08 |
| 9. Logout 命令 | v1.2 | 2/2 | Complete   | 2026-06-08 |
| 10. 二维码显示优化 | v1.2 | 1/3 | In Progress    | — |

---
*路线图创建: 2026-06-06*
*最后更新: 2026-06-08 Phase 10 gap closure plan 10-03 created (Kitty 图形协议支持)*
