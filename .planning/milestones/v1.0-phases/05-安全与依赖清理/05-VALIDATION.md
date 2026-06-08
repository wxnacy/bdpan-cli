---
phase: 05
slug: 安全与依赖清理
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-06-08
---

# Phase 05 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go 标准库 `testing` + `github.com/stretchr/testify v1.10.0` |
| **Config file** | 无（Go 原生测试） |
| **Quick run command** | `go test ./internal/config/... -v -count=1` |
| **Full suite command** | `go test ./... -v -count=1 -cover` |
| **Estimated runtime** | ~30 seconds |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/config/... -v -count=1`
- **After every plan wave:** Run `go test ./... -v -count=1 -cover`
- **Before `/gsd-verify-work`:** Full suite must be green
- **Max feedback latency:** 30 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 05-01-01 | 01 | 1 | SEC-01 | T-05-01 | access.json 写入权限为 0600 | unit | `go test ./internal/config/... -run TestSaveAccess_Permission -v` | ❌ W0 | ⬜ pending |
| 05-01-01 | 01 | 1 | SEC-02 | T-05-01 | credential.json 写入权限为 0600 | unit | `go test ./internal/config/... -run TestSaveCredential_Permission -v` | ❌ W0 | ⬜ pending |
| 05-01-02 | 01 | 1 | SEC-03 | — | SQLite 并发安全性注释已加强 | manual-only | 无（文档验证） | — | ⬜ pending |
| 05-02-01 | 02 | 1 | DEP-01 | — | go.mod 无注释掉的 replace 指令 | unit | `go build ./...`（编译即验证） | ✅ | ⬜ pending |
| 05-02-01 | 02 | 1 | DEP-02 | — | 无遗留 TODO 注释 | unit | `grep -rn "TODO" --include="*.go" internal/terminal/` | ❌ W0 | ⬜ pending |
| 05-02-02 | 02 | 1 | DEP-03 | — | CGO 依赖评估文档化 | manual-only | 无（文档验证） | — | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `internal/config/access_test.go` — 新增 `TestSaveAccess_Permission` 验证写入文件权限为 0600
- [ ] `internal/config/credential_test.go` — 新增 `TestSaveCredential_Permission` 验证写入文件权限为 0600
- [ ] grep 脚本 — 验证 terminal/ 包中无遗留 TODO 注释

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| SQLite 并发安全性注释加强 | SEC-03 | 文档验证，无自动化测试 | 检查 `config.go` 的 `GetDBFile()` 函数注释是否包含 CLI 场景安全性说明 |
| CGO 依赖评估文档化 | DEP-03 | 文档验证，无自动化测试 | 检查 `05-CGO-EVALUATION.md` 文件是否存在且内容完整 |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 30s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
