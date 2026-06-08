# Requirements: bdpan-cli

**Defined:** 2026-06-08
**Core Value:** 稳定可靠的百度网盘 CLI 工具

## v1.2 Requirements

Requirements for v1.2 milestone. Each maps to roadmap phases.

### Logout 命令

- [x] **AUTH-01**: 用户可以执行 `bdpan logout` 命令登出，删除 access.json
- [x] **AUTH-02**: token 过期时可执行 logout（root.go 白名单包含 logout）
- [x] **AUTH-03**: 登出后重置 authHandler 单例状态，确保交互式终端状态一致
- [x] **AUTH-04**: 登出时显示确认提示"确定要登出吗？(y/N)"，支持 `--yes` 跳过确认
- [x] **AUTH-05**: 登出时清理数据库中的 Pan/User 记录，避免换账号后数据混淆
- [x] **AUTH-06**: 支持 `--keep-credential` 参数，仅清除 token 保留应用凭证

### 二维码显示优化

- [x] **LOGIN-01**: 添加 `--width` 参数控制二维码显示宽度
- [x] **LOGIN-02**: 自动检测终端宽度，动态调整二维码大小（替代硬编码 80 列）
- [x] **LOGIN-03**: 使用 boombuler/barcode 本地生成二维码，跳过 HTTP 下载环节
- [x] **LOGIN-04**: 二维码宽度设置最小限制，防止生成不可扫描的二维码

## Out of Scope

| Feature | Reason |
|---------|--------|
| OAuth 标准 logout 端点 | 百度 OAuth 无标准 logout 端点，删除本地 token 即可 |
| 二维码颜色自定义 | 非核心需求，defer 到后续版本 |
| 登录历史记录 | 非核心需求，defer 到后续版本 |

## Traceability

Which phases cover which requirements. Updated during roadmap creation.

| Requirement | Phase | Status |
|-------------|-------|--------|
| AUTH-01 | Phase 9 | Complete |
| AUTH-02 | Phase 9 | Complete |
| AUTH-03 | Phase 9 | Complete |
| AUTH-04 | Phase 9 | Complete |
| AUTH-05 | Phase 9 | Complete |
| AUTH-06 | Phase 9 | Complete |
| LOGIN-01 | Phase 10 | Complete |
| LOGIN-02 | Phase 10 | Complete |
| LOGIN-03 | Phase 10 | Complete |
| LOGIN-04 | Phase 10 | Complete |

**Coverage:**
- v1.2 requirements: 10 total
- Mapped to phases: 10
- Unmapped: 0 ✓

---
*Requirements defined: 2026-06-08*
*Last updated: 2026-06-08 after roadmap creation*
