---
phase: 1
slug: ""
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-06-06
---

# Phase 1 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go testing (stdlib) |
| **Config file** | 无（仅有 config_test.go 和 qrcode_test.go） |
| **Quick run command** | `go build ./...` |
| **Full suite command** | `go test ./... -v -count=1` |
| **Estimated runtime** | ~5 seconds |

---

## Sampling Rate

- **After every task commit:** Run `go build ./...`
- **After every plan wave:** Run `go build ./... && go vet ./...`
- **Before `/gsd-verify-work`:** 手动运行 `bdpan --help`、`bdpan login`、`bdpan download /test` 验证无 panic
- **Max feedback latency:** 5 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 01-01-01 | 01 | 1 | ERR-01 | — | N/A | 编译验证 | `go build ./...` | ✅ | ⬜ pending |
| 01-01-02 | 01 | 1 | ERR-01 | — | N/A | 手动验证 | `bdpan --help` | N/A | ⬜ pending |
| 01-02-01 | 02 | 1 | ERR-02 | — | N/A | 编译验证 | `go build ./...` | ✅ | ⬜ pending |
| 01-02-02 | 02 | 1 | ERR-02 | — | N/A | 手动验证 | `bdpan download /nonexistent` | N/A | ⬜ pending |
| 01-03-01 | 03 | 1 | ERR-03 | — | N/A | 编译验证 | `go build ./...` | ✅ | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- Existing infrastructure covers all phase requirements.
- 无自动化测试覆盖错误处理场景（Phase 3 范围）
- 需要手动验证所有命令的错误路径

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| 运行 `bdpan --help` 无 panic | ERR-01 | 无自动化测试覆盖 | 运行 `bdpan --help`，确认无 stack trace 输出 |
| 错误场景输出友好提示 | ERR-02 | 需要真实 API 环境 | 运行 `bdpan download /nonexistent`，确认输出友好错误信息 |
| 拼写错误修复 | ERR-03 | 编译验证即可 | `go build ./...` 确认无编译错误 |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 5s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
