# Requirements: bdpan-cli

**Defined:** 2026-06-06
**Core Value:** 稳定可靠的百度网盘 CLI 工具

## v1 Requirements

### 错误处理

- [x] **ERR-01**: 消除所有 panic 使用，改为返回 error
- [x] **ERR-02**: cmd 层统一处理错误并输出友好信息
- [x] **ERR-03**: 修复拼写错误（unkown → unknown, getCredentialByInut → getCredentialByInput）

### 日志规范

- [x] **LOG-01**: 建立日志分层规范（用户输出/调试日志/错误日志）
- [x] **LOG-02**: 统一使用 logger 包替代 fmt.Printf 输出调试信息
- [x] **LOG-03**: 确保 --verbose 参数正确控制日志级别

### 测试覆盖

- [x] **TEST-01**: 为 internal/handler 添加单元测试（目标覆盖率 > 50%）
- [x] **TEST-02**: 为 internal/taskstore 添加单元测试
- [x] **TEST-03**: 为 internal/model 添加单元测试
- [x] **TEST-04**: 添加表驱动测试模式
- [x] **TEST-05**: 配置 CI/CD 自动测试

### 代码重构

- [x] **REF-01**: 拆分 internal/handler/file.go（1096 行）
- [x] **REF-02**: 拆分 internal/terminal/bdpan.go（1595 行）
- [x] **REF-03**: 统一 config 初始化函数（5 个重叠函数）
- [x] **REF-04**: 替换废弃的 io/ioutil 包

### 安全改进

- [x] **SEC-01**: 设置 access.json 文件权限为 0600
- [x] **SEC-02**: 设置 credential.json 文件权限为 0600
- [x] **SEC-03**: 评估 SQLite 并发安全性

### 依赖清理

- [x] **DEP-01**: 删除 go.mod 中注释掉的 replace 指令
- [x] **DEP-02**: 清理 TODO 注释和死代码
- [x] **DEP-03**: 评估 CGO 依赖（go-sqlite3）的替代方案

## v2 Requirements

### 架构改进

- **ARCH-01**: 引入依赖注入（wire 或类似方案）
- **ARCH-02**: 接口抽象外部依赖，便于测试
- **ARCH-03**: 考虑纯 Go SQLite 实现（modernc.org/sqlite）

### 功能增强

- **FEAT-01**: 缓存过期策略
- **FEAT-02**: 批量操作事务支持
- **FEAT-03**: 更丰富的错误上下文信息

## Out of Scope

| 功能 | 原因 |
|------|------|
| 新 CLI 命令 | 优先保证现有功能质量 |
| Windows 支持 | 资源有限，专注 macOS/Linux |
| 性能优化 | 当前性能可接受 |
| 文档完善 | 代码稳定后再补充 |

## Traceability

| Requirement | Phase | Status |
|-------------|-------|--------|
| ERR-01 | Phase 1 | Complete |
| ERR-02 | Phase 1 | Complete |
| ERR-03 | Phase 1 | Complete |
| LOG-01 | Phase 2 | Complete |
| LOG-02 | Phase 2 | Complete |
| LOG-03 | Phase 2 | Complete |
| TEST-01 | Phase 3 | Complete |
| TEST-02 | Phase 3 | Complete |
| TEST-03 | Phase 3 | Complete |
| TEST-04 | Phase 3 | Complete |
| TEST-05 | Phase 3 | Complete |
| REF-01 | Phase 4 | Complete |
| REF-02 | Phase 4 | Complete |
| REF-03 | Phase 4 | Complete |
| REF-04 | Phase 4 | Complete |
| SEC-01 | Phase 5 | Complete |
| SEC-02 | Phase 5 | Complete |
| SEC-03 | Phase 5 | Complete |
| DEP-01 | Phase 5 | Complete |
| DEP-02 | Phase 5 | Complete |
| DEP-03 | Phase 5 | Complete |

**Coverage:**
- v1 requirements: 21 total
- Mapped to phases: 21
- Unmapped: 0 ✓

---
*需求定义: 2026-06-06*
*最后更新: 2026-06-06 after 初始定义*
